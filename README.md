# Howie Studio

Zero-dependency pure-Go Digital Audio Workstation (Linux, Windows, macOS Intel & Apple Silicon), featuring the **Widemouth Howie** mascot and a refreshed dark-obsidian & headphone-gold theme system.

## Included in This Repository

- **Complete Go module layout** (`module howiestudio`, `190+` source files across `package main` and `package vst`) with exact cross-platform `//go:build` tags.
- **All 471 verified Go structs, interfaces, and types**, with automated byte-exact layout tests (`layout_*_test.go`).
- **Fresh Howie Studio branding & Widemouth Howie artwork**:
  - `assets/howie.png` & `assets/howie_head.png` (transparent hand-drawn mascot sprites)
  - `packaging/linux/icon-{192,512}.png`, `packaging/windows/howiestudio.ico`, `packaging/macos/AppIcon.icns`
  - Clean `howiestudio.desktop`, `howiestudio.xml`, `Info.plist`, and platform READMEs
- **Embedded audio & font assets** (`//go:embed assets`): Fira Sans fonts (`Regular`, `Medium`, `Bold`) and the `setsunai` drum kit (`.ogg` + `.wv`).
- **Lifted & unit-tested core modules**:
  - `brand.go` — centralized Howie Studio app metadata
  - `theme.go` & `gfx.go` (`rgb`, `alpha`, `mixc`) — complete HSL/WCAG contrast theme engine with 8 refreshed Howie Studio themes (`Howie`, `Chomp`, `Reef`, `Midnight`, `Ember`, `Moss`, `Daylight`, `Mint`)
  - `mascot.go` — Widemouth Howie sprite loader
  - `fast_amd64.s`, `fast_amd64.go`, `fast_plain.go`, `fast.go` — SSE2 pixel fill/blend, AVX2+FMA complex MAC & dot product, MXCSR FTZ/DAZ, fast `db2`/`todb`
  - `hall.go` — 8-channel Householder FDN reverb with 4-stage prime allpass diffuser
  - `aiff.go` — AIFF/AIFC audio decoder (`NONE`, `twos`, `sowt`, `fl32`, `fl64`)
  - `util.go` — `itoa`, `atof`
  - `static_data_recovered.go` — DSP curves, scale/arpeggiator/EQ tables, and importer lookup tables
- **Reconstruction reference**: `recovery/CALLGRAPH.md` and `recovery/GLOBALS.md` (disassembly archive uploaded separately to Drive).

## Build & Test

```bash
go test -race -v ./...
go vet ./...
go run .
GOOS=windows GOARCH=amd64 go build ./...
GOOS=darwin  GOARCH=amd64 go build ./...
GOOS=darwin  GOARCH=arm64 go build ./...
```
