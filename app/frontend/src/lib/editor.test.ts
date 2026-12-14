import { beforeEach, describe, expect, it } from 'vitest';
import { Editor } from './editor.svelte';
import { starterLayout } from './widgets';
import type { Layout } from './types';
import { schemaErrors } from './schema.test-helper';

let ed: Editor;

beforeEach(() => {
  ed = new Editor();
});

describe('Editor', () => {
  it('starts clean, with nothing to undo', () => {
    expect(ed.dirty).toBe(false);
    expect(ed.canUndo).toBe(false);
    expect(ed.page.id).toBe('stats');
  });

  it('records a whole drag as one undo step', () => {
    const w = ed.page.widgets[0];
    const x0 = w.x;
    ed.beginGesture();
    for (let i = 1; i <= 5; i++) ed.setBox(w, { x: x0 + i * 4, y: w.y, w: w.w, h: w.h });
    ed.endGesture();
    expect(w.x).toBe(x0 + 20);
    expect(ed.dirty).toBe(true);
    ed.undo();
    expect(ed.page.widgets[0].x).toBe(x0);
    expect(ed.canUndo).toBe(false);
    ed.redo();
    expect(ed.page.widgets[0].x).toBe(x0 + 20);
  });

  it('records nothing for a click without a move', () => {
    ed.beginGesture();
    ed.endGesture();
    expect(ed.canUndo).toBe(false);
  });

  it('adds, duplicates and deletes widgets with undo', () => {
    const before = ed.page.widgets.length;
    ed.addWidget('label');
    expect(ed.selected?.type).toBe('label');
    ed.duplicateSelected();
    expect(ed.page.widgets.length).toBe(before + 2);
    expect(ed.selected?.id).toBe('label2');
    ed.deleteSelected();
    expect(ed.page.widgets.length).toBe(before + 1);
    expect(ed.selectedId).toBeNull();
    ed.undo();
    expect(ed.page.widgets.length).toBe(before + 2);
    expect(schemaErrors(JSON.parse(ed.json()))).toEqual([]);
  });

  it('keeps a renamed widget selected', () => {
    ed.select(ed.page.widgets[0].id);
    ed.beginGesture();
    ed.renameSelected('c');
    ed.renameSelected('cpu');
    ed.endGesture();
    expect(ed.selected?.id).toBe('cpu');
    ed.undo();
    expect(ed.page.widgets[0].id).toBe('cpuTemp');
  });

  it('renames page links together with the page', () => {
    ed.showPage(1);
    ed.addWidget('button');
    ed.change(() => (ed.selected!.action = { type: 'page', page: 'stats' }));
    ed.renamePage(ed.layout.pages[0], 'home');
    expect(ed.layout.pages[0].id).toBe('home');
    expect(ed.layout.pages[1].widgets.at(-1)?.action?.page).toBe('home');
  });

  it('adds, moves and deletes pages', () => {
    ed.addPage();
    expect(ed.layout.pages.map((p) => p.id)).toEqual(['stats', 'launch', 'page1']);
    expect(ed.pageIndex).toBe(2);
    ed.movePage(2, -1);
    expect(ed.layout.pages.map((p) => p.id)).toEqual(['stats', 'page1', 'launch']);
    expect(ed.pageIndex).toBe(1);
    ed.deletePage(1);
    expect(ed.layout.pages.map((p) => p.id)).toEqual(['stats', 'launch']);
    ed.deletePage(0);
    ed.deletePage(0);
    expect(ed.layout.pages.length).toBe(1);
  });

  it('nudges inside the screen', () => {
    ed.select('cpuTemp');
    ed.nudgeSelected(-1000, 0);
    expect(ed.selected?.x).toBe(0);
  });

  it('shows the widget a problem points at', () => {
    ed.reveal({ path: 'pages[1].widgets[0].action', message: 'x' });
    expect(ed.pageIndex).toBe(1);
    expect(ed.selectedId).toBe('steam');
    ed.reveal({ path: 'pages[0].title', message: 'x' });
    expect(ed.pageIndex).toBe(0);
    expect(ed.selectedId).toBeNull();
  });

  it('loads a layout as a fresh, clean document', () => {
    const layout: Layout = starterLayout();
    layout.pages[0].title = 'Loaded';
    ed.addWidget('label');
    ed.load(layout, 'C:\\layouts\\desk.json');
    expect(ed.page.title).toBe('Loaded');
    expect(ed.dirty).toBe(false);
    expect(ed.canUndo).toBe(false);
    expect(ed.filePath).toBe('C:\\layouts\\desk.json');
  });

  it('writes two-space JSON with a final newline', () => {
    const text = ed.json();
    expect(text.endsWith('}\n')).toBe(true);
    expect(text).toContain('\n  "version": 1');
  });
});
