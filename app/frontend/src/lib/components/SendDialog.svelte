<script lang="ts">
  // Picks the screen's serial port and sends the layout to it.
  import { onMount } from 'svelte';
  import { editor } from '../editor.svelte';
  import { inDesktopApp, listPorts, sendLayout, type DeviceInfo, type PortInfo } from '../backend';

  let { onclose }: { onclose: () => void } = $props();

  let dialog: HTMLDialogElement | undefined = $state();
  let ports = $state<PortInfo[]>([]);
  let port = $state('');
  let busy = $state(false);
  let error = $state('');
  let sent = $state<DeviceInfo | null>(null);

  const desktop = inDesktopApp();
  const problems = $derived(editor.problems.length);

  async function refresh(): Promise<void> {
    error = '';
    try {
      ports = await listPorts();
      if (!ports.some((p) => p.name === port)) port = (ports.find((p) => p.likely) ?? ports[0])?.name ?? '';
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  async function send(): Promise<void> {
    busy = true;
    error = '';
    sent = null;
    try {
      sent = await sendLayout(port, editor.json());
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  onMount(() => {
    dialog?.showModal();
    if (desktop) refresh();
  });
</script>

<dialog bind:this={dialog} onclose={onclose}>
  <h3>Send to screen</h3>
  {#if !desktop}
    <p>Sending over USB works in the desktop app. In a plain browser you can save the file instead.</p>
  {:else}
    <p class="muted">Connect the screen with a USB-C data cable. It shows up as a serial port.</p>
    <div class="row">
      <select bind:value={port} disabled={busy || ports.length === 0} aria-label="Serial port">
        {#if ports.length === 0}<option value="">No serial ports found</option>{/if}
        {#each ports as p (p.name)}
          <option value={p.name}>{p.name}{p.description ? ` · ${p.description}` : ''}{p.likely ? ' (ESP32)' : ''}</option>
        {/each}
      </select>
      <button onclick={refresh} disabled={busy}>Refresh</button>
    </div>
    {#if problems > 0}
      <p class="warn">
        The layout has {problems} problem{problems === 1 ? '' : 's'}. The screen would reject it, so fix
        {problems === 1 ? 'it' : 'them'} first.
      </p>
    {/if}
    {#if error}<p class="bad" role="alert">{error}</p>{/if}
    {#if sent}
      <p class="ok">Sent. The screen runs firmware {sent.firmware} ({sent.width}×{sent.height}).</p>
    {/if}
  {/if}
  <div class="actions">
    <button onclick={() => dialog?.close()}>{sent ? 'Done' : 'Cancel'}</button>
    {#if desktop}
      <button class="primary" onclick={send} disabled={busy || !port || problems > 0}>
        {busy ? 'Sending…' : 'Send'}
      </button>
    {/if}
  </div>
</dialog>

<style>
  dialog {
    background: var(--panel);
    color: var(--text);
    border: 1px solid var(--line);
    border-radius: 10px;
    padding: 18px 20px;
    width: min(460px, 90vw);
  }
  dialog::backdrop {
    background: #0009;
  }
  h3 {
    margin: 0 0 8px;
  }
  .row {
    display: flex;
    gap: 6px;
  }
  .row select {
    flex: 1;
  }
  .muted {
    color: var(--muted);
  }
  .warn {
    color: var(--warn);
  }
  .bad {
    color: var(--danger);
  }
  .ok {
    color: var(--ok);
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 6px;
    margin-top: 16px;
  }
</style>
