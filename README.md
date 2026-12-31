# Howie Studio 2.1

<p align="center">
  <img src="packaging/linux/icon-512.png" alt="Howie Studio — Widemouth Howie Logo" width="160"/>
</p>

Zero-dependency pure-Go Digital Audio Workstation (**Widemouth Howie Edition**), built for **4 separate native ports** (no universal macOS binaries):

- **macOS Apple Silicon (`arm64`)** — standalone `Howie Studio.app`
- **macOS Intel (`amd64`)** — standalone `Howie Studio.app`
- **Linux (`amd64`)** — portable `.tar.gz` + installable `.deb`
- **Windows (`amd64`)** — portable `.zip`

---

## System Requirements

| | Minimum | Recommended |
| :--- | :--- | :--- |
| **CPU** | 64-bit dual-core (`x86_64` with SSE2, or Apple Silicon M1) | 64-bit quad-core+ (`x86_64` with AVX2 + FMA for SIMD DSP, or Apple Silicon M1/M2/M3+) |
| **RAM** | 4 GB | 8 GB+ (16 GB for large multi-track, SoundFont, or VST3 sessions) |
| **Storage** | 50 MB free (app only) | 1 GB+ SSD free (for projects, recordings, SoundFonts, and plugins) |
| **Display** | 1280 × 720 | 1920 × 1080+ (HiDPI / Retina supported) |
| **Audio** | Built-in system audio | Low-latency audio interface (CoreAudio, PipeWire, or ASIO) |

### Supported Operating Systems
- **macOS:** macOS 13.0 (Ventura) or later — use the **Apple Silicon (`arm64`)** port on M-series Macs or the **Intel (`amd64`)** port on Intel Macs.
- **Windows:** Windows 10 or Windows 11 (64-bit `x86_64`). Supports WASAPI and ASIO audio.
- **Linux:** Any 64-bit (`x86_64`) desktop distro (`.deb` for Ubuntu, Debian, Mint, Pop!_OS; portable `.tar.gz` for all others) with PipeWire, PulseAudio, or ALSA, plus `zenity` or `kdialog` for file pickers.

---

## Current Status (`v2.1.0-alpha` Foundation)

This repository contains the complete, cleanly rebranded Go architecture, all **471 byte-verified structs & interfaces**, embedded assets, refreshed theme engine, Widemouth Howie artwork, and the first lifted & race-tested core modules:

- **Branding & Artwork**
  - `brand.go` — centralized Howie Studio v2.1 metadata
  - `assets/howie.png` & `assets/howie_head.png` — transparent hand-drawn Widemouth Howie mascot sprites
  - `packaging/linux/icon-{192,512}.png`, `packaging/windows/howiestudio.ico`, `packaging/macos/AppIcon.icns`
  - Clean Linux `.desktop`/MIME, macOS `Info.plist`, and platform READMEs
- **Refreshed Color System (`theme.go`, `gfx.go`)**
  - Complete lifted HSL + WCAG contrast palette engine (`>= 4.5:1` verified text contrast)
  - 8 fresh themes: **Howie** (default matte charcoal-obsidian + headphone gold `#f5c542`), **Chomp**, **Reef**, **Midnight**, **Ember**, **Moss**, **Daylight**, and **Mint**
- **Lifted Core DSP, SIMD & Codecs**
  - `fast_amd64.s`, `fast_amd64.go`, `fast_plain.go`, `fast.go` — SSE2 pixel fill/blend, AVX2+FMA complex MAC & dot product, MXCSR FTZ/DAZ, fast `db2`/`todb`
  - `hall.go` — 8-channel Householder FDN reverb with 4-stage prime allpass diffuser
  - `aiff.go` — AIFF/AIFC audio decoder (`NONE`, `twos`, `sowt`, `fl32`, `fl64`)
  - `mascot.go`, `util.go`, `static_data_recovered.go`
- **Embedded Assets (`assets_embed.go`)** — Fira Sans fonts (`Regular`, `Medium`, `Bold`), Widemouth Howie sprites, and the `setsunai` drum kit (`.ogg` + `.wv`).
- **Remaining DAW Modules (~180 files)** — Struct definitions, build tags, and exact function/line blueprints are in place across all files (with call graph in `recovery/CALLGRAPH.md` and global catalog in `recovery/GLOBALS.md`), ready to be lifted wave-by-wave into the full interactive GUI & audio engine.

---

## Build, Test & Package All 4 Ports Locally

```bash
# Run static checks & race-tested unit suite (including byte-exact struct layouts)
go vet ./...
go test -race -v ./...

# Build & package all 4 separate OS/arch ports into dist/
./scripts/package.sh 2.1.0
```

Pushing any `v*` tag triggers [`.github/workflows/build-ports.yml`](.github/workflows/build-ports.yml) to automatically test, build, checksum, and attach all 4 separate port packages to a GitHub Release.
