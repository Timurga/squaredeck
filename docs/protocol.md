# PC ↔ device protocol (v1, draft)

The app and the device talk over the board's USB-C port, which shows up on the
PC as a serial port (USB CDC; no driver needed on Windows 10/11). Every message
is one JSON object on one line, ended by `\n`, UTF-8. Lines longer than 128 KB
are dropped.

Boards whose USB port goes through a USB-to-UART chip (such as the CH340) run
the link at 921 600 baud; with the ESP32-S3's own USB the rate is ignored. The
app keeps RTS low when it opens the port, because on ESP32 boards RTS drives
the reset line and would restart the screen.

The device never runs programs or knows about Windows: it draws the layout,
reports taps, and switches pages. Everything else happens on the PC, so the
same device works with any OS the app runs on.

## Messages from the PC

| `t` | Fields | Answer | When |
| --- | --- | --- | --- |
| `hello` | `proto` | `hello` | on connect |
| `layout` | `seq`, `layout` (the whole layout.json object) | `ack` / `err` | the user presses "Send to screen" |
| `asset_begin` | `seq`, `name`, `size`, `crc32` | `ack` / `err` | before each new or changed image |
| `asset_chunk` | `seq`, `name`, `off`, `data` (base64, up to 4 KB raw) | `ack` / `err` | until the image is sent |
| `asset_end` | `seq`, `name` | `ack` / `err` (CRC checked) | after the last chunk |
| `data` | `v`: `{ "cpu.temp": 61.5, ... }` | none | once a second, changed keys only |
| `time` | `unix`, `tz` (offset in seconds) | none | on connect, then hourly |
| `page` | `id` | none | the app wants to show a page |
| `brightness` | `v` (0–100) | none | from the app's settings |

`seq` is a number the PC picks; the device repeats it in `ack` or `err`. The PC
sends the next message that expects an answer only after the previous one is
answered or 2 seconds pass.

Images are converted by the app to the LVGL binary format before upload, so the
firmware needs no PNG decoder. The device keeps the layout and images in flash
and shows them again after a restart, even before the PC connects.

## Messages from the device

| `t` | Fields | When |
| --- | --- | --- |
| `hello` | `proto`, `fw` (firmware version), `screen` `[w, h]`, `free` (flash bytes) | answer to `hello`, and once after boot |
| `ack` | `seq` | a command succeeded |
| `err` | `seq`, `msg` | a command failed, e.g. layout too big |
| `event` | `id` (widget id), `ev`: `click` or `long_press` | the user taps a widget |
| `page` | `id` | the user swiped to another page |
| `log` | `msg` | debug output |

## Example session

```
PC  → {"t":"hello","proto":1}
DEV → {"t":"hello","proto":1,"fw":"0.1.0","screen":[480,480],"free":3145728}
PC  → {"t":"time","unix":1765690000,"tz":32400}
PC  → {"t":"layout","seq":1,"layout":{"version":1,"pages":[...]}}
DEV → {"t":"ack","seq":1}
PC  → {"t":"data","v":{"cpu.temp":61,"gpu.load":87}}
DEV → {"t":"event","id":"cs2","ev":"click"}
```

On the `event` above the app looks up widget `cs2` in its copy of the layout,
finds `{"type":"run","target":"steam://rungameid/730"}` and starts the game.

## Versioning

`proto` goes up when a change would break an older app or firmware. Each side
says its version in `hello`; the app tells the user to update the firmware
when they differ, and the docs site can flash it from the browser.
