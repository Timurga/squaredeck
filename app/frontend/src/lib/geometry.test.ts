import { describe, expect, it } from 'vitest';
import { clampBox, HANDLES, MIN_SIZE, moveBox, resizeBox, snap } from './geometry';

const screen = { width: 480, height: 480 };
const box = { x: 100, y: 100, w: 80, h: 40 };

describe('snap', () => {
  it('rounds to the grid', () => {
    expect(snap(13)).toBe(12);
    expect(snap(14)).toBe(16);
    expect(snap(13, 1)).toBe(13);
  });
});

describe('clampBox', () => {
  it('pushes a box back onto the screen', () => {
    expect(clampBox({ x: -5, y: 470, w: 80, h: 40 }, screen)).toEqual({ x: 0, y: 440, w: 80, h: 40 });
  });

  it('shrinks a box bigger than the screen', () => {
    expect(clampBox({ x: 0, y: 0, w: 900, h: 2 }, screen)).toEqual({ x: 0, y: 0, w: 480, h: MIN_SIZE });
  });
});

describe('moveBox', () => {
  it('moves by the snapped distance', () => {
    expect(moveBox(box, 9, -3, screen)).toEqual({ x: 108, y: 96, w: 80, h: 40 });
  });

  it('stops at the edges', () => {
    expect(moveBox(box, 1000, -1000, screen)).toEqual({ x: 400, y: 0, w: 80, h: 40 });
  });
});

describe('resizeBox', () => {
  it('keeps the opposite edge in place', () => {
    expect(resizeBox(box, 'se', 20, 20, screen)).toEqual({ x: 100, y: 100, w: 100, h: 60 });
    expect(resizeBox(box, 'nw', 20, 20, screen)).toEqual({ x: 120, y: 120, w: 60, h: 20 });
    expect(resizeBox(box, 'e', 20, 20, screen)).toEqual({ x: 100, y: 100, w: 100, h: 40 });
    expect(resizeBox(box, 'n', 20, -20, screen)).toEqual({ x: 100, y: 80, w: 80, h: 60 });
  });

  it.each(HANDLES)('never goes below the minimum size or off the screen (%s)', (handle) => {
    for (const d of [-1000, 1000]) {
      const r = resizeBox(box, handle, d, d, screen);
      expect(r.w).toBeGreaterThanOrEqual(MIN_SIZE);
      expect(r.h).toBeGreaterThanOrEqual(MIN_SIZE);
      expect(r.x).toBeGreaterThanOrEqual(0);
      expect(r.y).toBeGreaterThanOrEqual(0);
      expect(r.x + r.w).toBeLessThanOrEqual(480);
      expect(r.y + r.h).toBeLessThanOrEqual(480);
    }
  });
});
