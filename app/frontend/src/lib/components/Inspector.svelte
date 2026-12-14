<script lang="ts">
  // Properties of the selected widget, or of the page and theme when nothing is selected.
  import { editor } from '../editor.svelte';
  import { defaultAction, kindOf, type FieldSpec } from '../widgets';
  import { FONT_SIZES, MEDIA_KEYS, themeOf, type Action, type ActionType, type Style, type Theme, type Widget } from '../types';
  import { KNOWN_KEYS } from '../sample';
  import { gesture, readNumber, setField } from '../fields';
  import ColorField from './ColorField.svelte';

  type InputEvent = Event & { currentTarget: HTMLInputElement };

  const ACTIONS: { type: ActionType; label: string }[] = [
    { type: 'run', label: 'Open a program or link' },
    { type: 'hotkey', label: 'Press keys' },
    { type: 'media', label: 'Media key' },
    { type: 'page', label: 'Show a page' },
    { type: 'event', label: 'Send an event to a plugin' },
  ];
  const MEDIA_LABELS: Record<string, string> = {
    play_pause: 'Play / pause',
    next: 'Next track',
    previous: 'Previous track',
    volume_up: 'Volume up',
    volume_down: 'Volume down',
    mute: 'Mute',
  };
  const THRESHOLD_COLORS = ['#D29922', '#F85149', '#3FB950', '#A371F7'];
  const MAX_THRESHOLDS = 4;

  const w = $derived(editor.selected);
  const kind = $derived(w ? kindOf(w.type) : undefined);
  const theme = $derived(themeOf(editor.layout));

  function setText(obj: object, key: string, required = false) {
    return (e: InputEvent) => {
      const v = e.currentTarget.value;
      editor.update(() => setField(obj, key as never, required || v !== '' ? v : undefined));
    };
  }

  function setNumber(obj: object, key: string, integer: boolean, required = false) {
    return (e: InputEvent) => {
      const n = readNumber(e.currentTarget, integer);
      if (n === null || (n === undefined && required)) return;
      editor.update(() => setField(obj, key as never, n));
    };
  }

  function setBool(obj: object, key: string) {
    return (e: InputEvent) => {
      const v = e.currentTarget.checked;
      editor.change(() => setField(obj, key as never, v || undefined));
    };
  }

  function fieldValue(widget: Widget, spec: FieldSpec): string {
    const v = widget[spec.key];
    return v === undefined || typeof v === 'object' ? '' : String(v);
  }

  function setStyle(widget: Widget, key: keyof Style, value: unknown): void {
    if (!widget.style) widget.style = {};
    setField(widget.style, key, value);
    if (Object.keys(widget.style).length === 0) delete widget.style;
  }

  function setTheme(key: keyof Theme, value: string | undefined): void {
    if (!editor.layout.theme) editor.layout.theme = {};
    setField(editor.layout.theme, key, value);
  }

  function setActionType(widget: Widget, type: ActionType): void {
    editor.change(() => {
      widget.action = defaultAction(type, editor.layout.pages[0].id);
    });
  }

  function addThreshold(widget: Widget): void {
    const list = widget.thresholds ?? [];
    const min = widget.min ?? 0;
    const max = widget.max ?? 100;
    const last = list.at(-1);
    const at = last ? last.at + Math.max(1, Math.round((max - min) / 10)) : Math.round(min + (max - min) * 0.7);
    const color = THRESHOLD_COLORS[list.length % THRESHOLD_COLORS.length];
    editor.change(() => {
      if (!widget.thresholds) widget.thresholds = [];
      widget.thresholds.push({ at, color });
    });
  }

  function removeThreshold(widget: Widget, i: number): void {
    editor.change(() => {
      widget.thresholds?.splice(i, 1);
      if (widget.thresholds?.length === 0) delete widget.thresholds;
    });
  }

  function actionField(action: Action, key: keyof Action, required: boolean) {
    return setText(action, key, required);
  }
</script>

<datalist id="data-keys">
  {#each KNOWN_KEYS as key (key)}<option value={key}></option>{/each}
</datalist>

{#if w && kind}
  <div class="head">
    <div>
      <strong>{kind.label}</strong>
      <span class="muted">{kind.description}</span>
    </div>
  </div>
  <div class="tools">
    <button onclick={() => editor.duplicateSelected()} title="Duplicate (Ctrl+D)">Duplicate</button>
    <button class="icon" onclick={() => editor.reorderSelected(1)} title="Bring forward" aria-label="Bring forward">▲</button>
    <button class="icon" onclick={() => editor.reorderSelected(-1)} title="Send backward" aria-label="Send backward">▼</button>
    <button class="danger" onclick={() => editor.deleteSelected()} title="Delete (Del)">Delete</button>
  </div>

  <label class="field">
    <span>Id</span>
    <input
      value={w.id}
      spellcheck="false"
      use:gesture
      oninput={(e) => editor.renameSelected(e.currentTarget.value)}
    />
  </label>
  <p class="hint">Plugins and the app see taps by this id.</p>

  <h2>Position</h2>
  <div class="grid4">
    {#each ['x', 'y', 'w', 'h'] as const as key (key)}
      <label class="mini">
        <span>{key}</span>
        <input
          type="number"
          step="1"
          min={key === 'x' || key === 'y' ? 0 : 1}
          value={w[key]}
          use:gesture
          oninput={setNumber(w, key, true, true)}
        />
      </label>
    {/each}
  </div>

  {#if kind.fields.length > 0}
    <h2>{kind.label}</h2>
    {#each kind.fields as spec (spec.key)}
      {#if spec.kind === 'boolean'}
        <label class="check">
          <input type="checkbox" checked={!!w[spec.key]} onchange={setBool(w, spec.key)} />
          {spec.label}
        </label>
      {:else}
        <label class="field">
          <span>{spec.label}{spec.required ? ' *' : ''}</span>
          {#if spec.kind === 'number' || spec.kind === 'integer'}
            <input
              type="number"
              step={spec.kind === 'integer' ? 1 : 'any'}
              min={spec.min}
              max={spec.max}
              placeholder={spec.placeholder}
              value={fieldValue(w, spec)}
              use:gesture
              oninput={setNumber(w, spec.key, spec.kind === 'integer', spec.required)}
            />
          {:else}
            <input
              value={fieldValue(w, spec)}
              placeholder={spec.placeholder}
              list={spec.kind === 'dataKey' ? 'data-keys' : undefined}
              spellcheck="false"
              use:gesture
              oninput={setText(w, spec.key, spec.required)}
            />
          {/if}
        </label>
      {/if}
    {/each}
  {/if}

  {#if kind.thresholds}
    <h2>Colour by value</h2>
    {#each w.thresholds ?? [] as t, i (i)}
      <div class="threshold">
        <label class="mini">
          <span>from</span>
          <input type="number" step="any" value={t.at} use:gesture oninput={setNumber(t, 'at', false, true)} />
        </label>
        <ColorField label="colour" value={t.color} fallback="#F85149" optional={false} set={(v) => v && (t.color = v)} />
        <button class="icon" aria-label="Remove" title="Remove" onclick={() => removeThreshold(w, i)}>×</button>
      </div>
    {/each}
    <button onclick={() => addThreshold(w)} disabled={(w.thresholds?.length ?? 0) >= MAX_THRESHOLDS}>+ Colour step</button>
  {/if}

  {#if kind.action && w.action}
    {@const action = w.action}
    <h2>On tap</h2>
    <label class="field">
      <span>Action</span>
      <select value={action.type} onchange={(e) => setActionType(w, e.currentTarget.value as ActionType)}>
        {#each ACTIONS as a (a.type)}<option value={a.type}>{a.label}</option>{/each}
      </select>
    </label>
    {#if action.type === 'run'}
      <label class="field">
        <span>Open *</span>
        <input
          value={action.target ?? ''}
          placeholder="steam://rungameid/730"
          spellcheck="false"
          use:gesture
          oninput={actionField(action, 'target', true)}
        />
      </label>
      <label class="field">
        <span>Arguments</span>
        <input value={action.args ?? ''} spellcheck="false" use:gesture oninput={actionField(action, 'args', false)} />
      </label>
      <p class="hint">A program path, a file or a link such as steam://rungameid/730.</p>
    {:else if action.type === 'hotkey'}
      <label class="field">
        <span>Keys *</span>
        <input
          value={action.keys ?? ''}
          placeholder="ctrl+shift+m"
          spellcheck="false"
          use:gesture
          oninput={actionField(action, 'keys', true)}
        />
      </label>
      <p class="hint">Lower case, joined with +, e.g. win+shift+s.</p>
    {:else if action.type === 'media'}
      <label class="field">
        <span>Key</span>
        <select
          value={action.key}
          onchange={(e) => {
            const v = e.currentTarget.value as Action['key'];
            editor.change(() => (action.key = v));
          }}
        >
          {#each MEDIA_KEYS as key (key)}<option value={key}>{MEDIA_LABELS[key]}</option>{/each}
        </select>
      </label>
    {:else if action.type === 'page'}
      <label class="field">
        <span>Page</span>
        <select
          value={action.page}
          onchange={(e) => {
            const v = e.currentTarget.value;
            editor.change(() => (action.page = v));
          }}
        >
          {#each editor.layout.pages as p, i (i)}<option value={p.id}>{p.title || p.id}</option>{/each}
        </select>
      </label>
    {:else if action.type === 'event'}
      <label class="field">
        <span>Event *</span>
        <input value={action.name ?? ''} spellcheck="false" use:gesture oninput={actionField(action, 'name', true)} />
      </label>
      <p class="hint">Plugins listening for this name get the tap.</p>
    {/if}
  {/if}

  <h2>Style</h2>
  <ColorField label="Text" value={w.style?.color} fallback={theme.foreground} set={(v) => setStyle(w, 'color', v)} />
  <ColorField
    label="Background"
    value={w.style?.background}
    fallback={w.type === 'button' ? '#161B22' : 'none'}
    set={(v) => setStyle(w, 'background', v)}
  />
  <ColorField label="Border" value={w.style?.border} fallback="none" set={(v) => setStyle(w, 'border', v)} />
  <div class="grid3">
    <label class="mini">
      <span>radius</span>
      <input
        type="number"
        step="1"
        min="0"
        max="512"
        value={w.style?.radius ?? ''}
        placeholder={w.type === 'button' ? '16' : '0'}
        use:gesture
        oninput={(e) => {
          const n = readNumber(e.currentTarget, true);
          if (n !== null) editor.update(() => setStyle(w, 'radius', n));
        }}
      />
    </label>
    <label class="mini">
      <span>size</span>
      <select
        value={w.style?.fontSize ?? ''}
        onchange={(e) => {
          const v = e.currentTarget.value;
          editor.change(() => setStyle(w, 'fontSize', v ? Number(v) : undefined));
        }}
      >
        <option value="">auto</option>
        {#each FONT_SIZES as size (size)}<option value={size}>{size}</option>{/each}
      </select>
    </label>
    <label class="mini">
      <span>align</span>
      <select
        value={w.style?.align ?? ''}
        onchange={(e) => {
          const v = e.currentTarget.value;
          editor.change(() => setStyle(w, 'align', v || undefined));
        }}
      >
        <option value="">auto</option>
        <option value="left">left</option>
        <option value="center">center</option>
        <option value="right">right</option>
      </select>
    </label>
  </div>
{:else}
  {@const page = editor.page}
  <h2>Page</h2>
  <label class="field">
    <span>Id</span>
    <input value={page.id} spellcheck="false" use:gesture oninput={(e) => editor.renamePage(page, e.currentTarget.value)} />
  </label>
  <label class="field">
    <span>Title</span>
    <input value={page.title ?? ''} use:gesture oninput={setText(page, 'title')} />
  </label>
  <ColorField
    label="Background"
    value={page.background}
    fallback={theme.background}
    set={(v) => setField(page, 'background', v)}
  />

  <h2>Theme</h2>
  <ColorField label="Background" value={editor.layout.theme?.background} fallback={theme.background} set={(v) => setTheme('background', v)} />
  <ColorField label="Text" value={editor.layout.theme?.foreground} fallback={theme.foreground} set={(v) => setTheme('foreground', v)} />
  <ColorField label="Accent" value={editor.layout.theme?.accent} fallback={theme.accent} set={(v) => setTheme('accent', v)} />
  <ColorField label="Muted" value={editor.layout.theme?.muted} fallback={theme.muted} set={(v) => setTheme('muted', v)} />

  <h2>Screen</h2>
  <p class="hint">{editor.screen.width}×{editor.screen.height} px. Select a widget to edit it.</p>
{/if}

<style>
  .head {
    display: flex;
    justify-content: space-between;
    margin-bottom: 8px;
  }
  .head .muted {
    display: block;
    color: var(--muted);
    font-size: 12px;
  }
  .tools {
    display: flex;
    gap: 4px;
    margin-bottom: 12px;
  }
  .danger {
    margin-left: auto;
    color: var(--danger);
  }
  .field {
    display: grid;
    grid-template-columns: 88px 1fr;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
  }
  .field > span,
  .mini > span {
    color: var(--muted);
  }
  .check {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-bottom: 6px;
  }
  .hint {
    margin: -2px 0 8px;
    color: var(--muted);
    font-size: 12px;
  }
  .grid4,
  .grid3 {
    display: grid;
    gap: 6px;
  }
  .grid4 {
    grid-template-columns: repeat(4, 1fr);
  }
  .grid3 {
    grid-template-columns: repeat(3, 1fr);
  }
  .mini {
    display: flex;
    flex-direction: column;
    gap: 2px;
    font-size: 12px;
  }
  .mini input,
  .mini select {
    width: 100%;
  }
  .threshold {
    display: grid;
    grid-template-columns: 72px 1fr auto;
    align-items: end;
    gap: 6px;
    margin-bottom: 6px;
  }
  .threshold :global(.color) {
    grid-template-columns: 1fr;
    margin-bottom: 0;
    gap: 2px;
  }
</style>
