import * as backend from './backend';
import { History } from './history';
import type { Layout, Page, Problem, Widget, WidgetType } from './types';
import { screenSize } from './types';
import { clampBox, type Box } from './geometry';
import { createWidget, duplicateWidget, nextId, starterLayout } from './widgets';

const WIDGET_PATH = /^pages\[(\d+)\]\.widgets\[(\d+)\]/;
const PAGE_PATH = /^pages\[(\d+)\]/;

/**
 * Editor state: the layout being edited, what is selected, undo history,
 * the file it came from and the problems the Go validator found.
 *
 * Every change goes through change(), or through a gesture (a drag, or typing
 * in one field) that records a single undo step however many updates it makes.
 */
export class Editor {
  layout = $state<Layout>(starterLayout());
  pageIndex = $state(0);
  selectedId = $state<string | null>(null);
  filePath = $state('');
  dirty = $state(false);
  problems = $state<Problem[]>([]);
  validated = $state(false);
  /** Bumped on every change so undo/redo buttons and validation react. */
  revision = $state(0);

  private history = new History();
  private pendingSnapshot: string | null = null;
  private gesture: 'none' | 'pending' | 'recorded' = 'none';
  private validateTimer: ReturnType<typeof setTimeout> | undefined;

  page: Page = $derived(this.layout.pages[this.pageIndex] ?? this.layout.pages[0]);
  selected: Widget | undefined = $derived(this.page.widgets.find((w) => w.id === this.selectedId));
  screen = $derived(screenSize(this.layout));
  canUndo = $derived(this.revision >= 0 && this.history.canUndo);
  canRedo = $derived(this.revision >= 0 && this.history.canRedo);

  constructor() {
    this.scheduleValidate(0);
  }

  // ---- changes and history ----

  private snapshot(): string {
    return JSON.stringify($state.snapshot(this.layout));
  }

  private touched(): void {
    this.dirty = true;
    this.revision++;
    this.scheduleValidate();
  }

  /** Applies one change as one undo step. */
  change(fn: () => void): void {
    this.history.record(this.snapshot());
    fn();
    this.touched();
  }

  /** Starts a gesture: the undo step is recorded on its first update. */
  beginGesture(): void {
    this.pendingSnapshot = this.snapshot();
    this.gesture = 'pending';
  }

  /** One update inside a gesture. Outside a gesture it behaves like change(). */
  update(fn: () => void): void {
    if (this.gesture === 'none') return this.change(fn);
    if (this.gesture === 'pending' && this.pendingSnapshot !== null) {
      this.history.record(this.pendingSnapshot);
      this.gesture = 'recorded';
    }
    fn();
    this.touched();
  }

  endGesture(): void {
    this.pendingSnapshot = null;
    this.gesture = 'none';
  }

  undo(): void {
    const prev = this.history.undo(this.snapshot());
    if (prev !== undefined) this.restore(prev);
  }

  redo(): void {
    const next = this.history.redo(this.snapshot());
    if (next !== undefined) this.restore(next);
  }

  private restore(json: string): void {
    this.layout = JSON.parse(json);
    this.pageIndex = Math.min(this.pageIndex, this.layout.pages.length - 1);
    if (!this.page.widgets.some((w) => w.id === this.selectedId)) this.selectedId = null;
    this.touched();
  }

  // ---- files ----

  newLayout(): void {
    this.load(starterLayout(), '');
  }

  load(layout: Layout, path: string): void {
    this.layout = layout;
    this.filePath = path;
    this.pageIndex = 0;
    this.selectedId = null;
    this.dirty = false;
    this.history.clear();
    this.revision++;
    this.scheduleValidate(0);
  }

  async open(): Promise<void> {
    const file = await backend.openLayout();
    if (!file) return;
    const layout = JSON.parse(file.content) as Layout;
    if (!Array.isArray(layout.pages) || layout.pages.length === 0) {
      throw new Error(`${file.path} has no pages; is it a squaredeck layout?`);
    }
    this.load(layout, file.path);
  }

  json(): string {
    return JSON.stringify($state.snapshot(this.layout), null, 2) + '\n';
  }

  async save(saveAs = false): Promise<void> {
    const path = await backend.saveLayout(saveAs ? '' : this.filePath, this.json());
    if (!path) return;
    this.filePath = path;
    this.dirty = false;
  }

  // ---- validation ----

  scheduleValidate(delay = 250): void {
    clearTimeout(this.validateTimer);
    this.validateTimer = setTimeout(async () => {
      try {
        this.problems = await backend.validate(this.json());
        this.validated = backend.inDesktopApp();
      } catch (e) {
        this.problems = [{ path: '', message: String(e) }];
      }
    }, delay);
  }

  /** Selects the page and widget a problem points at. */
  reveal(problem: Problem): void {
    const w = WIDGET_PATH.exec(problem.path);
    const p = w ?? PAGE_PATH.exec(problem.path);
    if (!p) return;
    const page = Number(p[1]);
    if (page >= this.layout.pages.length) return;
    this.pageIndex = page;
    this.selectedId = w ? (this.layout.pages[page].widgets[Number(w[2])]?.id ?? null) : null;
  }

  // ---- widgets ----

  select(id: string | null): void {
    this.selectedId = id;
  }

  addWidget(type: WidgetType, at?: { x: number; y: number }): void {
    const widget = createWidget(type, this.layout, at);
    this.change(() => this.page.widgets.push(widget));
    this.selectedId = widget.id;
  }

  deleteSelected(): void {
    const w = this.selected;
    if (!w) return;
    this.change(() => {
      this.page.widgets = this.page.widgets.filter((x) => x !== w);
    });
    this.selectedId = null;
  }

  /** Renames the selected widget and keeps it selected. Call inside a gesture. */
  renameSelected(id: string): void {
    const w = this.selected;
    if (!w) return;
    this.update(() => {
      w.id = id;
    });
    this.selectedId = id;
  }

  duplicateSelected(): void {
    const w = this.selected;
    if (!w) return;
    const copy = duplicateWidget($state.snapshot(w) as Widget, this.layout);
    this.change(() => this.page.widgets.push(copy));
    this.selectedId = copy.id;
  }

  /** Moves the selected widget one step up or down the drawing order. */
  reorderSelected(step: 1 | -1): void {
    const list = this.page.widgets;
    const i = list.findIndex((w) => w.id === this.selectedId);
    const j = i + step;
    if (i < 0 || j < 0 || j >= list.length) return;
    this.change(() => {
      const [w] = list.splice(i, 1);
      list.splice(j, 0, w);
    });
  }

  nudgeSelected(dx: number, dy: number): void {
    const w = this.selected;
    if (!w) return;
    this.change(() => Object.assign(w, clampBox({ x: w.x + dx, y: w.y + dy, w: w.w, h: w.h }, this.screen)));
  }

  setBox(w: Widget, box: Box): void {
    this.update(() => Object.assign(w, box));
  }

  // ---- pages ----

  addPage(): void {
    const taken = new Set(this.layout.pages.map((p) => p.id));
    const id = nextId('page', taken);
    this.change(() => this.layout.pages.push({ id, title: `Page ${this.layout.pages.length + 1}`, widgets: [] }));
    this.pageIndex = this.layout.pages.length - 1;
    this.selectedId = null;
  }

  deletePage(index: number): void {
    if (this.layout.pages.length <= 1) return;
    this.change(() => this.layout.pages.splice(index, 1));
    this.pageIndex = Math.min(this.pageIndex, this.layout.pages.length - 1);
    this.selectedId = null;
  }

  movePage(index: number, step: 1 | -1): void {
    const j = index + step;
    if (j < 0 || j >= this.layout.pages.length) return;
    this.change(() => {
      const [p] = this.layout.pages.splice(index, 1);
      this.layout.pages.splice(j, 0, p);
    });
    this.pageIndex = j;
  }

  /** Renames a page id and every button that opens that page. Call inside a gesture. */
  renamePage(page: Page, id: string): void {
    const old = page.id;
    this.update(() => {
      page.id = id;
      for (const p of this.layout.pages) {
        for (const w of p.widgets) {
          if (w.action?.type === 'page' && w.action.page === old) w.action.page = id;
        }
      }
    });
  }

  showPage(index: number): void {
    this.pageIndex = index;
    this.selectedId = null;
  }
}

export const editor = new Editor();
