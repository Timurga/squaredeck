<script lang="ts">
  // A colour: picker plus hex text. Optional colours can be cleared, and then
  // show the colour the widget falls back to.
  import { editor } from '../editor.svelte';
  import { gesture } from '../fields';

  const HEX = /^#[0-9A-Fa-f]{6}$/;

  let {
    label,
    value,
    fallback,
    optional = true,
    set,
  }: {
    label: string;
    value: string | undefined;
    fallback: string;
    optional?: boolean;
    set: (v: string | undefined) => void;
  } = $props();

  // The picker only understands #rrggbb.
  const shown = $derived(value && HEX.test(value) ? value : HEX.test(fallback) ? fallback : '#000000');
</script>

<div class="color" role="group" aria-label={label}>
  <span class="name">{label}</span>
  <span class="inputs">
    <input
      type="color"
      value={shown}
      aria-label="{label} picker"
      use:gesture
      oninput={(e) => editor.update(() => set(e.currentTarget.value.toUpperCase()))}
    />
    <input
      class="hex"
      aria-label="{label} hex"
      value={value ?? ''}
      placeholder={fallback}
      spellcheck="false"
      maxlength="7"
      use:gesture
      oninput={(e) => {
        const v = e.currentTarget.value.trim();
        if (HEX.test(v)) editor.update(() => set(v.toUpperCase()));
        else if (v === '' && optional) editor.update(() => set(undefined));
      }}
    />
    {#if optional && value !== undefined}
      <button class="icon" title="Use the default" aria-label="Clear {label}" onclick={() => editor.change(() => set(undefined))}
        >×</button
      >
    {/if}
  </span>
</div>

<style>
  .color {
    display: grid;
    grid-template-columns: 88px 1fr;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
  }
  .name {
    color: var(--muted);
  }
  .inputs {
    display: flex;
    gap: 4px;
    align-items: center;
    min-width: 0;
  }
  .hex {
    flex: 1;
    width: 0;
    font-family: ui-monospace, Consolas, monospace;
  }
</style>
