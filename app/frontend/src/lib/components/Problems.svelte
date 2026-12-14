<script lang="ts">
  import { editor } from '../editor.svelte';
  import { inDesktopApp } from '../backend';

  const desktop = inDesktopApp();
</script>

<div class="problems">
  {#if !desktop}
    <p class="muted">Checks run in the desktop app. In a plain browser the editor only draws and saves.</p>
  {:else if editor.problems.length === 0}
    <p class="ok">No problems. The layout is ready to send.</p>
  {:else}
    <ul>
      {#each editor.problems as problem, i (i)}
        <li>
          <button onclick={() => editor.reveal(problem)} title="Show this widget">
            <code>{problem.path || 'layout'}</code>
            <span>{problem.message}</span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .problems {
    padding: 6px 12px;
  }
  p {
    margin: 0;
  }
  .muted {
    color: var(--muted);
  }
  .ok {
    color: var(--ok);
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  li button {
    display: flex;
    gap: 10px;
    width: 100%;
    text-align: left;
    border: none;
    background: none;
    padding: 3px 4px;
    border-radius: 4px;
  }
  li button:hover {
    background: var(--panel-2);
  }
  code {
    color: var(--danger);
    font-family: ui-monospace, Consolas, monospace;
    flex: none;
  }
</style>
