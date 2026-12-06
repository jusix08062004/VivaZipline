<div align="center">

<img src="./docs/assets/vivazipline_readme_logo.svg" alt="VivaZipline Download Manager" width="760" />

<h1>VivaZipline Download Manager</h1>

<p><strong>Быстрый нативный многопоточный менеджер загрузок на Go с GPU-ускоренным интерфейсом на базе Viva — без WebView и Electron.</strong></p>

<p>
  <a href="https://jusix08062004.github.io/VivaZipline/">
    <img src="https://img.shields.io/badge/Website-VivaZipline-0a8f6b?style=flat-square" alt="Сайт проекта" />
  </a>
  <a href="https://github.com/jusix08062004/VivaZipline/releases">
    <img src="https://img.shields.io/badge/release-v0.4.17-0ea5e9?style=flat-square" alt="Релиз v0.4.17" />
  </a>
  <a href="LICENSE">
    <img src="https://img.shields.io/badge/license-MIT-22c55e?style=flat-square" alt="MIT License" />
  </a>
  <img src="https://img.shields.io/badge/Go-1.26.0-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26.0" />
  <img src="https://img.shields.io/badge/UI-Viva%20GPU%20v0.6.12-6366f1?style=flat-square" alt="Viva GPU v0.6.12" />
  <img src="https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux%20%7C%20Android-475569?style=flat-square" alt="Платформы" />
  <a href="https://github.com/jusix08062004/VivaZipline/actions/workflows/ci.yml">
    <img src="https://github.com/jusix08062004/VivaZipline/actions/workflows/ci.yml/badge.svg" alt="Статус CI" />
  </a>
</p>

<p>
  <a href="README.md">English</a> • <strong>Русский</strong> •
  <a href="https://jusix08062004.github.io/VivaZipline/">Сайт</a> •
  <a href="https://github.com/jusix08062004/VivaZipline/releases">Релизы</a>
</p>

<p>
  <a href="#демонстрация">Демо</a> •
  <a href="#возможности">Возможности</a> •
  <a href="#архитектура">Архитектура</a> •
  <a href="#android-версия">Android</a> •
  <a href="#быстрый-старт">Установка</a> •
  <a href="#командная-строка-cli">CLI</a> •
  <a href="#структура-проекта">Структура</a>
</p>

</div>

---

**VivaZipline** объединяет многопоточное сетевое ядро на чистом Go с лёгким нативным GPU-интерфейсом на [Viva](https://github.com/vivaui/viva) (Direct3D 11 на Windows, Vulkan на Linux, Metal на macOS). Приложение поддерживает **HTTP/HTTPS**, **FTP/FTPS**, **BitTorrent/uTP**, видеопотоки **HLS/DASH**, расширения для настольных браузеров и клиент для **Android**.

## Демонстрация

| Главное окно | Инспектор сегментов и график скорости |
| :---: | :---: |
| ![Главное окно VivaZipline](./docs/assets/vivazipline_readme_main_window.png) | ![Инспектор потоков и скорости](./docs/assets/vivazipline_readme_speed_chart.gif) |

> Поддерживаются перетаскивание `.torrent`-файлов и списков URL, мгновенная смена темы/иконки/шрифта, отдельный инспектор потоков и системный трей.

## Возможности

- **Многопоточные загрузки (до 32 подключений):** динамическое сегментирование HTTP/FTP по диапазонам байтов, адаптивное перераспределение сегментов, разбор имён по RFC 6266, аутентификация Basic/Digest, PAC-прокси и автодокачка.
- **BitTorrent, Magnet и видеопотоки:** встроенное ядро на чистом Go для `.torrent` и `magnet:` (`bencode`, DHT, PEX, UPnP, транспорт LEDBAT `uTP`), а также анализ `.m3u8` (HLS) и `.mpd` (DASH) с выбором качества.
- **Нативный GPU-интерфейс (~18 МБ бинарник):** рендеринг напрямую через Direct3D 11, Vulkan или Metal без WebView и Electron. Доступны **6 цветовых тем** (`light`, `dark`, `ocean`, `emerald`, `sunset`, `nord`), **7 пресетов иконок** (`auto`, `light`, `dark`, `ocean`, `emerald`, `sunset`, `classic`) и **4 шрифта** (`System UI`, `Inter`, `Manrope`, `IBM Plex Sans`).
- **24 языка интерфейса (включая RTL):** русский, английский, узбекский, туркменский, татарский, казахский, кыргызский, азербайджанский, турецкий, украинский, белорусский, немецкий, французский, испанский, португальский, итальянский, польский, китайский, японский, корейский, арабский (RTL), хинди, персидский (RTL) и индонезийский.
- **Расширения для Chrome, Edge и Firefox:** пакеты Manifest V3 и Firefox WebExtension через Native Messaging и локальный HTTP-мост с выбором автозапуска загрузки или подтверждения.
- **Безопасность, автозагрузка и обновления:** хранение учётных данных прокси в системном хранилище ключей, очистка NTFS-потока `:Zone.Identifier` (Mark of the Web) в Windows, автозапуск с системой и автообновление с проверкой `SHA256SUMS.txt`.

## Архитектура

| Компонент | Стек и назначение |
| :--- | :--- |
| **Сетевое ядро** | Go `1.26.0` (`internal/engine`): сегментация HTTP/FTP, BitTorrent/DHT/PEX/`uTP`, HLS/DASH, очереди, очистка MOTW |
| **Интерфейс ПК** | [Viva v0.6.12](https://github.com/vivaui/viva) (`internal/uiapp`, `internal/branding`): D3D11 / Vulkan / Metal, `CGO_ENABLED=0` на Windows и Linux |
| **Мост браузеров** | `extension/` + `internal/bridge`: Chrome/Edge MV3, Firefox XPI, Native Messaging + защищённый локальный HTTP API |
| **Android-клиент** | Kotlin Jetpack Compose Liquid Glass (`android/`) поверх Go C-shared JNI ядра (`mobile/core`, `mobile/androidbridge`) |
| **Веб-сайт** | TypeScript + React + Vite + Tailwind CSS (`web/`), публикация на [GitHub Pages](https://jusix08062004.github.io/VivaZipline/) |
| **CI/CD и пакеты** | `go tool viva`, NSIS `.exe`, `.deb`, `.rpm`, `.tar.gz`, macOS `.dmg` / `.zip`, Android `.apk` / `.aar`, `.zip` / `.xpi` |

## Android-версия

- **Интерфейс Liquid Glass на Jetpack Compose:** 6 тем оформления (`light`, `dark`, `ocean`, `emerald`, `sunset`, `nord`), фирменные адаптивные иконки и полная локализация на 24 языка (включая RTL).
- **Работа с внешним браузером:** перехват ссылок из Chrome, Edge, Firefox и других браузеров через системное меню **«Поделиться» -> VivaZipline**, фильтры Intent (прямые ссылки, `.torrent`, `magnet:`) и отслеживание буфера обмена.
- **Отдельные и универсальный APK:** релизные сборки под `arm64-v8a`, `armeabi-v7a`, `x86_64` и `universal`, а также библиотека JNI (`.aar`), подписанные сертификатом v1+v2+v3.

## Быстрый старт

Готовые сборки для **Windows**, **macOS**, **Linux**, **Android** и **расширений браузеров** доступны в [GitHub Releases](https://github.com/jusix08062004/VivaZipline/releases) и на [странице загрузок](https://jusix08062004.github.io/VivaZipline/#/download).

### Требования для сборки из исходников

- **Go 1.26.0+** (`go tool viva` подключён через `go.mod`)
- **Linux:** `libxcb1`, `libxcb-cursor0`, `libcairo2`, `libpango-1.0-0`, `libpangocairo-1.0-0`, `libfontconfig1`, `libvulkan1` (или `mesa-vulkan-drivers`)
- **macOS:** Xcode Command Line Tools (`cgo` + Cocoa/Metal)
- **Android APK (опционально):** JDK 17, Android SDK 35, Android NDK 27+
- **Веб-сайт (опционально):** Node.js 22+

### Основные команды

```bash
# Клонировать репозиторий
git clone https://github.com/jusix08062004/VivaZipline.git
cd VivaZipline

# Запуск приложения в режиме разработки с hot-reload
go tool viva dev .

# Проверка форматирования, анализаторы и прогон тестов
gofmt -l .
go vet ./...
go tool viva vet
go test -count=1 ./...

# Сборка релизного бинарника в build/ и архивов расширений в build/extensions/
go tool viva build
go run tools/build_extensions.go

# Сборка статического веб-сайта в web/dist/
npm --prefix web ci
npm --prefix web run build
```

## Командная строка (CLI)

```bash
# Открыть диалог добавления загрузки с указанной ссылкой
VivaZipline https://example.com/archive.zip

# Фоновое добавление и мгновенный старт в указанную папку
VivaZipline --silent --start -o ~/Downloads/ISO https://example.com/image.iso

# Добавление в очередь "Night" и управление очередями
VivaZipline -q Night --silent https://example.com/pack1.zip
VivaZipline --start-queue Night
VivaZipline --stop-queue Night

# Импорт/экспорт списка загрузок, запуск свёрнутым в трей и версия
VivaZipline --import links.txt
VivaZipline --export backup.json
VivaZipline --nowindow
VivaZipline --version
```

## Структура проекта

<details>
<summary>Показать структуру репозитория</summary>

```text
.
├── .github/workflows/       # CI (Linux/Windows/macOS/Android), релизные артефакты и деплой сайта
├── android/                 # Приложение Android на Jetpack Compose и обёртка Gradle (engine AAR + APK)
├── assets/                  # Иконки (light/dark png/ico/icns/svg), логотип и шрифты (Inter, Manrope, IBM Plex Sans)
├── docs/assets/             # SVG-логотип README, скриншот и демонстрационный GIF
├── extension/               # Исходники расширений (Chrome/Edge MV3 и Firefox WebExtension)
├── internal/
│   ├── bencode/             # Парсер и кодировщик .torrent
│   ├── branding/            # Общие темы оформления, регистрация шрифтов и векторные иконки
│   ├── bridge/              # Native Messaging и защищённый локальный HTTP-мост для браузеров
│   ├── engine/              # Ядро VivaZipline: многопоточные загрузки, BitTorrent, HLS/DASH, очереди, MOTW, обновления
│   ├── filename/            # Разбор Content-Disposition (RFC 6266) и санитизация имён файлов
│   ├── httpauth/            # HTTP Basic/Digest аутентификация (RFC 7616 / 2617)
│   ├── mediahead/           # Анализ контейнеров и дорожек MP4/WebM/HLS
│   ├── pac/                 # Интерпретатор Proxy Auto-Config (PAC)
│   ├── psl/                 # Public Suffix List для безопасной области cookie
│   ├── qr/ & quickxor/      # Генерация QR-кодов и проверка OneDrive QuickXorHash
│   ├── sitemap/             # Парсинг sitemap и списков URL
│   ├── uiapp/               # Нативный GPU-интерфейс Viva, 24 языка, инспектор, трей и настройки
│   ├── unpack/              # Безопасная распаковка архивов (.zip, .tar.gz, .tar.bz2 и др.)
│   └── utp/                 # Чистый Go транспорт uTP (LEDBAT/UDP) для BitTorrent
├── mobile/                  # Go JNI-мост для Android (`core/`, `androidbridge/`)
├── tools/                   # Скрипты упаковки расширений и генерации иконок (`build_extensions.go`, `build_android_icons.go`)
├── web/                     # Сайт проекта на TypeScript + React + Vite + Tailwind CSS
├── main.go                  # Точка входа (CLI, single-instance lock, запуск моста и GUI)
├── main_test.go             # Headless-проверка главного окна приложения
└── viva.toml                # Манифест сборки и упаковки Viva
```

</details>

## Участие и лицензия

Pull request'ы и сообщения об ошибках приветствуются:

1. Сделайте форк и создайте ветку (`git checkout -b feat/my-change`).
2. Проверьте код перед отправкой (`gofmt -l . && go vet ./... && go tool viva vet && go test -count=1 ./...`).
3. Откройте Pull Request с описанием изменений.

Распространяется под лицензией **MIT** — см. [LICENSE](LICENSE).
