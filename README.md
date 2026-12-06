<div align="center">

<img src="./docs/assets/vivazipline_readme_logo.svg" alt="VivaZipline Download Manager" width="800" />

<h1>VivaZipline Download Manager</h1>

<p><strong>A fast, native, multi-threaded download manager written in Go with a GPU-accelerated UI built on Viva (no WebView or Electron).</strong></p>

<p>
  <a href="https://github.com/jusix08062004/VivaZipline/releases">
    <img src="https://img.shields.io/badge/version-0.4.16-0ea5e9?style=flat-square" alt="Version 0.4.16" />
  </a>
  <a href="LICENSE">
    <img src="https://img.shields.io/badge/license-MIT-22c55e?style=flat-square" alt="MIT License" />
  </a>
  <img src="https://img.shields.io/badge/Go-1.26.0-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26.0" />
  <img src="https://img.shields.io/badge/UI-Viva%20GPU%20v0.6.12-6366f1?style=flat-square" alt="Viva UI v0.6.12" />
  <img src="https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS%20%7C%20Android-475569?style=flat-square" alt="Platforms: Windows, Linux, macOS, Android" />
  <a href="https://github.com/jusix08062004/VivaZipline/actions/workflows/ci.yml">
    <img src="https://github.com/jusix08062004/VivaZipline/actions/workflows/ci.yml/badge.svg" alt="CI Status" />
  </a>
</p>

<p>
  <strong>English</strong> • <a href="README-RU.md">Русский</a>
</p>

<p>
  <a href="#-demo">Demo</a> •
  <a href="#-key-features">Features</a> •
  <a href="#-tech-stack">Tech Stack</a> •
  <a href="#-quick-start">Installation</a> •
  <a href="#-usage--architecture">Usage</a> •
  <a href="#-roadmap">Roadmap</a>
</p>

</div>

---

**VivaZipline** solves the problem of bloated browser downloaders and heavy WebView/Electron wrappers by pairing the pure-Go multi-threaded **VivaZipline** engine (built on the **Zipline** core) with a lightweight native **Viva** interface rendered directly on the GPU (Direct3D 11, Vulkan, Metal). The application stays compact on disk and supports HTTP/HTTPS, FTP/FTPS, BitTorrent/uTP, HLS/DASH streams, and browser link capture.

## 🎬 Demo

| Main Window | Speed Chart & Inspector |
| :---: | :---: |
| ![VivaZipline Main Window](./docs/assets/vivazipline_readme_main_window.png) | ![Segment Inspector and Speed Chart](./docs/assets/vivazipline_readme_speed_chart.gif) |

> Supports drag-and-drop for `.torrent` files and URL lists, instant theme/icon/font switching, and a system tray icon with native notifications.

## ✨ Key Features

- 🚀 **Multi-Threaded Segmented Downloads (up to 32 connections):** accelerates transfers using parallel byte ranges, dynamic segment rebalancing, and automatic resume after network drops.
- 🌐 **Broad Protocol & Format Support:** HTTP(S), FTP(S), BitTorrent and magnet links (uTP, UPnP), HLS/DASH video streams with quality selection, and automatic archive extraction.
- 🎨 **Native GPU UI without WebView:** smooth animations powered by [Viva v0.6.12](https://github.com/vivaui/viva) (Direct3D 11 on Windows, Vulkan on Linux, Metal on macOS), featuring **6 color themes** (`Light`, `Dark`, `Ocean`, `Emerald`, `Sunset`, `Nord`), **7 app/tray icon presets**, **4 UI fonts** (`System UI`, `Inter`, `Manrope`, `IBM Plex Sans`), a detached segment inspector, and a real-time speed chart.
- 🌍 **24 UI Languages:** full localization including English, Russian, Uzbek (`uz`), Turkmen (`tk`), Tatar (`tt`), Kazakh, Turkish, Arabic (RTL), and more.
- 🧩 **Browser Extensions for Chrome, Edge, and Firefox:** intercepts downloads by file size and extension with an auto-start option via Native Messaging and a local authenticated HTTP bridge.
- 🛡️ **Cross-Platform Security & Clean Files:** stores proxy credentials in the OS Keychain / Credential Manager / Secret Service and automatically clears Windows NTFS `:Zone.Identifier` (Mark of the Web) streams upon completion.
- 🚀 **System Startup & Android Edition:** supports launching with OS login (minimized to tray when enabled) on Windows/macOS/Linux, plus a native Kotlin Jetpack Compose Android app backed by the Go engine (`.aar` / `.apk`).
- 🔄 **Auto-Updater with SHA-256 Verification:** background GitHub Release checks, `SHA256SUMS.txt` digest verification, and seamless self-update on Windows, macOS, and Linux.

## 🧱 Tech Stack

| Layer | Technologies & Modules |
| :--- | :--- |
| **Language & Runtime** | Go `1.26.0` (standard-library networking core without heavy runtime bloat) |
| **Graphical Interface** | [Viva v0.6.12](https://github.com/vivaui/viva) (Direct3D 11 / Vulkan / Metal, `CGO_ENABLED=0` on Windows and Linux) |
| **Download Engine** | VivaZipline Core ([Zipline](https://github.com/Oshan96/Zipline)-based `internal/engine`): segmenter, HTTP Auth (`Digest`/`Basic`), PAC proxy, uTP (`internal/utp`), BitTorrent (`internal/bencode`) |
| **Browser Integration** | Manifest V3 for Chrome/Edge, XPI for Firefox, Native Messaging + local HTTP bridge (`extension/`, `internal/bridge`) |
| **Build & CI/CD** | `go tool viva`, NSIS (`.exe`), `.deb` / `.rpm` / `.tar.gz`, macOS `.dmg` / `.zip` (`arm64`, `amd64`, `universal`), GitHub Actions |

## ⚡ Quick Start

### Prerequisites
- **Go 1.26.0+**
- **Linux** (build/run): `libxcb1`, `libxcb-cursor0`, `libcairo2`, `libpango-1.0-0`, `libpangocairo-1.0-0`, `libfontconfig1`, `libvulkan1` (or `mesa-vulkan-drivers` for software rendering).
- **macOS** (build): Xcode Command Line Tools (`cgo` + Metal/Cocoa).

### Run from Source

```bash
# 1. Clone the repository
git clone https://github.com/jusix08062004/VivaZipline.git
cd VivaZipline

# 2. Launch the app in dev mode with hot-reload
go tool viva dev .
```

### Build Release & Browser Extensions

```bash
# Check formatting, run linters, and execute the test suite
gofmt -l .
go vet ./...
go tool viva vet
go test -count=1 ./...

# Build the release binary for your current platform into build/
go tool viva build

# Package browser extensions (Chrome, Edge, Firefox) into build/extensions/
go run tools/build_extensions.go
```

Prebuilt installers and archives for **Windows (`.exe`, `.zip`)**, **Linux (`.deb`, `.rpm`, `.tar.gz`)**, **macOS (`.dmg`, `arm64`/`amd64`/`universal` `.zip`)**, **Android (`.apk` for `arm64-v8a`, `armeabi-v7a`, `x86_64`, `universal` + `.aar`)**, and **Browser Extensions (`.zip`, `.xpi`)** are published automatically on [GitHub Releases](https://github.com/jusix08062004/VivaZipline/releases).

### Android Edition (Jetpack Compose Liquid Glass)

- Built with Jetpack Compose **Liquid Glass** UI (`light`, `dark`, `ocean`, `emerald`, `sunset`, `nord`), project adaptive icons, and full **24-language** localization (including RTL for Arabic and Persian).
- Includes an integrated **WebView Browser** tab that intercepts downloads with `Cookie`, `Referer`, and `User-Agent` headers, plus system browser Share/Intent filters and clipboard quick-capture.
- Signed with v1+v2+v3 release signing (`ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEYSTORE_ALIAS`, `ANDROID_KEY_PASSWORD` GitHub Secrets; or an automatic non-debug release certificate when secrets are unset).

## 🛠️ Usage & Architecture

### Command-Line Interface (CLI)

```bash
# Add a link via the Add Download dialog
VivaZipline https://example.com/archive.zip

# Silent background download without UI prompt into a custom folder
VivaZipline --silent --start -o ~/Downloads/ISO https://example.com/image.iso

# Queue a download into "Night" or control queues
VivaZipline -q Night --silent https://example.com/pack1.zip
VivaZipline --start-queue Night

# Start minimized in the system tray or print version info
VivaZipline --nowindow
VivaZipline --version
```

### Project Structure

<details>
<summary>VivaZipline Project Structure</summary>

```text
.
├── .github/workflows/       # CI (Linux/Windows/macOS matrix) & Release (NSIS/deb/rpm/dmg/extensions)
├── assets/                  # UI logo, bundled fonts (Inter, Manrope, IBM Plex Sans), and app icons (light/dark, ico/icns/png)
├── docs/assets/             # README branding SVG, screenshots, and demo GIF
├── extension/               # Browser extension source (Chrome & Edge MV3, Firefox)
├── internal/
│   ├── bencode/             # .torrent metadata parser and serializer
│   ├── bridge/              # Native Messaging and authenticated local HTTP bridge
│   ├── engine/              # VivaZipline core: segmented downloads, queues, auto-update, MOTW
│   ├── filename/            # Content-Disposition parsing (RFC 6266 / TC2231) and filename sanitization
│   ├── httpauth/            # HTTP Basic/Digest authentication (RFC 7616 / 2617)
│   ├── mediahead/           # MP4/WebM/HLS container header and stream probing
│   ├── pac/                 # Proxy Auto-Config (PAC) script execution
│   ├── psl/                 # Public Suffix List for safe cookie scoping
│   ├── qr/ & quickxor/      # QR code generation and OneDrive QuickXorHash verification
│   ├── sitemap/             # Sitemap and batch URL list parsing
│   ├── uiapp/               # Native Viva GPU UI, 24 languages, themes/fonts/icons, inspector, system tray
│   ├── unpack/              # Safe archive extraction (.zip, .tar.gz, .tar.bz2, etc.)
│   └── utp/                 # uTP (LEDBAT/UDP) transport protocol for BitTorrent
├── tools/                   # Browser extension packager (build_extensions.go)
├── main.go                  # Entry point (CLI flags, single-instance lock, bridge & GUI startup)
├── main_test.go             # Headless main window initialization test
└── viva.toml                # Application manifest for viva build/package
```

</details>

## 🗺️ Roadmap

- [x] Multi-threaded VivaZipline download core with HTTP(S), FTP(S), BitTorrent/uTP, and HLS/DASH support
- [x] Native GPU UI on Viva v0.6.12 with 6 themes, custom app/tray icons, bundled fonts, and system tray
- [x] Full localization across 24 languages (including RTL support)
- [x] Mark of the Web (`:Zone.Identifier`) cleanup for downloaded files on Windows
- [x] Chrome, Edge, and Firefox extensions via Native Messaging with auto-start control
- [x] Cross-platform GitHub Actions CI/CD and SHA-256 verified auto-updater

## 🤝 Contributing & License

Pull requests and issues with bug reports or feature ideas are always welcome:
1. Fork the repository and create a branch (`git checkout -b feat/my-feature`).
2. Verify code formatting, vetting, and tests before submitting: `gofmt -l . && go vet ./... && go test -count=1 ./...`.
3. Open a Pull Request with a concise description of your changes.

Released under the **MIT License** — see [LICENSE](LICENSE) for details.
