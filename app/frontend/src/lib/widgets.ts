import type { Action, Layout, Widget, WidgetType } from './types';
import { screenSize } from './types';
import { clampBox } from './geometry';

/** A field the properties panel can edit. Mirrors the per-type fields in docs/layout.md. */
export type FieldKind = 'text' | 'number' | 'integer' | 'boolean' | 'dataKey' | 'asset';

export interface FieldSpec {
  key: keyof Widget;
  label: string;
  kind: FieldKind;
  required?: boolean;
  min?: number;
  max?: number;
  placeholder?: string;
}

export interface WidgetKind {
  type: WidgetType;
  label: string;
  description: string;
  size: { w: number; h: number };
  defaults: Partial<Widget>;
  fields: FieldSpec[];
  thresholds: boolean;
  action: boolean;
}

const bind: FieldSpec = { key: 'bind', label: 'Data', kind: 'dataKey', required: true, placeholder: 'cpu.temp' };
const title: FieldSpec = { key: 'title', label: 'Caption', kind: 'text' };
const unit: FieldSpec = { key: 'unit', label: 'Unit', kind: 'text', placeholder: '°C' };
const decimals: FieldSpec = { key: 'decimals', label: 'Decimals', kind: 'integer', min: 0, max: 3, placeholder: '0' };
const min: FieldSpec = { key: 'min', label: 'Min', kind: 'number', required: true };
const max: FieldSpec = { key: 'max', label: 'Max', kind: 'number', required: true };

/** Drag data type for palette drops, so the canvas ignores unrelated drops such as files. */
export const DRAG_TYPE = 'application/x-squaredeck-widget';

export const WIDGET_KINDS: WidgetKind[] = [
  {
    type: 'label', label: 'Text', description: 'Fixed text',
    size: { w: 200, h: 40 }, defaults: { text: 'Text' },
    fields: [{ key: 'text', label: 'Text', kind: 'text', required: true }],
    thresholds: false, action: false,
  },
  {
    type: 'value', label: 'Number', description: 'A live value with a caption',
    size: { w: 200, h: 56 }, defaults: { bind: 'cpu.load', title: 'CPU load', unit: '%', decimals: 0 },
    fields: [bind, title, unit, decimals],
    thresholds: true, action: false,
  },
  {
    type: 'arc', label: 'Gauge', description: 'Round gauge for a live value',
    size: { w: 200, h: 200 }, defaults: { bind: 'cpu.temp', min: 20, max: 100, title: 'CPU', unit: '°C' },
    fields: [bind, min, max, title, unit, decimals],
    thresholds: true, action: false,
  },
  {
    type: 'bar', label: 'Bar', description: 'Progress bar for a live value',
    size: { w: 320, h: 28 }, defaults: { bind: 'gpu.load', min: 0, max: 100, title: 'GPU load' },
    fields: [bind, min, max, title, { key: 'vertical', label: 'Vertical', kind: 'boolean' }],
    thresholds: true, action: false,
  },
  {
    type: 'chart', label: 'Chart', description: 'Recent values as a line',
    size: { w: 320, h: 120 }, defaults: { bind: 'cpu.load', min: 0, max: 100, title: 'CPU load', points: 60 },
    fields: [bind, min, max, title, { key: 'points', label: 'Points (1 per second)', kind: 'integer', min: 10, max: 240 }],
    thresholds: false, action: false,
  },
  {
    type: 'button', label: 'Button', description: 'Starts a program, presses keys, opens a page',
    size: { w: 144, h: 144 }, defaults: { text: 'Button', action: { type: 'run', target: 'steam://open/main' } },
    fields: [
      { key: 'text', label: 'Text', kind: 'text' },
      { key: 'icon', label: 'Icon file', kind: 'asset', placeholder: 'cs2.png' },
    ],
    thresholds: false, action: true,
  },
  {
    type: 'image', label: 'Image', description: 'A picture from the assets folder',
    size: { w: 120, h: 120 }, defaults: { src: 'logo.png' },
    fields: [{ key: 'src', label: 'Image file', kind: 'asset', required: true, placeholder: 'logo.png' }],
    thresholds: false, action: false,
  },
  {
    type: 'clock', label: 'Clock', description: 'Time from the PC',
    size: { w: 240, h: 48 }, defaults: { date: true },
    fields: [
      { key: 'seconds', label: 'Seconds', kind: 'boolean' },
      { key: 'date', label: 'Date', kind: 'boolean' },
    ],
    thresholds: false, action: false,
  },
];

export function kindOf(type: WidgetType): WidgetKind {
  const k = WIDGET_KINDS.find((k) => k.type === type);
  if (!k) throw new Error(`unknown widget type ${type}`);
  return k;
}

/** Every widget id in use, on all pages: the device reports taps by id, so ids are global. */
export function usedIds(layout: Layout): Set<string> {
  return new Set(layout.pages.flatMap((p) => p.widgets.map((w) => w.id)));
}

/** A readable id that is not taken yet: button1, button2, ... */
export function nextId(base: string, taken: Set<string>): string {
  for (let n = 1; ; n++) {
    const id = `${base}${n}`;
    if (!taken.has(id)) return id;
  }
}

/** Default action for each action type, used when the user switches the type. */
export function defaultAction(type: Action['type'], firstPage: string): Action {
  switch (type) {
    case 'run': return { type, target: '' };
    case 'hotkey': return { type, keys: 'ctrl+shift+m' };
    case 'media': return { type, key: 'play_pause' };
    case 'page': return { type, page: firstPage };
    case 'event': return { type, name: 'my.event' };
  }
}

/** Creates a widget of the given type, centred on the screen, with an unused id. */
export function createWidget(type: WidgetType, layout: Layout, at?: { x: number; y: number }): Widget {
  const kind = kindOf(type);
  const screen = screenSize(layout);
  const w = Math.min(kind.size.w, screen.width);
  const h = Math.min(kind.size.h, screen.height);
  const x = at ? at.x : Math.round((screen.width - w) / 2);
  const y = at ? at.y : Math.round((screen.height - h) / 2);
  const box = clampBox({ x, y, w, h }, screen);
  return {
    id: nextId(type, usedIds(layout)),
    type,
    ...box,
    ...structuredClone(kind.defaults),
  };
}

/** Copy of a widget with a fresh id, shifted so it does not hide the original. */
export function duplicateWidget(widget: Widget, layout: Layout): Widget {
  const screen = screenSize(layout);
  const copy = structuredClone(widget);
  copy.id = nextId(widget.type, usedIds(layout));
  Object.assign(copy, clampBox({ x: widget.x + 16, y: widget.y + 16, w: widget.w, h: widget.h }, screen));
  return copy;
}

/** A small layout to start from: one stats page and one launcher page. */
export function starterLayout(): Layout {
  const layout: Layout = {
    version: 1,
    screen: { width: 480, height: 480 },
    theme: { background: '#0B0F14', foreground: '#E6EDF3', accent: '#4CC2FF', muted: '#7D8590' },
    pages: [
      { id: 'stats', title: 'Stats', widgets: [] },
      { id: 'launch', title: 'Launch', widgets: [] },
    ],
  };
  const stats = layout.pages[0].widgets;
  stats.push({ ...createWidget('arc', layout, { x: 24, y: 16 }), id: 'cpuTemp', w: 208, h: 208 });
  stats.push({
    ...createWidget('arc', layout, { x: 248, y: 16 }), id: 'gpuTemp', w: 208, h: 208, bind: 'gpu.temp', title: 'GPU',
  });
  stats.push({ ...createWidget('bar', layout, { x: 24, y: 248 }), id: 'gpuLoad', w: 432 });
  stats.push({ ...createWidget('clock', layout, { x: 24, y: 420 }), id: 'clock', w: 432, style: { align: 'center' } });
  layout.pages[1].widgets.push({
    ...createWidget('button', layout, { x: 12, y: 12 }), id: 'steam', text: 'Steam',
  });
  return layout;
}
