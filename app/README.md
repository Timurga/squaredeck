# App

The PC side of squaredeck, in Go with a [Wails](https://wails.io) window. Today
it is the visual editor; the agent (live data, button actions, tray icon) comes
in stage 3.

## The editor

- A 480 × 480 preview of the screen, drawn with sample data the way the firmware will draw it.
- Add widgets from the palette (click, or drag onto the screen); move them, resize them with the handles.
- Edit everything in the properties panel: data key, range, colours by value, tap action, style.
- Pages: add, reorder, rename (buttons that open a renamed page follow it), delete.
- Undo and redo for every change; a whole drag or one field's typing is one step.
- Every change is checked by the same Go code the app uses to load layouts; problems are listed under the screen, click one to jump to the widget.
- Open and save `layout.json`; send it to the screen over USB.

| Keys | Action |
| --- | --- |
| Ctrl+Z, Ctrl+Shift+Z or Ctrl+Y | Undo, redo |
| Delete | Delete the selected widget |
| Ctrl+D | Duplicate it |
| Arrows, Shift+arrows | Move it by 1 px, 16 px |
| Alt while dragging | Move in 1 px steps instead of the 4 px grid |
| Ctrl+N, Ctrl+O, Ctrl+S, Ctrl+Shift+S | New, open, save, save as |
| Esc | Clear the selection |

## Layout of this folder

| Path | What |
| --- | --- |
| [`main.go`](main.go), [`app.go`](app.go) | The Wails window and the methods the editor calls: file dialogs and little else |
| [`internal/layout`](internal/layout) | Go types for [`layout.json`](../docs/layout.md), strict parsing and every validation rule. Its tests check that the Go rules and [`schema/layout.schema.json`](../schema/layout.schema.json) agree |
| [`internal/editor`](internal/editor) | Checking, reading, writing and sending layouts |
| [`internal/device`](internal/device) | The [USB protocol](../docs/protocol.md): serial ports, hello, layout upload with ack and timeout |
| [`frontend`](frontend) | The editor UI: Svelte 5, TypeScript, Vite |
| [`build`](build) | App icon and Windows manifest used by `wails build` |

## Build and run

You need Go (the version in [`go.mod`](go.mod)), Node.js 22 or newer and the
Wails CLI at the same version as in `go.mod`:

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.2
```

Windows 10 and 11 already have the WebView2 runtime the window uses.

```sh
cd app
wails dev      # the app with live reload
wails build    # build/bin/squaredeck.exe
```

Windows builds can be made on Linux or macOS too:
`wails build -platform windows/amd64`. Building or running the Linux version
needs the GTK and WebKit development packages; see the
[Wails installation guide](https://wails.io/docs/gettingstarted/installation).

The UI alone also runs in a browser, without checks and USB:

```sh
cd app/frontend && npm install && npm run dev
```

## Tests

```sh
cd app && go test ./internal/...
cd app/frontend && npm run check && npm test
```

The Go tests run the protocol against a fake screen, so they need no hardware.
The front-end tests check every widget the editor can make against the JSON
Schema.
