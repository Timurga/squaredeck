# layout.json

`layout.json` describes everything the device draws. The editor writes it, the
app sends it to the device over USB, and the firmware keeps it in flash and
redraws the screen from it. Changing the screen never needs a firmware build.

- Machine-readable definition: [`schema/layout.schema.json`](../schema/layout.schema.json) (JSON Schema 2020-12).
- Full example: [`schema/examples/default.json`](../schema/examples/default.json) — a stats page and a 3 × 3 launcher.
- Go types and checks: [`app/internal/layout`](../app/internal/layout).

Editors such as VS Code pick up the schema from the `$schema` line and offer
completion and error highlighting while you edit the file by hand.

## Document

```json
{
  "version": 1,
  "screen": { "width": 480, "height": 480 },
  "theme": { "background": "#0B0F14", "foreground": "#E6EDF3", "accent": "#4CC2FF", "muted": "#7D8590" },
  "pages": [ { "id": "stats", "title": "Stats", "widgets": [ ... ] } ]
}
```

| Field | Required | Meaning |
| --- | --- | --- |
| `version` | yes | Format version. Always `1` for now. |
| `screen` | no | Screen size in pixels. Defaults to 480 × 480 (Guition ESP32-S3-4848S040). |
| `theme` | no | Default colours, `#RRGGBB`. Widgets override them with `style`. |
| `pages` | yes | 1–16 pages. The user swipes between them in this order. |

A page has an `id`, an optional `title` and `background`, and up to 64 `widgets`.

## Widgets

Every widget has `id`, `type`, and a box: `x`, `y`, `w`, `h` in pixels from the
top-left corner. `style` is optional on every widget.

| Type | Shows | Fields |
| --- | --- | --- |
| `label` | Fixed text | `text` (required) |
| `value` | A number with a caption | `bind` (required), `title`, `unit`, `decimals`, `thresholds` |
| `arc` | A round gauge | `bind`, `min`, `max` (required), `title`, `unit`, `decimals`, `thresholds` |
| `bar` | A progress bar | `bind`, `min`, `max` (required), `title`, `vertical`, `thresholds` |
| `chart` | A line of recent values | `bind`, `min`, `max` (required), `title`, `points` (10–240, one per second) |
| `button` | A tappable tile | `action` (required), `text` and/or `icon` |
| `image` | A picture | `src` (required) |
| `clock` | Time from the PC | `seconds`, `date` |

A field that does not belong to the widget's type is an error, so typos are caught early.

- `bind` is a data key such as `cpu.temp`; see [data-keys.md](data-keys.md).
- `thresholds` (up to 4, in rising order) recolour the widget from a value upwards:
  `[{ "at": 75, "color": "#FFB020" }, { "at": 90, "color": "#FF4D4F" }]`.
- `icon` and `src` are image files (`.png`, `.jpg`) in the `assets/` folder next to
  `layout.json`. The app converts and uploads them with the layout.

### style

| Field | Values |
| --- | --- |
| `color`, `background`, `border` | `#RRGGBB` |
| `radius` | 0–512 px |
| `fontSize` | 14, 18, 24, 32 or 48 — the sizes built into the firmware |
| `align` | `left`, `center`, `right` |

## Button actions

| `type` | Fields | Done by |
| --- | --- | --- |
| `run` | `target` (program, file or URL), `args` | app on the PC |
| `hotkey` | `keys`, e.g. `ctrl+shift+m` | app on the PC |
| `media` | `key`: `play_pause`, `next`, `previous`, `volume_up`, `volume_down`, `mute` | app on the PC |
| `page` | `page`: id of a page | the device itself |
| `event` | `name`, e.g. `obs.record`; passed to plugins | app on the PC |

```json
{ "id": "cs2", "type": "button", "x": 12, "y": 12, "w": 144, "h": 144,
  "text": "CS2", "action": { "type": "run", "target": "steam://rungameid/730" } }
```

## Rules outside the schema

JSON Schema checks the shape of each object. The app also checks rules that
look across the whole document, and refuses to send a layout that breaks them:

- page ids are unique, and widget ids are unique across **all** pages (the device reports taps by widget id);
- every widget fits on the screen;
- `min` is less than `max`;
- thresholds go up;
- a `page` action points to a page that exists.

## Limits

16 pages, 64 widgets per page, 4 thresholds per widget, ids up to 32 characters
(a letter, then letters, digits, `_` or `-`).
