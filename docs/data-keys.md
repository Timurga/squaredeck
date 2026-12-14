# Data keys

A widget shows live data through its `bind` field, for example
`"bind": "cpu.temp"`. The app on the PC collects values from its providers and
sends the ones the current layout uses to the device once a second.

Keys are lowercase words joined by dots: `^[a-z0-9_]+(\.[a-z0-9_]+)*$`, up to 64 characters.

## Built-in keys

These come with the app. A key the PC cannot read (no such sensor, device
asleep) is simply not sent, and the widget shows a dash.

| Key | Unit | Source |
| --- | --- | --- |
| `cpu.temp` | °C | hardware sensors (LibreHardwareMonitor) |
| `cpu.load` | % | hardware sensors |
| `cpu.clock` | MHz | hardware sensors, fastest core |
| `gpu.temp` | °C | hardware sensors |
| `gpu.load` | % | hardware sensors |
| `gpu.clock` | MHz | hardware sensors, core clock |
| `gpu.mem_used` | MB | hardware sensors |
| `ram.load` | % | hardware sensors |
| `fan.cpu.rpm` | RPM | hardware sensors, the fan on the CPU header |
| `fan.gpu.rpm` | RPM | hardware sensors |
| `fan.<name>.rpm` | RPM | hardware sensors, other fans by the name the app shows |
| `battery.mouse` | % | mouse battery over HID (supported models listed in the app) |
| `battery.headset` | % | headset battery over HID |
| `battery.headset.charging` | 0 / 1 | headset battery over HID |

Motherboards name their sensors differently, so the app will let you pick the
exact sensor behind each key.

## Your own keys

A plugin can publish any key that does not start with one of the built-in
prefixes above, e.g. `weather.temp` or `ping.google`. A plugin is any program
that prints one JSON object per line, such as `{"weather.temp": -3}`; the full
plugin guide comes with stage 5 of the [roadmap](../README.md#roadmap).
