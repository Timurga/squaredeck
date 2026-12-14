import { describe, expect, it } from 'vitest';
import type { Action, Layout, Widget } from './types';
import { createWidget, defaultAction, duplicateWidget, nextId, starterLayout, usedIds, WIDGET_KINDS } from './widgets';
import { schemaErrors } from './schema.test-helper';

function withWidget(widget: Widget): Layout {
  return { version: 1, pages: [{ id: 'main', widgets: [widget] }] };
}

/** A schema-valid value for each kind of field, to prove the panel only offers allowed fields. */
function sampleFor(kind: string, key: string): unknown {
  switch (kind) {
    case 'text': return key === 'unit' ? '%' : 'Hello';
    case 'number': return key === 'min' ? 0 : 100;
    case 'integer': return key === 'points' ? 60 : 1;
    case 'boolean': return true;
    case 'dataKey': return 'cpu.temp';
    case 'asset': return 'icon.png';
  }
  throw new Error(`no sample for ${kind}`);
}

describe('widget catalogue', () => {
  it('uses a schema check that does catch mistakes', () => {
    const bad = createWidget('label', starterLayout());
    delete bad.text;
    bad.bind = 'cpu.temp';
    expect(schemaErrors(withWidget(bad)).length).toBeGreaterThan(0);
  });

  it.each(WIDGET_KINDS.map((k) => [k.type]))('a new %s widget is valid', (type) => {
    const layout = starterLayout();
    expect(schemaErrors(withWidget(createWidget(type, layout)))).toEqual([]);
  });

  it.each(WIDGET_KINDS.map((k) => [k.type, k]))('every field the panel offers for %s is allowed', (_, kind) => {
    const widget = createWidget(kind.type, starterLayout());
    for (const f of kind.fields) (widget as unknown as Record<string, unknown>)[f.key] = sampleFor(f.kind, f.key);
    if (kind.thresholds) widget.thresholds = [{ at: 50, color: '#D29922' }, { at: 80, color: '#F85149' }];
    expect(schemaErrors(withWidget(widget))).toEqual([]);
  });

  it('has one entry per widget type in the schema', () => {
    expect(WIDGET_KINDS.map((k) => k.type).sort()).toEqual(
      ['arc', 'bar', 'button', 'chart', 'clock', 'image', 'label', 'value'],
    );
  });

  it.each(['run', 'hotkey', 'media', 'page', 'event'] as Action['type'][])('default %s action is valid', (type) => {
    const layout = starterLayout();
    const button = createWidget('button', layout);
    button.action = defaultAction(type, 'stats');
    // An empty run target is invalid on purpose: the user has to fill it in.
    if (type === 'run') button.action.target = 'notepad.exe';
    expect(schemaErrors(withWidget(button))).toEqual([]);
  });
});

describe('ids', () => {
  it('picks the first free number', () => {
    expect(nextId('button', new Set(['button1', 'button3']))).toBe('button2');
  });

  it('are unique across pages', () => {
    const layout = starterLayout();
    const w = createWidget('arc', layout);
    expect(usedIds(layout).has(w.id)).toBe(false);
  });
});

describe('createWidget', () => {
  it('centres the widget by default', () => {
    const w = createWidget('button', starterLayout());
    expect([w.x, w.y, w.w, w.h]).toEqual([168, 168, 144, 144]);
  });

  it('keeps a dropped widget on the screen', () => {
    const w = createWidget('bar', starterLayout(), { x: 400, y: -20 });
    expect(w.x + w.w).toBeLessThanOrEqual(480);
    expect(w.y).toBe(0);
  });

  it('does not share defaults between widgets', () => {
    const layout = starterLayout();
    const a = createWidget('button', layout);
    const b = createWidget('button', layout);
    a.action!.target = 'changed';
    expect(b.action!.target).not.toBe('changed');
  });
});

describe('duplicateWidget', () => {
  it('gets a new id and a small offset', () => {
    const layout = starterLayout();
    const original = layout.pages[0].widgets[0];
    const copy = duplicateWidget(original, layout);
    expect(copy.id).not.toBe(original.id);
    expect([copy.x, copy.y]).toEqual([original.x + 16, original.y + 16]);
    expect(copy.type).toBe(original.type);
  });
});

describe('starterLayout', () => {
  it('is valid', () => {
    expect(schemaErrors(starterLayout())).toEqual([]);
  });
});
