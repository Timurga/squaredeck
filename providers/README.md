# Data providers

Programs that feed live values to the app. Coming in stages 3 and 5 of the
[roadmap](../README.md#roadmap).

- `hwsensors/` — a small .NET helper around LibreHardwareMonitor for CPU, GPU and
  fan sensors. LibreHardwareMonitor is a .NET library, so this part is not in Go.
- `examples/` — sample plugins. A plugin is any program that prints one JSON
  object per line, such as `{"weather.temp": -3}`; see [data-keys.md](../docs/data-keys.md).
