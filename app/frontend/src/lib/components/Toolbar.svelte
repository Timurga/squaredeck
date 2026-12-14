<script lang="ts">
  import { editor } from '../editor.svelte';

  let {
    newLayout,
    open,
    save,
    saveAs,
    send,
  }: {
    newLayout: () => void;
    open: () => void;
    save: () => void;
    saveAs: () => void;
    send: () => void;
  } = $props();

  const fileName = $derived(editor.filePath ? editor.filePath.split(/[\\/]/).pop() : 'Untitled');
</script>

<div class="toolbar">
  <span class="brand">squaredeck</span>
  <div class="group">
    <button onclick={newLayout} title="New layout (Ctrl+N)">New</button>
    <button onclick={open} title="Open layout.json (Ctrl+O)">Open…</button>
    <button onclick={save} title="Save (Ctrl+S)">Save</button>
    <button onclick={saveAs} title="Save as (Ctrl+Shift+S)">Save as…</button>
  </div>
  <div class="group">
    <button class="icon" onclick={() => editor.undo()} disabled={!editor.canUndo} title="Undo (Ctrl+Z)" aria-label="Undo">↶</button>
    <button class="icon" onclick={() => editor.redo()} disabled={!editor.canRedo} title="Redo (Ctrl+Shift+Z)" aria-label="Redo">↷</button>
  </div>
  <span class="file" title={editor.filePath || 'Not saved yet'}>
    {fileName}{#if editor.dirty}<span class="dirty" aria-label="unsaved changes"> •</span>{/if}
  </span>
  <span class="spacer"></span>
  <span class="status">
    {#if !editor.validated}
      <span class="muted">Not checked</span>
    {:else if editor.problems.length === 0}
      <span class="ok">✓ Valid</span>
    {:else}
      <span class="bad">{editor.problems.length} problem{editor.problems.length === 1 ? '' : 's'}</span>
    {/if}
  </span>
  <button class="primary" onclick={send} title="Send the layout to the screen over USB">Send to screen</button>
</div>

<style>
  .toolbar {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 8px 12px;
  }
  .brand {
    font-weight: 700;
    letter-spacing: 0.02em;
  }
  .group {
    display: flex;
    gap: 4px;
  }
  .file {
    color: var(--muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 30vw;
  }
  .dirty {
    color: var(--warn);
  }
  .spacer {
    flex: 1;
  }
  .muted {
    color: var(--muted);
  }
  .ok {
    color: var(--ok);
  }
  .bad {
    color: var(--danger);
  }
</style>
