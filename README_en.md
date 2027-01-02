# Connector for Bose

[![android](https://github.com/EvilIrving/bose-control/actions/workflows/android.yml/badge.svg)](https://github.com/EvilIrving/bose-control/actions/workflows/android.yml) [![apple](https://github.com/EvilIrving/bose-control/actions/workflows/apple.yml/badge.svg)](https://github.com/EvilIrving/bose-control/actions/workflows/apple.yml) [![pages](https://img.shields.io/badge/website-GitHub%20Pages-blue)](https://evilirving.github.io/bose-control/en.html)

[Website](https://evilirving.github.io/bose-control/en.html) · [English](README_en.md) · [简体中文](README.md) · [Privacy Policy](docs/privacy.md)

Control Bose headphones and earbuds over Bluetooth on iOS, macOS, and Android. No account login, no cloud traffic, and no background firmware updates.

## Features

- Everyday controls stay on the first screen: listening modes and custom scenes, 0-to-10 noise cancellation with Wind Block, Immersive Audio (`Off | Still | Motion`), multipoint device switching, expandable 3-band or 5-band equalizer faders, and volume.
- Adapts to what your connected headphones actually support: independent `L / R / Case` battery indicators and single-bud auto transparency on earbuds, 4-step ANR on QC35, and automatic hiding of noise control on open-ear `Ultra Open`.
- Flat settings screen with zero submenus: earcup shortcut, touch control, mode memory, multipoint toggle, auto play/pause, auto answer, speech transparency, self voice, voice prompt language, auto-off timer, safety-gated Find Headphones locator sound, headphone rename, and diagnostic log export.
- Native integration on all three platforms:
  - iOS: CoreBluetooth FEBE GATT, interactive Home Screen mode widgets, and app icon quick actions.
  - macOS: Classic Bluetooth RFCOMM SPP with BLE fallback, resident menu bar popover (`⌥B`), and dual-column main window.
  - Android: Paired Classic Bluetooth SPP and BLE GATT (`requestMtu(517)` + explicit CCCD `0x2902` subscription) with native edge swipe-back navigation.

## Compatible models and capabilities

On connect, the app reads `BMAP [0.3]` Product ID against the 108-model catalog and renders only the controls confirmed by headphone responses:

| Series | Example IDs | Noise control | Mode slots | Model-specific behavior |
| --- | --- | --- | --- | --- |
| QC Ultra 2 / QC Ultra Headphones | `4082` `4066` | `[31.10]` 0–10 + Wind Block | 48B read / 40B write | Immersive Audio, multipoint sources, remaining battery hours |
| QC Ultra Earbuds (Gen 1/2) / QC Earbuds II | `4062` `4072` `4064` | `[31.10]` 0–10 + Wind Block | 48B read / 40B write | `L / R / Case` battery pills, single-bud auto transparency |
| QuietComfort Headphones / QC45 / NC700 | `4075` `4039` `4024` | `[1.5]` 0–10 continuous CNC | 47B read / 39B write | 3-band EQ, multipoint sources, self voice |
| QC Earbuds (1st Gen) | `402f` | `[1.5]` 0–10 continuous CNC | 44B read-only | `L / R / Case` battery pills, preset mode switching |
| QC35 / QC35 II | `400c` `4020` | `[1.6]` 4-step ANR (Off/Low/Wind/High) | None | Skips unsupported mode table and EQ queries |
| Ultra Open Earbuds | `4068` | Hidden automatically | 48B read / 40B write | Immersive Audio, 3-band EQ, multipoint sources |

## Build and test

Requires Go `1.27+` (the `nsgo` toolchain is managed via `go.mod`).

```bash
# Run race-enabled BMAP protocol tests and multi-platform UI tests
go test -v -race ./internal/bmap
go tool nsgo test -v . ./internal/bmap

# Check macOS, iOS, and Android compilation targets & i18n catalogs
go tool nsgo check -target macos_arm64,macos_x64,ios,android_arm64

# Build macOS native app bundle and Android arm64 APK
go tool nsgo build -target macos_arm64,android_arm64 -installers=false
```

Built packages are written to `dist/Connector-1.0.0-macos_arm64/Connector.app` and `dist/releases/connector-1.0.0-android-arm64.apk`.

For the custom hand-drawn font and SVG asset pipeline, see [tools/handcraft/README.md](tools/handcraft/README.md).

## Disclaimer

Bose and QuietComfort are trademarks of Bose Corporation, referenced solely to identify compatible headphone models. Connector for Bose is an independent third-party tool and is not affiliated with or endorsed by Bose Corporation.
