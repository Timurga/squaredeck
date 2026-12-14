import { describe, expect, it } from 'vitest';
import { History } from './history';

describe('History', () => {
  it('undoes and redoes in order', () => {
    const h = new History();
    h.record('a');
    h.record('b');
    expect(h.undo('c')).toBe('b');
    expect(h.undo('b')).toBe('a');
    expect(h.undo('a')).toBeUndefined();
    expect(h.redo('a')).toBe('b');
    expect(h.redo('b')).toBe('c');
    expect(h.canRedo).toBe(false);
  });

  it('skips a repeat of the last snapshot', () => {
    const h = new History();
    h.record('a');
    h.record('a');
    h.undo('b');
    expect(h.canUndo).toBe(false);
  });

  it('forgets redo after a new change', () => {
    const h = new History();
    h.record('a');
    h.undo('b');
    h.record('a');
    expect(h.canRedo).toBe(false);
  });

  it('keeps at most the limit', () => {
    const h = new History(3);
    for (const s of ['a', 'b', 'c', 'd']) h.record(s);
    expect(h.undo('e')).toBe('d');
    expect(h.undo('d')).toBe('c');
    expect(h.undo('c')).toBe('b');
    expect(h.undo('b')).toBeUndefined();
  });
});
