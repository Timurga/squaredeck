/**
 * Undo/redo over snapshots. Each snapshot is the layout serialised as JSON, so
 * nothing in history can be changed by later edits.
 */
export class History {
  private past: string[] = [];
  private future: string[] = [];

  constructor(private readonly limit = 200) {}

  /** Records the state before a change. Clears redo. Skips repeats of the last snapshot. */
  record(snapshot: string): void {
    if (this.past.at(-1) === snapshot) return;
    this.past.push(snapshot);
    if (this.past.length > this.limit) this.past.shift();
    this.future = [];
  }

  /** Returns the state to go back to, given the current one, or undefined. */
  undo(current: string): string | undefined {
    const prev = this.past.pop();
    if (prev === undefined) return undefined;
    this.future.push(current);
    return prev;
  }

  redo(current: string): string | undefined {
    const next = this.future.pop();
    if (next === undefined) return undefined;
    this.past.push(current);
    return next;
  }

  get canUndo(): boolean {
    return this.past.length > 0;
  }

  get canRedo(): boolean {
    return this.future.length > 0;
  }

  clear(): void {
    this.past = [];
    this.future = [];
  }
}
