// TypeScript view of layout.json. The source of truth is
// schema/layout.schema.json and app/internal/layout (Go), which also validates.

export type WidgetType = 'label' | 'value' | 'arc' | 'bar' | 'chart' | 'button' | 'image' | 'clock';
export type ActionType = 'run' | 'hotkey' | 'media' | 'page' | 'event';
export type MediaKey = 'play_pause' | 'next' | 'previous' | 'volume_up' | 'volume_down' | 'mute';
export type Align = 'left' | 'center' | 'right';

export const FONT_SIZES = [14, 18, 24, 32, 48] as const;
export const MEDIA_KEYS: MediaKey[] = ['play_pause', 'next', 'previous', 'volume_up', 'volume_down', 'mute'];

export interface Action {
  type: ActionType;
  target?: string;
  args?: string;
  keys?: string;
  key?: MediaKey;
  page?: string;
  name?: string;
}

export interface Style {
  color?: string;
  background?: string;
  border?: string;
  radius?: number;
  fontSize?: number;
  align?: Align;
}

export interface Threshold {
  at: number;
  color: string;
}

export interface Widget {
  id: string;
  type: WidgetType;
  x: number;
  y: number;
  w: number;
  h: number;
  style?: Style;
  text?: string;
  bind?: string;
  title?: string;
  unit?: string;
  decimals?: number;
  min?: number;
  max?: number;
  thresholds?: Threshold[];
  vertical?: boolean;
  points?: number;
  icon?: string;
  action?: Action;
  src?: string;
  seconds?: boolean;
  date?: boolean;
}

export interface Page {
  id: string;
  title?: string;
  background?: string;
  widgets: Widget[];
}

export interface Theme {
  background?: string;
  foreground?: string;
  accent?: string;
  muted?: string;
}

export interface Layout {
  $schema?: string;
  version: 1;
  screen?: { width: number; height: number };
  theme?: Theme;
  pages: Page[];
}

/** One problem reported by the Go validator. */
export interface Problem {
  path: string;
  message: string;
}

export const DEFAULT_THEME: Required<Theme> = {
  background: '#0B0F14',
  foreground: '#E6EDF3',
  accent: '#4CC2FF',
  muted: '#7D8590',
};

export function screenSize(layout: Layout): { width: number; height: number } {
  return layout.screen ?? { width: 480, height: 480 };
}

export function themeOf(layout: Layout): Required<Theme> {
  return { ...DEFAULT_THEME, ...layout.theme };
}
