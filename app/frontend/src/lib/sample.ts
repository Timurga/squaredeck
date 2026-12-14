// Values the editor shows in the preview until a real PC agent feeds data.

const SAMPLE: Record<string, number> = {
  'cpu.temp': 61,
  'cpu.load': 23,
  'cpu.clock': 4650,
  'gpu.temp': 54,
  'gpu.load': 87,
  'gpu.clock': 2310,
  'gpu.mem_used': 6144,
  'ram.load': 48,
  'fan.cpu.rpm': 1120,
  'fan.gpu.rpm': 1650,
  'battery.mouse': 78,
  'battery.headset': 42,
  'battery.headset.charging': 0,
};

/** Keys the editor suggests in the data field. */
export const KNOWN_KEYS = Object.keys(SAMPLE);

/** A believable value for any key, so every widget shows something in the preview. */
export function sampleValue(key: string | undefined, min = 0, max = 100): number {
  if (key && key in SAMPLE) return SAMPLE[key];
  return Math.round(min + (max - min) * 0.6);
}

/** A gentle wave of recent values for chart previews. */
export function sampleSeries(key: string | undefined, points: number, min = 0, max = 100): number[] {
  const base = sampleValue(key, min, max);
  const span = (max - min) * 0.15;
  return Array.from({ length: points }, (_, i) =>
    Math.max(min, Math.min(max, base + span * Math.sin(i / 4) + span * 0.4 * Math.sin(i / 1.7))),
  );
}

/** Formats a value the way the firmware will: fixed decimals, then the unit. */
export function formatValue(v: number, decimals = 0, unit = ''): string {
  return `${v.toFixed(decimals)}${unit ? ` ${unit}` : ''}`;
}

/** Colour for a value given thresholds in rising order; fallback below the first one. */
export function thresholdColor(
  v: number,
  thresholds: { at: number; color: string }[] | undefined,
  fallback: string,
): string {
  let color = fallback;
  for (const t of thresholds ?? []) if (v >= t.at) color = t.color;
  return color;
}
