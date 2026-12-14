<script lang="ts">
  import { editor } from '../editor.svelte';
  import { DRAG_TYPE, WIDGET_KINDS } from '../widgets';
  import type { WidgetType } from '../types';

  function onDragStart(e: DragEvent, type: WidgetType): void {
    e.dataTransfer?.setData(DRAG_TYPE, type);
    if (e.dataTransfer) e.dataTransfer.effectAllowed = 'copy';
  }
</script>

<h2>Widgets</h2>
<p class="hint">Click to add, or drag onto the screen.</p>
<div class="kinds">
  {#each WIDGET_KINDS as kind (kind.type)}
    <button
      class="kind"
      draggable="true"
      title={kind.description}
      onclick={() => editor.addWidget(kind.type)}
      ondragstart={(e) => onDragStart(e, kind.type)}
    >
      {kind.label}
    </button>
  {/each}
</div>

<style>
  .hint {
    margin: 0 0 8px;
    color: var(--muted);
    font-size: 12px;
  }
  .kinds {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px;
  }
  .kind {
    text-align: left;
    padding: 6px 8px;
    cursor: grab;
  }
</style>
