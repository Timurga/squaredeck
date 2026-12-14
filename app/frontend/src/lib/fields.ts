// Helpers for the properties panel.
import { editor } from './editor.svelte';

/**
 * Svelte action for an input: typing in it is one undo step. The step starts
 * when the field gets focus and ends when it loses focus or its value is
 * committed (Enter, or closing a colour picker).
 */
export function gesture(node: HTMLElement) {
  const begin = () => editor.beginGesture();
  const end = () => editor.endGesture();
  const commit = () => {
    editor.endGesture();
    if (document.activeElement === node) editor.beginGesture();
  };
  node.addEventListener('focus', begin);
  node.addEventListener('blur', end);
  node.addEventListener('change', commit);
  return {
    destroy() {
      node.removeEventListener('focus', begin);
      node.removeEventListener('blur', end);
      node.removeEventListener('change', commit);
    },
  };
}

/** Sets obj[key], or removes the key when value is undefined, so optional fields stay out of the file. */
export function setField<T extends object>(obj: T, key: keyof T, value: unknown): void {
  const o = obj as Record<string, unknown>;
  if (value === undefined) delete o[key as string];
  else o[key as string] = value;
}

/**
 * Reads a number input. Returns undefined for an empty field, null while the
 * text is not a number yet (such as "-"), so the caller can skip the update.
 */
export function readNumber(input: HTMLInputElement, integer: boolean): number | undefined | null {
  if (input.value.trim() === '') return undefined;
  const n = Number(input.value);
  if (!Number.isFinite(n)) return null;
  return integer ? Math.round(n) : n;
}
