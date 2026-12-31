# Howie Studio 2.1

<p align="center">
  <img src="packaging/linux/icon-512.png" alt="Howie Studio — Widemouth Howie Logo" width="160"/>
</p>

Pure-Go cross-platform Digital Audio Workstation (**Widemouth Howie Edition**), built and packaged into **4 separate native single-architecture ports** (no universal macOS binaries):

- **macOS Apple Silicon (`arm64`)** — standalone signed `Howie Studio.app` (native Cocoa + CoreAudio frontend + `arm64` Go DAW engine)
- **macOS Intel (`amd64`)** — standalone signed `Howie Studio.app` (native Cocoa + CoreAudio frontend + `x86_64` Go DAW engine)
- **Linux (`amd64`)** — portable `.tar.gz` + installable `.deb` (pure-Go X11 GUI + PipeWire / PulseAudio / ALSA audio)
- **Windows (`amd64`)** — portable GUI `.zip` (pure-Go Win32 GUI + `winmm` stereo audio, no console window)

<p align="center">
  <img src="docs/studio_preview.png" alt="Howie Studio 2.1 Main Workspace" width="900"/>
</p>

<p align="center">
  <img src="docs/home_preview.png" alt="Howie Studio 2.1 Welcome & Theme Gallery" width="900"/>
</p>

---

## Features

- **48 kHz Stereo Real-Time Audio Engine (`daw_engine.go`)**
  - Multi-track arrangement timeline with live per-track and Master stereo VU meters + peak hold, volume faders, equal-power panning, Mute (`M`), Solo (`S`), tempo drag, loop brace, and metronome click.
  - Pre-loaded demo track (**"Howie's Reef Beat"**, 124 BPM) ready to play immediately with `Space`.
- **PolyBLEP Polyphonic Synthesizer & Live Keyboard (`daw_engine.go`, `daw_ui.go`)**
  - 6 presets (*Howie Lead*, *Warm Pad*, *Shark Pluck*, *Deep 808*, *FM Bell*, *Chip Square*), 5 waveforms (*Saw*, *Square*, *Triangle*, *Sine*, *Supersaw*), resonant 2-pole SVF lowpass filter, ADSR amp & filter envelopes, sub-oscillator, clickable 2-octave piano keyboard, and live QWERTY playing (`Z-M`, `Q-P`).
- **8-Pad × 16-Step Drum Machine**
  - 4 built-in kits (*808 Trap*, *909 House*, *Howie Acoustic*, *Lo-Fi Boom*), swing slider, closed-hat/open-hat choke, live step chase, per-pad mute & click audition.
- **Interactive Piano Roll & Mixer Console**
  - Click-to-add, drag-to-move, right-click-to-delete, right-edge-drag-to-resize notes with `1/4`, `1/8`, `1/16` snap, plus vertical Mixer channel strips and Master bus.
- **5-Module Per-Track & Master FX Rack**
  - **3-Band EQ** (biquad low shelf, mid bell, high shelf), **Tube Drive**, **Compressor** (with live gain-reduction meter), tempo-synced **Ping-Pong Delay**, and **Howie Hall Reverb** (powered by our lifted 8-channel Householder FDN engine in `hall.go`), followed by a Master brickwall limiter.
- **Project & Audio File I/O (`daw_io.go`, `aiff.go`)**
  - Native Save & Open for `.howie` project files, `.wav` & `.aiff`/`.aifc` audio clip import with timeline waveform rendering, and offline 48 kHz 16-bit stereo `.wav` mixdown export.
- **8 Live WCAG-Verified Studio Themes (`theme.go`, `gfx.go`)**
  - **Howie** (default matte charcoal-obsidian + `#f5c542` headphone gold), **Chomp**, **Reef**, **Midnight**, **Ember**, **Moss**, **Daylight**, and **Mint**, rendered with embedded **Fira Sans** TrueType fonts and transparent **Widemouth Howie** sprites.

---

## System Requirements

| | Minimum | Recommended |
| :--- | :--- | :--- |
| **CPU** | 64-bit dual-core (`x86_64` with SSE2, or Apple Silicon M1) | 64-bit quad-core+ (`x86_64` with AVX2 + FMA for SIMD DSP, or Apple Silicon M1/M2/M3+) |
| **RAM** | 4 GB | 8 GB+ (16 GB for large multi-track or audio clip sessions) |
| **Storage** | 50 MB free (app only) | 1 GB+ SSD free (for projects, recordings, and exports) |
| **Display** | 1280 × 720 | 1920 × 1080+ (HiDPI / Retina supported) |
| **Audio** | Built-in system audio | Low-latency audio interface (CoreAudio, PipeWire, or Windows Audio) |

### Supported Operating Systems
- **macOS:** macOS 13.0 (Ventura) or later — download the **Apple Silicon (`arm64`)** port on M-series Macs or the **Intel (`amd64`)** port on Intel Macs.
  - First-time launch: drag `Howie Studio.app` to `Applications`. If macOS shows a web-download Gatekeeper prompt, open **System Settings → Privacy & Security → Open Anyway**, or run `xattr -cr "/Applications/Howie Studio.app"` once in Terminal.
- **Windows:** Windows 10 or Windows 11 (64-bit `x86_64`). Double-click `Howie-Studio.exe` (no installer needed).
- **Linux:** Any 64-bit (`x86_64`) desktop distro (`.deb` for Ubuntu, Debian, Mint, Pop!_OS; portable `.tar.gz` for all others) with PipeWire (`pw-cat`), PulseAudio (`pacat`), or ALSA (`aplay`), plus `zenity` or `kdialog` for file pickers.

---

## Build, Test & Package Locally

```bash
# Run static checks & race-tested unit suite (audio engine, WAV/.howie I/O, UI, struct layouts)
go vet ./...
go test -race -v ./...

# Build & package Linux + Windows ports into dist/
./scripts/package.sh 2.1.0

# On macOS, build & ad-hoc codesign both separate ARM64 & Intel ports into dist-macos/
./scripts/package_macos.sh 2.1.0
```

Pushing any `v*` tag triggers [`.github/workflows/build-ports.yml`](.github/workflows/build-ports.yml) across `ubuntu-latest` and `macos-latest` to test, build, codesign, checksum, and publish all 4 separate native ports to GitHub Releases.
