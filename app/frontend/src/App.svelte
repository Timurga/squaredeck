<script lang="ts">
  import { editor } from './lib/editor.svelte';
  import { inDesktopApp, setDirty } from './lib/backend';
  import Toolbar from './lib/components/Toolbar.svelte';
  import Palette from './lib/components/Palette.svelte';
  import Pages from './lib/components/Pages.svelte';
  import Canvas from './lib/components/Canvas.svelte';
  import Inspector from './lib/components/Inspector.svelte';
  import Problems from './lib/components/Problems.svelte';
  import SendDialog from './lib/components/SendDialog.svelte';

  let error = $state('');
  let sending = $state(false);

  /** Runs a toolbar or shortcut action and shows its error, if any. */
  async function run(action: () => void | Promise<void>): Promise<void> {
    try {
      error = '';
      await action();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  function confirmDiscard(): boolean {
    return !editor.dirty || confirm('Discard unsaved changes?');
  }

  const actions = {
    newLayout: () => run(() => (confirmDiscard() ? editor.newLayout() : undefined)),
    open: () => run(() => (confirmDiscard() ? editor.open() : undefined)),
    save: () => run(() => editor.save()),
    saveAs: () => run(() => editor.save(true)),
    send: () => (sending = true),
  };

  function isTyping(target: EventTarget | null): boolean {
    const el = target as HTMLElement | null;
    return !!el && (el.tagName === 'INPUT' || el.tagName === 'TEXTAREA' || el.tagName === 'SELECT' || el.isContentEditable);
  }

  function onKeydown(e: KeyboardEvent): void {
    if (sending) return;
    const mod = e.ctrlKey || e.metaKey;
    const key = e.key.toLowerCase();

    // File shortcuts work everywhere, even while typing in a field.
    if (mod && key === 's') {
      e.preventDefault();
      if (e.shiftKey) actions.saveAs();
      else actions.save();
      return;
    }
    if (mod && key === 'o') {
      e.preventDefault();
      actions.open();
      return;
    }
    if (mod && key === 'n') {
      e.preventDefault();
      actions.newLayout();
      return;
    }

    // The rest would fight with editing text, so fields keep their own behaviour.
    if (isTyping(e.target)) return;

    if (mod && key === 'z') {
      e.preventDefault();
      if (e.shiftKey) editor.redo();
      else editor.undo();
    } else if (mod && key === 'y') {
      e.preventDefault();
      editor.redo();
    } else if (mod && key === 'd') {
      e.preventDefault();
      editor.duplicateSelected();
    } else if (key === 'delete' || key === 'backspace') {
      e.preventDefault();
      editor.deleteSelected();
    } else if (key === 'escape') {
      editor.select(null);
    } else if (key.startsWith('arrow') && editor.selected) {
      e.preventDefault();
      const step = e.shiftKey ? 16 : 1;
      const dx = key === 'arrowleft' ? -step : key === 'arrowright' ? step : 0;
      const dy = key === 'arrowup' ? -step : key === 'arrowdown' ? step : 0;
      editor.nudgeSelected(dx, dy);
    }
  }

  // The desktop app asks before closing itself; a browser tab asks here.
  $effect(() => setDirty(editor.dirty));

  function onBeforeUnload(e: BeforeUnloadEvent): void {
    if (editor.dirty && !inDesktopApp()) e.preventDefault();
  }
</script>

<svelte:window onkeydown={onKeydown} onbeforeunload={onBeforeUnload} />

<div class="app">
  <header>
    <Toolbar {...actions} />
  </header>
  {#if error}
    <div class="error" role="alert">
      <span>{error}</span>
      <button class="icon" aria-label="Dismiss" onclick={() => (error = '')}>×</button>
    </div>
  {/if}
  <aside class="left">
    <Palette />
    <Pages />
  </aside>
  <main>
    <Canvas />
  </main>
  <aside class="right">
    <Inspector />
  </aside>
  <footer>
    <Problems />
  </footer>
</div>

{#if sending}
  <SendDialog onclose={() => (sending = false)} />
{/if}

<style>
  .app {
    display: grid;
    grid-template-columns: 220px 1fr 300px;
    grid-template-rows: auto auto 1fr auto;
    grid-template-areas:
      'top top top'
      'err err err'
      'left main right'
      'left foot right';
    height: 100%;
  }
  header {
    grid-area: top;
    border-bottom: 1px solid var(--line);
    background: var(--panel);
  }
  .error {
    grid-area: err;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 6px 12px;
    background: #3d1418;
    border-bottom: 1px solid var(--danger);
  }
  .left,
  .right {
    background: var(--panel);
    overflow-y: auto;
    padding: 12px;
  }
  .left {
    grid-area: left;
    border-right: 1px solid var(--line);
  }
  .right {
    grid-area: right;
    border-left: 1px solid var(--line);
  }
  main {
    grid-area: main;
    min-width: 0;
    min-height: 0;
  }
  footer {
    grid-area: foot;
    border-top: 1px solid var(--line);
    background: var(--panel);
    max-height: 30vh;
    overflow-y: auto;
  }
</style>
