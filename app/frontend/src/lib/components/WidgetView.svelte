<script lang="ts">
  // Draws one widget the way the firmware will, using sample data.
  import type { Theme, Widget } from '../types';
  import { formatValue, sampleSeries, sampleValue, thresholdColor } from '../sample';

  let { widget, theme }: { widget: Widget; theme: Required<Theme> } = $props();

  const fg = $derived(widget.style?.color ?? theme.foreground);
  const fontSize = $derived(widget.style?.fontSize ?? (widget.type === 'value' ? 24 : 18));
  const align = $derived(widget.style?.align ?? (widget.type === 'label' ? 'left' : 'center'));
  const min = $derived(widget.min ?? 0);
  const max = $derived(widget.max ?? 100);
  const value = $derived(sampleValue(widget.bind, min, max));
  const ratio = $derived(max > min ? Math.max(0, Math.min(1, (value - min) / (max - min))) : 0);
  const valueColor = $derived(thresholdColor(value, widget.thresholds, widget.type === 'value' ? fg : theme.accent));
  const text = $derived(formatValue(value, widget.decimals ?? 0, widget.unit ?? ''));

  // Arc: 270 degrees, opening at the bottom, like the LVGL arc default.
  const R = 40;
  const C = 2 * Math.PI * R;
  const SWEEP = 0.75;

  const series = $derived(widget.type === 'chart' ? sampleSeries(widget.bind, widget.points ?? 60, min, max) : []);
  const chartPath = $derived(
    series
      .map((v, i) => `${(i / Math.max(1, series.length - 1)) * 100},${100 - ((v - min) / (max - min || 1)) * 100}`)
      .join(' '),
  );
</script>

<div
  class="widget {widget.type}"
  style:color={fg}
  style:font-size="{fontSize}px"
  style:text-align={align}
  style:background={widget.style?.background ?? (widget.type === 'button' ? '#161B22' : 'transparent')}
  style:border-color={widget.style?.border ?? 'transparent'}
  style:border-radius="{widget.style?.radius ?? (widget.type === 'button' ? 16 : 0)}px"
>
  {#if widget.type === 'label'}
    <div class="fill text" style:justify-content={align === 'left' ? 'flex-start' : align === 'right' ? 'flex-end' : 'center'}>
      {widget.text}
    </div>
  {:else if widget.type === 'value'}
    <div class="stack">
      {#if widget.title}<div class="caption" style:color={theme.muted}>{widget.title}</div>{/if}
      <div class="big" style:color={valueColor}>{text}</div>
    </div>
  {:else if widget.type === 'arc'}
    <svg viewBox="0 0 100 100" class="fill" preserveAspectRatio="xMidYMid meet">
      <circle cx="50" cy="50" r={R} fill="none" stroke={theme.muted} stroke-opacity="0.3" stroke-width="8"
        stroke-linecap="round" stroke-dasharray="{C * SWEEP} {C}" transform="rotate(135 50 50)" />
      <circle cx="50" cy="50" r={R} fill="none" stroke={valueColor} stroke-width="8"
        stroke-linecap="round" stroke-dasharray="{C * SWEEP * ratio} {C}" transform="rotate(135 50 50)" />
      <text x="50" y="54" text-anchor="middle" font-size="14" font-weight="600" fill={fg}>{text}</text>
      {#if widget.title}<text x="50" y="88" text-anchor="middle" font-size="9" fill={theme.muted}>{widget.title}</text>{/if}
    </svg>
  {:else if widget.type === 'bar'}
    <div class="bar" class:vertical={widget.vertical}>
      <div class="track" style:background="{theme.muted}44">
        <div class="fillbar" style:background={valueColor}
          style:width={widget.vertical ? '100%' : `${ratio * 100}%`}
          style:height={widget.vertical ? `${ratio * 100}%` : '100%'}></div>
      </div>
      {#if widget.title && !widget.vertical}
        <span class="bar-title">{widget.title} · {Math.round(value)}</span>
      {/if}
    </div>
  {:else if widget.type === 'chart'}
    <div class="stack chart">
      {#if widget.title}<div class="caption" style:color={theme.muted}>{widget.title}</div>{/if}
      <svg viewBox="0 0 100 100" preserveAspectRatio="none" class="grow">
        <polyline points={chartPath} fill="none" stroke={theme.accent} stroke-width="2" vector-effect="non-scaling-stroke" />
      </svg>
    </div>
  {:else if widget.type === 'button'}
    <div class="stack centered">
      {#if widget.icon}<div class="icon" style:border-color={theme.muted}>{widget.icon}</div>{/if}
      {#if widget.text}<div>{widget.text}</div>{/if}
    </div>
  {:else if widget.type === 'image'}
    <div class="fill placeholder" style:border-color={theme.muted} style:color={theme.muted}>{widget.src}</div>
  {:else if widget.type === 'clock'}
    <div class="fill text" style:justify-content={align === 'left' ? 'flex-start' : align === 'right' ? 'flex-end' : 'center'}>
      14:37{widget.seconds ? ':05' : ''}{#if widget.date}<span style:color={theme.muted}>&nbsp;· Mon 14 Dec</span>{/if}
    </div>
  {/if}
</div>

<style>
  .widget {
    position: absolute;
    inset: 0;
    overflow: hidden;
    border: 1px solid transparent;
    font-family: Montserrat, 'Segoe UI', system-ui, sans-serif;
    line-height: 1.15;
  }
  .fill {
    width: 100%;
    height: 100%;
  }
  .text {
    display: flex;
    align-items: center;
    white-space: nowrap;
    padding: 0 4px;
  }
  .stack {
    display: flex;
    flex-direction: column;
    justify-content: center;
    height: 100%;
    padding: 2px 4px;
    gap: 2px;
  }
  .centered {
    align-items: center;
  }
  .caption {
    font-size: 13px;
  }
  .big {
    font-weight: 600;
  }
  .grow {
    flex: 1;
    width: 100%;
    min-height: 0;
  }
  .bar {
    position: relative;
    width: 100%;
    height: 100%;
  }
  .track {
    width: 100%;
    height: 100%;
    border-radius: 6px;
    overflow: hidden;
    display: flex;
  }
  .vertical .track {
    align-items: flex-end;
  }
  .fillbar {
    border-radius: 6px;
  }
  .bar-title {
    position: absolute;
    left: 8px;
    top: 50%;
    transform: translateY(-50%);
    font-size: 13px;
    white-space: nowrap;
  }
  .icon,
  .placeholder {
    border: 1px dashed;
    border-radius: 8px;
    font-size: 11px;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
  }
  .icon {
    width: 48px;
    height: 48px;
  }
</style>
