# App

The PC side of squaredeck, in Go. It will hold the agent (USB link, data
providers, button actions, tray icon) and the visual editor (a Wails window).

Today it contains the shared layout model:

- [`internal/layout`](internal/layout) — Go types for [`layout.json`](../docs/layout.md),
  strict parsing and every validation rule. Its tests check that the Go rules
  and [`schema/layout.schema.json`](../schema/layout.schema.json) agree.

```sh
go test ./...
```
