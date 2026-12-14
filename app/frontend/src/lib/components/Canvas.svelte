<script lang="ts">
  // The screen preview: widgets drawn at their real size, scaled to fit, with
  // drag to move, handles to resize, and drop from the palette.
  import { editor } from '../editor.svelte';
  import { themeOf, type Widget, type WidgetType } from '../types';
  import { DRAG_TYPE, kindOf } from '../widgets';
  import { GRID, HANDLES, moveBox, resizeBox, snap, type Box, type Handle } from '../geometry';
  import WidgetView from './WidgetView.svelte';

  /** Pointer travel, in window pixels, before a press turns into a drag. */
  const DRAG_THRESHOLD = 3;
  const MARGIN = 48;

  let stageWidth = $state(0);
  let stageHeight = $state(0);
  let screenEl: HTMLDivElement | undefined = $state();

  const theme = $derived(themeOf(editor.layout));
  const width = $derived(editor.screen.width);
  const height = $derived(editor.screen.height);
  const scale = $derived(
    Math.max(0.25, Math.min(2, (stageWidth - MARGIN) / width, (stageHeight - MARGIN) / height)),
  );
  const background = $derived(editor.page.background ?? theme.background);

  interface Drag {
    widget: Widget;
    start: Box;
    handle: Handle | null;
    x: number;
    y: number;
    moved: boolean;
  }
  let drag: Drag | null = null;

  function startDrag(e: PointerEvent, widget: Widget, handle: Handle | null): void {
    if (e.button !== 0) return;
    e.stopPropagation();
    e.preventDefault();
    editor.select(widget.id);
    drag = {
      widget,
      start: { x: widget.x, y: widget.y, w: widget.w, h: widget.h },
      handle,
      x: e.clientX,
      y: e.clientY,
      moved: handle !== null,
    };
    editor.beginGesture();
  }

  function onPointerMove(e: PointerEvent): void {
    if (!drag) return;
    const px = e.clientX - drag.x;
    const py = e.clientY - drag.y;
    if (!drag.moved && Math.hypot(px, py) < DRAG_THRESHOLD) return;
    drag.moved = true;
    const grid = e.altKey ? 1 : GRID;
    const dx = px / scale;
    const dy = py / scale;
    const box = drag.handle
      ? resizeBox(drag.start, drag.handle, dx, dy, editor.screen, grid)
      : moveBox(drag.start, dx, dy, editor.screen, grid);
    const w = drag.widget;
    if (box.x !== w.x || box.y !== w.y || box.w !== w.w || box.h !== w.h) editor.setBox(w, box);
  }

  function endDrag(): void {
    if (!drag) return;
    drag = null;
    editor.endGesture();
  }

  function onScreenPointerDown(e: PointerEvent): void {
    if (e.target === e.currentTarget) editor.select(null);
  }

  function onDragOver(e: DragEvent): void {
    if (!e.dataTransfer?.types.includes(DRAG_TYPE)) return;
    e.preventDefault();
    e.dataTransfer.dropEffect = 'copy';
  }

  function onDrop(e: DragEvent): void {
    const type = e.dataTransfer?.getData(DRAG_TYPE) as WidgetType | undefined;
    if (!type || !screenEl) return;
    e.preventDefault();
    const rect = screenEl.getBoundingClientRect();
    const size = kindOf(type).size;
    const x = snap((e.clientX - rect.left) / scale - size.w / 2);
    const y = snap((e.clientY - rect.top) / scale - size.h / 2);
    editor.addWidget(type, { x, y });
  }
</script>

<svelte:window onpointermove={onPointerMove} onpointerup={endDrag} onpointercancel={endDrag} onblur={endDrag} />

<div class="canvas">
  <div class="bar">
    <span>
      Page {editor.pageIndex + 1} of {editor.layout.pages.length}:
      <strong>{editor.page.title || editor.page.id}</strong>
    </span>
    <span class="muted">
      {#if editor.selected}
        {editor.selected.id} · x {editor.selected.x} y {editor.selected.y} · {editor.selected.w}×{editor.selected.h}
      {:else}
        {width}×{height} · drag to move, Alt for 1 px steps
      {/if}
    </span>
  </div>

  <div
    class="stage"
    role="presentation"
    bind:clientWidth={stageWidth}
    bind:clientHeight={stageHeight}
    onpointerdown={onScreenPointerDown}
  >
    <div class="holder" style:width="{width * scale}px" style:height="{height * scale}px">
      <div
        bind:this={screenEl}
        class="screen"
        role="application"
        aria-label="Screen preview"
        style:width="{width}px"
        style:height="{height}px"
        style:transform="scale({scale})"
        style:background
        style:--handle="{8 / scale}px"
        style:--outline="{1.5 / scale}px"
        onpointerdown={onScreenPointerDown}
        ondragover={onDragOver}
        ondrop={onDrop}
      >
        {#each editor.page.widgets as widget, i (i)}
          {@const selected = widget.id === editor.selectedId}
          <div
            class="frame"
            class:selected
            role="button"
            tabindex="-1"
            title={widget.id}
            style:left="{widget.x}px"
            style:top="{widget.y}px"
            style:width="{widget.w}px"
            style:height="{widget.h}px"
            onpointerdown={(e) => startDrag(e, widget, null)}
          >
            <WidgetView {widget} {theme} />
            {#if selected}
              {#each HANDLES as handle (handle)}
                <span
                  class="handle {handle}"
                  role="presentation"
                  onpointerdown={(e) => startDrag(e, widget, handle)}
                ></span>
              {/each}
            {/if}
          </div>
        {/each}
      </div>
    </div>
  </div>
</div>

<style>
  .canvas {
    display: flex;
    flex-direction: column;
    height: 100%;
  }
  .bar {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    padding: 6px 12px;
    border-bottom: 1px solid var(--line);
    white-space: nowrap;
    overflow: hidden;
  }
  .muted {
    color: var(--muted);
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .stage {
    flex: 1;
    min-height: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: var(--bg);
    background-image: radial-gradient(var(--line) 1px, transparent 1px);
    background-size: 16px 16px;
  }
  .holder {
    position: relative;
    flex: none;
    box-shadow:
      0 0 0 10px #05070a,
      0 0 0 11px var(--line),
      0 12px 40px #000a;
    border-radius: 2px;
  }
  .screen {
    position: absolute;
    left: 0;
    top: 0;
    transform-origin: 0 0;
    overflow: hidden;
    touch-action: none;
    user-select: none;
  }
  .frame {
    position: absolute;
    cursor: move;
    outline: none;
  }
  .frame :global(.widget) {
    pointer-events: none;
  }
  .frame:hover {
    box-shadow: 0 0 0 var(--outline) #4cc2ff66;
  }
  .frame.selected {
    box-shadow: 0 0 0 var(--outline) var(--accent);
    z-index: 1;
  }
  .handle {
    position: absolute;
    width: var(--handle);
    height: var(--handle);
    margin: calc(var(--handle) / -2);
    background: #fff;
    border: var(--outline) solid var(--accent);
    border-radius: 2px;
  }
  .handle.nw,
  .handle.n,
  .handle.ne {
    top: 0;
  }
  .handle.sw,
  .handle.s,
  .handle.se {
    top: 100%;
  }
  .handle.e,
  .handle.w {
    top: 50%;
  }
  .handle.nw,
  .handle.w,
  .handle.sw {
    left: 0;
  }
  .handle.ne,
  .handle.e,
  .handle.se {
    left: 100%;
  }
  .handle.n,
  .handle.s {
    left: 50%;
  }
  .handle.nw,
  .handle.se {
    cursor: nwse-resize;
  }
  .handle.ne,
  .handle.sw {
    cursor: nesw-resize;
  }
  .handle.n,
  .handle.s {
    cursor: ns-resize;
  }
  .handle.e,
  .handle.w {
    cursor: ew-resize;
  }
</style>
