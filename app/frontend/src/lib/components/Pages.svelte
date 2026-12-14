<script lang="ts">
  import { editor } from '../editor.svelte';

  const MAX_PAGES = 16;
</script>

<h2>Pages</h2>
<p class="hint">Swipe left and right on the screen to switch.</p>
<ol class="pages">
  {#each editor.layout.pages as page, i (i)}
    <li class:active={i === editor.pageIndex}>
      <button class="name" onclick={() => editor.showPage(i)} title="Show this page">
        <span>{page.title || page.id}</span>
        <small>{page.widgets.length}</small>
      </button>
      <span class="tools">
        <button class="icon" aria-label="Move up" title="Move up" disabled={i === 0} onclick={() => editor.movePage(i, -1)}>↑</button>
        <button
          class="icon"
          aria-label="Move down"
          title="Move down"
          disabled={i === editor.layout.pages.length - 1}
          onclick={() => editor.movePage(i, 1)}>↓</button
        >
        <button
          class="icon"
          aria-label="Delete page"
          title="Delete page"
          disabled={editor.layout.pages.length <= 1}
          onclick={() => editor.deletePage(i)}>×</button
        >
      </span>
    </li>
  {/each}
</ol>
<button class="add" onclick={() => editor.addPage()} disabled={editor.layout.pages.length >= MAX_PAGES}>+ Add page</button>

<style>
  .hint {
    margin: 0 0 8px;
    color: var(--muted);
    font-size: 12px;
  }
  .pages {
    list-style: none;
    margin: 0 0 8px;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  li {
    display: flex;
    gap: 2px;
    align-items: center;
    border-radius: 6px;
  }
  li.active .name {
    border-color: var(--accent);
  }
  .name {
    flex: 1;
    display: flex;
    justify-content: space-between;
    gap: 6px;
    text-align: left;
    min-width: 0;
  }
  .name span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .name small {
    color: var(--muted);
  }
  .tools {
    display: flex;
    gap: 2px;
  }
  .tools .icon {
    padding: 2px 4px;
    min-width: 20px;
  }
  .add {
    width: 100%;
  }
</style>
