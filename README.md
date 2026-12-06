<div align="center">

<img src="./docs/assets/vivazipline_readme_logo.svg" alt="VivaZipline Download Manager" width="760" />

<h1>VivaZipline Download Manager</h1>

<p><strong>Fast, native, multi-threaded download manager written in Go with a GPU-accelerated UI built on Viva — zero WebView or Electron overhead.</strong></p>

<p>
  <a href="https://jusix08062004.github.io/VivaZipline/">
    <img src="https://img.shields.io/badge/Website-VivaZipline-0a8f6b?style=flat-square" alt="Project Website" />
  </a>
  <a href="https://github.com/jusix08062004/VivaZipline/releases">
    <img src="https://img.shields.io/badge/release-v0.4.17-0ea5e9?style=flat-square" alt="Release v0.4.17" />
  </a>
  <a href="LICENSE">
    <img src="https://img.shields.io/badge/license-MIT-22c55e?style=flat-square" alt="MIT License" />
  </a>
  <img src="https://img.shields.io/badge/Go-1.26.0-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26.0" />
  <img src="https://img.shields.io/badge/UI-Viva%20GPU%20v0.6.12-6366f1?style=flat-square" alt="Viva GPU v0.6.12" />
  <img src="https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux%20%7C%20Android-475569?style=flat-square" alt="Platforms" />
  <a href="https://github.com/jusix08062004/VivaZipline/actions/workflows/ci.yml">
    <img src="https://github.com/jusix08062004/VivaZipline/actions/workflows/ci.yml/badge.svg" alt="CI Status" />
  </a>
</p>

<p>
  <strong>English</strong> • <a href="README-RU.md">Русский</a> •
  <a href="https://jusix08062004.github.io/VivaZipline/">Website</a> •
  <a href="https://github.com/jusix08062004/VivaZipline/releases">Releases</a>
</p>

<p>
  <a href="#demo">Demo</a> •
  <a href="#features">Features</a> •
  <a href="#architecture">Architecture</a> •
  <a href="#android-edition">Android</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="#cli-usage">CLI</a> •
  <a href="#project-structure">Structure</a>
</p>

</div>

---

**VivaZipline** pairs a pure-Go multi-threaded download core with a lightweight native GPU interface built on [Viva](https://github.com/vivaui/viva) (Direct3D 11 on Windows, Vulkan on Linux, Metal on macOS). It supports **HTTP/HTTPS**, **FTP/FTPS**, **BitTorrent/uTP**, **HLS/DASH** streams, desktop browser extensions, and a companion **Android** client.

## Demo

| Main Window | Segment Inspector & Speed Chart |
| :---: | :---: |
| ![VivaZipline Main Window](./docs/assets/vivazipline_readme_main_window.png) | ![Segment Inspector and Speed Chart](./docs/assets/vivazipline_readme_speed_chart.gif) |

> Supports `.torrent` and URL list drag-and-drop, real-time theme/icon/font switching, detached inspector view, and system tray controls.

## Features

- **Multi-Threaded Transfers (up to 32 connections):** dynamic HTTP/FTP byte-range splitting, adaptive segment rebalancing, RFC 6266 filename parsing, Basic/Digest auth, PAC proxy evaluation, and automatic resume.
- **BitTorrent, Magnet & Media Streams:** built-in pure-Go `.torrent` / `magnet:` downloader (`bencode`, DHT, PEX, UPnP, LEDBAT `uTP`), plus `.m3u8` (HLS) and `.mpd` (DASH) stream probing with quality selection.
- **Native GPU UI (~18 MB desktop binary):** rendered directly via Direct3D 11, Vulkan, or Metal without WebView or Electron. Includes **6 color themes** (`light`, `dark`, `ocean`, `emerald`, `sunset`, `nord`), **7 icon presets** (`auto`, `light`, `dark`, `ocean`, `emerald`, `sunset`, `classic`), and **4 fonts** (`System UI`, `Inter`, `Manrope`, `IBM Plex Sans`).
- **24 Languages (with RTL):** English, Russian, Uzbek, Turkmen, Tatar, Kazakh, Kyrgyz, Azerbaijani, Turkish, Ukrainian, Belarusian, German, French, Spanish, Portuguese, Italian, Polish, Chinese, Japanese, Korean, Arabic (RTL), Hindi, Persian (RTL), and Indonesian.
- **Desktop Browser Extensions (Chrome, Edge, Firefox):** Manifest V3 and Firefox WebExtension packages communicating via Native Messaging and an authenticated local HTTP bridge with configurable auto-start or prompt behavior.
- **Security, Startup & Auto-Update:** stores proxy passwords in the OS credential store, clears Windows NTFS `:Zone.Identifier` (Mark of the Web) streams after completion, supports OS login autostart, and verifies releases via `SHA256SUMS.txt`.

## Architecture

| Component | Stack & Details |
| :--- | :--- |
| **Core Engine** | Go `1.26.0` (`internal/engine`): segmented HTTP/FTP, BitTorrent/DHT/PEX/`uTP`, HLS/DASH probing, queues, MOTW cleanup |
| **Desktop UI** | [Viva v0.6.12](https://github.com/vivaui/viva) (`internal/uiapp`, `internal/branding`): D3D11 / Vulkan / Metal, `CGO_ENABLED=0` on Windows & Linux |
| **Browser Bridge** | `extension/` + `internal/bridge`: Chrome/Edge MV3, Firefox XPI, Native Messaging + token-authenticated localhost API |
| **Android App** | Kotlin Jetpack Compose Liquid Glass (`android/`) backed by Go C-shared JNI core (`mobile/core`, `mobile/androidbridge`) |
| **Website** | TypeScript + React + Vite + Tailwind CSS (`web/`), published to [GitHub Pages](https://jusix08062004.github.io/VivaZipline/) |
| **CI/CD & Packaging** | `go tool viva`, NSIS `.exe`, `.deb`, `.rpm`, `.tar.gz`, macOS `.dmg` / `.zip`, Android `.apk` / `.aar`, `.zip` / `.xpi` |

## Android Edition

- **Jetpack Compose Liquid Glass UI:** shares all 6 themes (`light`, `dark`, `ocean`, `emerald`, `sunset`, `nord`), adaptive project icons, and full 24-language localization (including RTL).
- **External Browser Workflow:** forwards downloads from external browsers (Chrome, Edge, Firefox) via **Share -> VivaZipline**, system link/Intent filters (`.torrent`, `magnet:`, direct files), and clipboard detection.
- **Split & Universal Releases:** prebuilt APKs for `arm64-v8a`, `armeabi-v7a`, `x86_64`, and `universal`, plus the reusable Go JNI library (`.aar`), signed with v1+v2+v3 release certificates.

## Quick Start

Prebuilt packages for **Windows**, **macOS**, **Linux**, **Android**, and **Browser Extensions** are available on [GitHub Releases](https://github.com/jusix08062004/VivaZipline/releases) and on the [Downloads page](https://jusix08062004.github.io/VivaZipline/#/download).

### Build Prerequisites

- **Go 1.26.0+** (`go tool viva` is declared in `go.mod`)
- **Linux:** `libxcb1`, `libxcb-cursor0`, `libcairo2`, `libpango-1.0-0`, `libpangocairo-1.0-0`, `libfontconfig1`, `libvulkan1` (or `mesa-vulkan-drivers`)
- **macOS:** Xcode Command Line Tools (`cgo` + Cocoa/Metal)
- **Android APK (optional):** JDK 17, Android SDK 35, Android NDK 27+
- **Website (optional):** Node.js 22+

### Local Commands

```bash
# Clone the repository
git clone https://github.com/jusix08062004/VivaZipline.git
cd VivaZipline

# Run the desktop app with hot-reload
go tool viva dev .

# Format check, static analysis, Viva checks, and test suite
gofmt -l .
go vet ./...
go tool viva vet
go test -count=1 ./...

# Build desktop binary into build/ and browser extensions into build/extensions/
go tool viva build
go run tools/build_extensions.go

# Build the static documentation website into web/dist/
npm --prefix web ci
npm --prefix web run build
```

## CLI Usage

```bash
# Open the Add Download modal with a URL
VivaZipline https://example.com/archive.zip

# Silent immediate download into a target folder
VivaZipline --silent --start -o ~/Downloads/ISO https://example.com/image.iso

# Queue links into "Night" and start or stop the queue
VivaZipline -q Night --silent https://example.com/pack1.zip
VivaZipline --start-queue Night
VivaZipline --stop-queue Night

# Import/export download lists, launch hidden in tray, or check version
VivaZipline --import links.txt
VivaZipline --export backup.json
VivaZipline --nowindow
VivaZipline --version
```

## Project Structure

<details>
<summary>Show repository layout</summary>

```text
.
├── .github/workflows/       # CI (Linux/Windows/macOS/Android), Release packages & Pages deploy
├── android/                 # Kotlin Jetpack Compose Android app & Gradle wrapper (engine AAR + APK splits)
├── assets/                  # Embedded icons (light/dark png/ico/icns/svg), UI logo & fonts (Inter, Manrope, IBM Plex Sans)
├── docs/assets/             # README branding SVG, desktop screenshot and demo GIF
├── extension/               # Browser extension source (Chrome & Edge MV3, Firefox WebExtension)
├── internal/
│   ├── bencode/             # .torrent metadata parser and encoder
│   ├── branding/            # Shared themes, bundled font registration and vector icons
│   ├── bridge/              # Native Messaging host and authenticated localhost HTTP bridge
│   ├── engine/              # VivaZipline core: multi-threaded transfers, BitTorrent, HLS/DASH, queues, MOTW, updater
│   ├── filename/            # Content-Disposition parser (RFC 6266) and filename sanitization
│   ├── httpauth/            # HTTP Basic/Digest authentication (RFC 7616 / 2617)
│   ├── mediahead/           # MP4/WebM/HLS container header and track probing
│   ├── pac/                 # Proxy Auto-Config (PAC) script evaluator
│   ├── psl/                 # Public Suffix List for cookie domain scoping
│   ├── qr/ & quickxor/      # QR code generation & OneDrive QuickXorHash verification
│   ├── sitemap/             # Sitemap and batch link list parsing
│   ├── uiapp/               # Viva GPU desktop UI, 24 languages, inspector, tray and settings modals
│   ├── unpack/              # Archive extraction (.zip, .tar.gz, .tar.bz2, etc.)
│   └── utp/                 # Pure-Go uTP (LEDBAT/UDP) transport for BitTorrent
├── mobile/                  # Go JNI engine bindings (`core/`, `androidbridge/`)
├── tools/                   # Packaging & asset generators (`build_extensions.go`, `build_android_icons.go`)
├── web/                     # TypeScript + React + Vite + Tailwind CSS website
├── main.go                  # Desktop entrypoint (CLI, single-instance lock, bridge & GUI startup)
├── main_test.go             # Headless desktop window verification test
└── viva.toml                # Viva build and packaging manifest
```

</details>

## Contributing & License

Contributions and bug reports are welcome:

1. Fork the repository and create a feature branch (`git checkout -b feat/my-change`).
2. Verify formatting and tests (`gofmt -l . && go vet ./... && go tool viva vet && go test -count=1 ./...`).
3. Open a Pull Request describing your changes.

Released under the **MIT License** — see [LICENSE](LICENSE).
