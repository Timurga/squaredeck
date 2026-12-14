# squaredeck

**A 4" touchscreen desk widget for your PC, with a visual editor.**
PC stats, game launcher, media keys and your own widgets on a square ESP32-S3
screen. Change the screen in a drag-and-drop editor and send it over USB —
no firmware rebuild.

[Русская версия](README.ru.md)

> **Status: early work in progress.** The layout format and the PC ↔ device
> protocol are drafted; firmware and app are next. See the [roadmap](#roadmap).

## What it does

- **Stats page:** CPU and GPU temperature, clocks and load, fan speeds, mouse and headset battery.
- **Launcher page:** tiles that start games and apps, press hotkeys or control media.
- **Visual editor:** pages, built-in widgets (text, numbers, gauges, bars, charts, buttons, images, clock), colours and data bindings.
- **Extensible:** add data sources in any language; build your own widgets from parts or in C++.

## Hardware

No soldering. One board, one cable, one printed stand.

| Part | Notes |
| --- | --- |
| [Guition ESP32-S3-4848S040](https://www.atomic14.com/esp32/boards/guition-4848s040/) | ESP32-S3, 8 MB PSRAM, 4" 480 × 480 IPS, capacitive touch. Buy the plain USB-C board, **not** the 86-box wall version with relays and mains power. Also sold as Sunton ESP32-4848S040. |
| USB-C cable with data | Power and data in one cable. |
| Frame and stand | [Guition 4 inch screen frame and stand](https://www.printables.com/model/1881011-guition-4-inch-screen-frame-and-stand-esp32-s3-484) on Printables, by its author. |

## How it works

```mermaid
flowchart TB
  subgraph PC["PC: squaredeck app (Go + Wails)"]
    providers["Data providers<br/>sensors, batteries, your plugins"] --> agent["Agent in the tray"]
    editor["Visual editor"]
  end
  subgraph Device["Guition ESP32-S3-4848S040"]
    fw["Firmware (LVGL)<br/>draws layout.json"]
  end
  editor -- "layout.json + images" --> fw
  agent -- "data, once a second" --> fw
  fw -- "taps" --> agent
```

The firmware is a player: it draws whatever [`layout.json`](docs/layout.md)
describes and reports taps. The app on the PC owns everything else — reading
sensors, starting programs, pressing hotkeys — so new widgets and data sources
rarely need a firmware change.

## Repository

```
schema/      layout.json format (JSON Schema) and an example layout
app/         PC app: agent + visual editor (Go, Wails)
firmware/    device firmware (C++, PlatformIO, LVGL 9)
providers/   data providers: hardware sensors helper, plugin examples
docs/        format, protocol, build guide
```

## Docs

- [layout.json format](docs/layout.md)
- [PC ↔ device protocol](docs/protocol.md)
- [Data keys](docs/data-keys.md)
- Build guide with photos — coming in stage 6

## Roadmap

- [x] **1. Foundation:** layout format and schema, protocol, repository layout
- [ ] **2. Firmware:** draw pages from `layout.json`, built-in widgets, data in, taps out
- [ ] **3. Agent:** USB link, hardware sensors, batteries, launching apps, tray icon
- [ ] **4. Editor:** 480 × 480 canvas, drag and drop, properties, pages, data bindings, "Send to device"
- [ ] **5. Extensibility:** data plugins, widget templates, custom C++ widget example
- [ ] **6. Release:** build guide with photos, flash from the browser, automatic releases

## Development

```sh
cd app && go test ./...
```

## License

[MIT](LICENSE). The printed frame is a separate model by its own author; see
its Printables page for its licence.
