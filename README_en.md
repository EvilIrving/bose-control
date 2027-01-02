# Bose Connector 1.0

[![android](https://github.com/EvilIrving/bose-control/actions/workflows/android.yml/badge.svg)](https://github.com/EvilIrving/bose-control/actions/workflows/android.yml) [![apple](https://github.com/EvilIrving/bose-control/actions/workflows/apple.yml/badge.svg)](https://github.com/EvilIrving/bose-control/actions/workflows/apple.yml) [![pages](https://img.shields.io/badge/website-GitHub%20Pages-blue)](https://evilirving.github.io/bose-control/en.html)

[Website](https://evilirving.github.io/bose-control/en.html) · [English](README_en.md) · [简体中文](README.md) · [Privacy Policy](docs/privacy.md)

Direct local Bluetooth control for Bose headphones and earbuds on iOS, macOS, and Android. Zero accounts, zero cloud telemetry, and zero forced firmware updates.

Version 1.0 is a pure-Go native multi-platform application built on `NSGo` with a custom black-and-white hand-drawn visual system (single-family `Quiet Sketch` Regular 400 and Bold 700 fonts with 8,935 glyphs, 8 headphone silhouettes, 101 hand-drawn icons, stationery illustrations, and 10-language ink seals).

## Core experience in 1.0

- First-launch monochrome stationery explains three things: pair once in system Bluetooth, adjust daily controls right on the first screen, and keep your current headphone firmware untouched offline. Every control is unlocked for free.
- Top-bar paired headphone pills switch across multiple headsets in one tap and hold a 2.5-second reconnect grace window so sliders do not flicker or reset during transient Bluetooth handoffs.
- Cardless first-screen direct controls eliminate sub-menu launcher tiles:
  - One-tap listening modes (`Quiet`, `Aware`, `Immersion`, and custom scenes) with offline scene creation synced to the earcup button cycle.
  - 0-to-10 noise cancellation ruler and Wind Block pill on the same row, adapting to 4-step ANR on QC35 and hiding on open-ear `Ultra Open`.
  - Inline Immersive Audio (`Off | Still | Motion`), plus independent `L / R / Case` battery pills and single-bud auto transparency on earbuds.
  - Direct multipoint audio source connect, disconnect, and new pairing right on the home screen.
  - Equalizer presets with inline expandable 3-band or 5-band faders (`0 dB` center notch and reset) while keeping Volume and Mute visible below.
- Secondary hardware preferences fit on one flat page with zero third-level submenus: earcup hold shortcut, touch surface toggle, boot mode persistence, multipoint master switch, wear detection, conversation transparency, self voice, voice prompt language, auto-off timer, safety-gated Find Headphones chirp, inline rename, and hex capability probe diagnostics export.
- Native system integration across all three platforms:
  - iOS uses CoreBluetooth FEBE GATT, interactive Home Screen mode widgets (WidgetKit), app icon quick actions, and Universal Purchase.
  - macOS combines `IOBluetooth` Classic RFCOMM SPP with CoreBluetooth BLE fallback, a resident menu bar popover (`394×548`, `⌥B`), and an `840×624` dual-column desktop workbench.
  - Android supports paired Classic Bluetooth SPP and BLE GATT (`requestMtu(517)` with explicit CCCD `0x2902` subscription) with `48dp` touch targets.

## Compatible models and adaptive capabilities

On connect, the session reads `BMAP [0.3]` Product ID against the 108-model catalog and renders only the controls confirmed by firmware responses:

| Series | Example IDs | Noise control | Mode slots | Model-specific behavior |
| --- | --- | --- | --- | --- |
| QC Ultra 2 / QC Ultra Headphones | `4082` `4066` | `[31.10]` 0–10 + Wind Block | 48B read / 40B write | Immersive Audio, multipoint sources, remaining battery hours |
| QC Ultra Earbuds (Gen 1/2) / QC Earbuds II | `4062` `4072` `4064` | `[31.10]` 0–10 + Wind Block | 48B read / 40B write | `L / R / Case` battery pills, single-bud auto transparency |
| QuietComfort Headphones / QC45 / NC700 | `4075` `4039` `4024` | `[1.5]` 0–10 continuous CNC | 47B read / 39B write | 3-band EQ, multipoint sources, self voice |
| QC Earbuds (1st Gen) | `402f` | `[1.5]` 0–10 continuous CNC | 44B read-only | `L / R / Case` battery pills, preset mode switching |
| QC35 / QC35 II | `400c` `4020` | `[1.6]` 4-step ANR (Off/Low/Wind/High) | None | Skips unsupported mode table and EQ queries |
| Ultra Open Earbuds | `4068` | Hidden automatically | 48B read / 40B write | Immersive Audio, 3-band EQ, multipoint sources |

## Build and test

Requires Go `1.27+` (the `nsgo` toolchain is pinned in `go.mod`).

```bash
# Run race-enabled BMAP protocol tests and multi-platform UI tests
go test -v -race ./internal/bmap
go tool nsgo test -v . ./internal/bmap

# Check macOS, iOS, and Android compilation targets & i18n catalogs
go tool nsgo check -target macos_arm64,macos_x64,ios,android_arm64

# Build macOS native app bundle and Android arm64 APK
go tool nsgo build -target macos_arm64,android_arm64 -installers=false
```

Built packages are written to `dist/Bose Connector-1.0.0-macos_arm64/Bose Connector.app` and `dist/releases/bose-connector-1.0.0-android-arm64.apk`.

For the custom hand-drawn font and SVG asset generator pipeline, see [tools/handcraft/README.md](tools/handcraft/README.md).

## Disclaimer

Bose and QuietComfort are trademarks of Bose Corporation, referenced solely to identify compatible headphone models. Bose Connector is an independent local utility and is not affiliated with or endorsed by Bose Corporation.
