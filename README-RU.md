<div align="center">

<img src="./docs/assets/vivazipline_readme_logo.svg" alt="VivaZipline Download Manager" width="800" />

<h1>VivaZipline Download Manager</h1>

<p><strong>Быстрый нативный многопоточный менеджер загрузок на Go с GPU-ускоренным интерфейсом на базе Viva (без WebView и Electron).</strong></p>

<p>
  <a href="https://github.com/jusix08062004/VivaZipline/releases">
    <img src="https://img.shields.io/badge/version-0.4.13-0ea5e9?style=flat-square" alt="Версия 0.4.13" />
  </a>
  <a href="LICENSE">
    <img src="https://img.shields.io/badge/license-MIT-22c55e?style=flat-square" alt="MIT License" />
  </a>
  <img src="https://img.shields.io/badge/Go-1.26.0-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26.0" />
  <img src="https://img.shields.io/badge/UI-Viva%20GPU%20v0.6.12-6366f1?style=flat-square" alt="Viva UI v0.6.12" />
  <img src="https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS%20%7C%20Android-475569?style=flat-square" alt="Платформы: Windows, Linux, macOS, Android" />
  <a href="https://github.com/jusix08062004/VivaZipline/actions/workflows/ci.yml">
    <img src="https://github.com/jusix08062004/VivaZipline/actions/workflows/ci.yml/badge.svg" alt="Статус CI" />
  </a>
</p>

<p>
  <a href="README.md">English</a> • <strong>Русский</strong>
</p>

<p>
  <a href="#-демонстрация">Демо</a> •
  <a href="#-ключевые-возможности">Возможности</a> •
  <a href="#-технологический-стек">Стек</a> •
  <a href="#-быстрый-старт">Установка</a> •
  <a href="#-использование-и-архитектура">Использование</a> •
  <a href="#-дорожная-карта">Дорожная карта</a>
</p>

</div>

---

**VivaZipline** решает проблему тяжёлых браузерных загрузчиков и WebView/Electron-обёрток: сетевое многопоточное ядро **VivaZipline** на чистом Go (на базе **Zipline**) объединено с лёгким нативным интерфейсом **Viva**, который рисуется напрямую на GPU (Direct3D 11, Vulkan, Metal). Приложение занимает минимум места на диске и поддерживает HTTP/HTTPS, FTP/FTPS, BitTorrent/uTP, видеопотоки HLS/DASH и перехват ссылок из браузеров.

## 🎬 Демонстрация

| Главное окно | График скорости |
| :---: | :---: |
| ![Главное окно VivaZipline](./docs/assets/vivazipline_readme_main_window.png) | ![Инспектор потоков и скорости](./docs/assets/vivazipline_readme_speed_chart.gif) |

> Поддерживаются перетаскивание `.torrent`-файлов и списков URL, мгновенное переключение тем, иконок и шрифтов, а также системный трей с нативными уведомлениями.

## ✨ Ключевые возможности

- 🚀 **Многопоточное сегментированное скачивание (до 32 потоков):** ускорение загрузки за счёт параллельных диапазонов, умного перераспределения сегментов и автовозобновления при обрывах.
- 🌐 **Универсальные протоколы и форматы:** HTTP(S), FTP(S), BitTorrent и Magnet-ссылки (uTP, UPnP), потоки HLS/DASH с выбором качества, а также автоматическая распаковка архивов.
- 🎨 **Нативный GPU-интерфейс без WebView:** плавные анимации на базе [Viva v0.6.12](https://github.com/vivaui/viva) (Direct3D 11 на Windows, Vulkan на Linux, Metal на macOS), **6 цветовых тем** (`Light`, `Dark`, `Ocean`, `Emerald`, `Sunset`, `Nord`), **7 вариантов иконки приложения/трея**, **4 шрифта интерфейса** (`System UI`, `Inter`, `Manrope`, `IBM Plex Sans`), отдельный инспектор сегментов и график скорости в реальном времени.
- 🌍 **24 языка интерфейса:** полная локализация, включая русский, английский, узбекский (`uz`), туркменский (`tk`), татарский (`tt`), казахский, турецкий, арабский (RTL) и другие.
- 🧩 **Расширения для Chrome, Edge и Firefox:** перехват загрузок по размеру и типам файлов с опцией автозапуска загрузки через Native Messaging и защищённый локальный HTTP-мост.
- 🛡️ **Кроссплатформенная безопасность и чистота файлов:** хранение паролей прокси в системном Keychain / Credential Manager / Secret Service и автоматическая очистка альтернативного потока NTFS `:Zone.Identifier` (Mark of the Web) в Windows после завершения скачивания.
- 🚀 **Автозапуск системы и Android-версия:** поддержка запуска при входе в систему (свёрнутым в трей при его включении) для Windows/macOS/Linux, а также нативное Android-приложение на Kotlin Jetpack Compose с Go-движком (`.aar` / `.apk`).
- 🔄 **Автообновление с проверкой SHA-256:** фоновая проверка релизов на GitHub, верификация хэша через `SHA256SUMS.txt` и бесшовная замена/перезапуск на Windows, macOS и Linux.

## 🧱 Технологический стек

| Слой | Технологии и модули |
| :--- | :--- |
| **Язык и рантайм** | Go `1.26.0` (сеть на чистой стандартной библиотеке без лишних зависимостей) |
| **Графический интерфейс** | [Viva v0.6.12](https://github.com/vivaui/viva) (Direct3D 11 / Vulkan / Metal, `CGO_ENABLED=0` на Windows и Linux) |
| **Сетевое ядро** | Ядро VivaZipline (на базе [Zipline](https://github.com/Oshan96/Zipline), `internal/engine`): сегментатор, HTTP Auth (`Digest`/`Basic`), PAC-прокси, uTP (`internal/utp`), BitTorrent (`internal/bencode`) |
| **Браузерная интеграция** | Manifest V3 для Chrome/Edge, XPI для Firefox, Native Messaging + локальный HTTP-мост (`extension/`, `internal/bridge`) |
| **Сборка и CI/CD** | `go tool viva`, NSIS (`.exe`), `.deb` / `.rpm` / `.tar.gz`, macOS `.dmg` / `.zip` (`arm64`, `amd64`, `universal`), GitHub Actions |

## ⚡ Быстрый старт

### Требования
- **Go 1.26.0+**
- Для сборки или запуска на **Linux**: `libxcb1`, `libxcb-cursor0`, `libcairo2`, `libpango-1.0-0`, `libpangocairo-1.0-0`, `libfontconfig1`, `libvulkan1` (или `mesa-vulkan-drivers` для программного рендеринга).
- Для сборки на **macOS**: Xcode Command Line Tools (`cgo` + Metal/Cocoa).

### Установка и запуск из исходников

```bash
# 1. Клонируйте репозиторий
git clone https://github.com/jusix08062004/VivaZipline.git
cd VivaZipline

# 2. Запустите приложение в режиме разработки с hot-reload
go tool viva dev .
```

### Сборка релиза и расширений браузера

```bash
# Проверка форматирования, линтеров и прогон всех тестов
gofmt -l .
go vet ./...
go tool viva vet
go test -count=1 ./...

# Сборка релизного бинарника текущей платформы в build/
go tool viva build

# Сборка архивов расширений (Chrome, Edge, Firefox) в build/extensions/
go run tools/build_extensions.go
```

Готовые установщики и архивы для **Windows (`.exe`, `.zip`)**, **Linux (`.deb`, `.rpm`, `.tar.gz`)**, **macOS (`.dmg`, `arm64`/`amd64`/`universal` `.zip`)**, **Android (`.apk` для `arm64-v8a`, `armeabi-v7a`, `x86_64`, `universal` + `.aar`)** и **расширений браузеров (`.zip`, `.xpi`)** собираются автоматически на странице [GitHub Releases](https://github.com/jusix08062004/VivaZipline/releases).

### Android-версия (Jetpack Compose Liquid Glass)

- Интерфейс в стиле **Liquid Glass** (`light`, `dark`, `ocean`, `emerald`, `sunset`, `nord`), фирменные иконки проекта и полная локализация на **24 языка** (включая RTL для арабского и персидского).
- Встроенная вкладка **Браузер** на базе WebView с перехватом загрузок и передачей `Cookie`, `Referer` и `User-Agent`, поддержка «Поделиться» / системных Intent-ссылок, `.torrent`, `magnet:` и перехвата из буфера обмена.
- Релизная подпись APK v1+v2+v3 (через GitHub Secrets `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEYSTORE_ALIAS`, `ANDROID_KEY_PASSWORD` либо автоматическим релизным ключом).

## 🛠️ Использование и архитектура

### Командная строка (CLI)

```bash
# Добавить ссылку через диалоговое окно
VivaZipline https://example.com/archive.zip

# Мгновенная фоновая загрузка без диалогового окна в указанную папку
VivaZipline --silent --start -o ~/Downloads/ISO https://example.com/image.iso

# Поставить загрузку в очередь "Night" или управлять очередями
VivaZipline -q Night --silent https://example.com/pack1.zip
VivaZipline --start-queue Night

# Запустить приложение свёрнутым в системный трей и вывести версию
VivaZipline --nowindow
VivaZipline --version
```

### Структура проекта

<details>
<summary>Структура проекта VivaZipline</summary>

```text
.
├── .github/workflows/       # CI (Linux/Windows/macOS матрица) и Release (NSIS/deb/rpm/dmg/extensions)
├── assets/                  # Логотип, встроенные шрифты (Inter, Manrope, IBM Plex Sans) и иконки приложения (light/dark, ico/icns/png)
├── docs/assets/             # Логотип README (SVG), скриншоты и демонстрационный GIF
├── extension/               # Расширение браузера (Chrome и Edge MV3, Firefox)
├── internal/
│   ├── bencode/             # Парсер и сериализатор .torrent-метаданных
│   ├── bridge/              # Native Messaging и локальный HTTP-мост для браузеров
│   ├── engine/              # Ядро VivaZipline: многопоточные загрузки, очереди, автообновление, MOTW
│   ├── filename/            # Разбор Content-Disposition (RFC 6266 / TC2231) и санитизация имён
│   ├── httpauth/            # HTTP Basic/Digest аутентификация (RFC 7616 / 2617)
│   ├── mediahead/           # Парсинг заголовков и потоков MP4/WebM/HLS
│   ├── pac/                 # Выполнение Proxy Auto-Config (PAC) скриптов
│   ├── psl/                 # Public Suffix List для безопасной обработки cookie
│   ├── qr/ & quickxor/      # Генерация QR-кодов и хэширование OneDrive QuickXorHash
│   ├── sitemap/             # Парсинг карт сайтов и пакетных списков ссылок
│   ├── uiapp/               # Нативный Viva GPU UI, 24 языка, темы/шрифты/иконки, инспектор, системный трей
│   ├── unpack/              # Безопасная распаковка архивов (.zip, .tar.gz, .tar.bz2 и др.)
│   └── utp/                 # Реализация протокола uTP (LEDBAT/UDP) для BitTorrent
├── tools/                   # Генератор пакетов браузерных расширений (build_extensions.go)
├── main.go                  # Точка входа (CLI, single-instance lock, запуск моста и GUI)
├── main_test.go             # Headless-проверка инициализации главного окна
└── viva.toml                # Манифест приложения для viva build/package
```

</details>

## 🗺️ Дорожная карта

- [x] Многопоточное ядро VivaZipline с поддержкой HTTP(S), FTP(S), BitTorrent/uTP и HLS/DASH
- [x] Нативный GPU-интерфейс на Viva v0.6.12 с 6 темами, настраиваемыми иконками, шрифтами и системным треем
- [x] Полная локализация на 24 языка (включая RTL)
- [x] Очистка Mark of the Web (`:Zone.Identifier`) для скачанных файлов в Windows
- [x] Расширения для Chrome, Edge и Firefox через Native Messaging с поддержкой автозапуска
- [x] Кроссплатформенный CI/CD в GitHub Actions и автообновление с проверкой SHA-256

## 🤝 Вклад в проект и лицензия

Будем рады pull request'ам и issue с описанием идей или найденных ошибок:
1. Сделайте форк репозитория и создайте ветку (`git checkout -b feat/my-feature`).
2. Проверьте код перед отправкой: `gofmt -l . && go vet ./... && go test -count=1 ./...`.
3. Откройте Pull Request с кратким описанием изменений.

Проект распространяется под лицензией **MIT** — подробности в файле [LICENSE](LICENSE).
