# Firmware

Coming in stage 2 of the [roadmap](../README.md#roadmap).

The firmware will be a C++ PlatformIO project for the Guition ESP32-S3-4848S040
using LVGL 9. It reads [`layout.json`](../docs/layout.md) from flash, draws the
pages with the built-in widgets, shows the values the PC sends and reports taps,
all over USB as described in [protocol.md](../docs/protocol.md).
