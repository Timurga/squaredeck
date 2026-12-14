export interface Box {
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface Size {
  width: number;
  height: number;
}

/** Positions snap to this grid while dragging. Hold Alt to place freely. */
export const GRID = 4;
export const MIN_SIZE = 8;

export function snap(v: number, grid = GRID): number {
  return Math.round(v / grid) * grid;
}

/** Keeps a box fully on the screen, shrinking it only if it is bigger than the screen. */
export function clampBox(box: Box, screen: Size): Box {
  const w = Math.max(MIN_SIZE, Math.min(Math.round(box.w), screen.width));
  const h = Math.max(MIN_SIZE, Math.min(Math.round(box.h), screen.height));
  const x = Math.max(0, Math.min(Math.round(box.x), screen.width - w));
  const y = Math.max(0, Math.min(Math.round(box.y), screen.height - h));
  return { x, y, w, h };
}

/** Moves a box by dx, dy screen pixels, snapped and kept on the screen. */
export function moveBox(start: Box, dx: number, dy: number, screen: Size, grid = GRID): Box {
  return clampBox({ ...start, x: snap(start.x + dx, grid), y: snap(start.y + dy, grid) }, screen);
}

/** Which edges a resize handle drags: n, s, e, w or a corner like se. */
export type Handle = 'n' | 's' | 'e' | 'w' | 'ne' | 'nw' | 'se' | 'sw';
export const HANDLES: Handle[] = ['nw', 'n', 'ne', 'e', 'se', 's', 'sw', 'w'];

/** Resizes a box by dragging one handle; the opposite edge stays put. */
export function resizeBox(start: Box, handle: Handle, dx: number, dy: number, screen: Size, grid = GRID): Box {
  let left = start.x;
  let top = start.y;
  let right = start.x + start.w;
  let bottom = start.y + start.h;
  if (handle.includes('w')) left = Math.min(snap(left + dx, grid), right - MIN_SIZE);
  if (handle.includes('e')) right = Math.max(snap(right + dx, grid), left + MIN_SIZE);
  if (handle.includes('n')) top = Math.min(snap(top + dy, grid), bottom - MIN_SIZE);
  if (handle.includes('s')) bottom = Math.max(snap(bottom + dy, grid), top + MIN_SIZE);
  left = Math.max(0, left);
  top = Math.max(0, top);
  right = Math.min(screen.width, right);
  bottom = Math.min(screen.height, bottom);
  return { x: left, y: top, w: right - left, h: bottom - top };
}
