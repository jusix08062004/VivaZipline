export type Lang = "en" | "ru";
export type ThemeId = "light" | "dark" | "ocean" | "emerald" | "sunset" | "nord";

export const APP_VERSION = "0.4.16";
export const REPO_URL = "https://github.com/jusix08062004/VivaZipline";
export const RELEASES_URL = `${REPO_URL}/releases`;
export const LATEST_RELEASE_URL = `${REPO_URL}/releases/latest`;
export const ISSUES_URL = `${REPO_URL}/issues`;
export const LICENSE_URL = `${REPO_URL}/blob/main/LICENSE`;
export const VIVA_URL = "https://github.com/vivaui/viva";
export const ZIPLINE_URL = "https://github.com/Oshan96/Zipline";

export const THEMES: { id: ThemeId; dark: boolean; en: string; ru: string; swatch: string }[] = [
  { id: "light", dark: false, en: "Light", ru: "Светлая", swatch: "#0284c7" },
  { id: "dark", dark: true, en: "Dark", ru: "Тёмная", swatch: "#38bdf8" },
  { id: "ocean", dark: false, en: "Ocean", ru: "Ocean", swatch: "#0369a1" },
  { id: "emerald", dark: true, en: "Emerald", ru: "Emerald", swatch: "#10b981" },
  { id: "sunset", dark: true, en: "Sunset", ru: "Sunset", swatch: "#f97316" },
  { id: "nord", dark: true, en: "Nord", ru: "Nord", swatch: "#88c0d0" },
];

export interface FeatureItem {
  badge: string;
  title: string;
  body: string;
}

export interface PlatformGuide {
  id: string;
  tab: string;
  title: string;
  subtitle: string;
  assets: { file: string; desc: string }[];
  command: string;
  assetUrl: string;
  cta: string;
}

export interface CLIItem {
  title: string;
  command: string;
}

export interface ModuleItem {
  pkg: string;
  role: string;
}

export const COPY = {
  en: {
    navOverview: "Overview",
    navDemo: "Live Demo",
    navFeatures: "Features",
    navInstall: "Install",
    navDocs: "CLI & Docs",
    releases: "Releases",
    heroBadge: `Pure Go • Viva GPU v0.6.12 • Zero WebView / Electron • v${APP_VERSION}`,
    heroTitle: "Native multi-threaded download manager rendered on the GPU",
    heroSubtitle:
      "VivaZipline pairs a pure-Go segmented download engine (HTTP/HTTPS, FTP/FTPS, BitTorrent/uTP, HLS/DASH) with a lightweight Viva native interface — ~18 MB on disk, zero Chromium overhead.",
    heroCta: `Download v${APP_VERSION}`,
    heroGithub: "View on GitHub",
    heroDemoBtn: "Interactive Preview",
    heroQuickCmd: `git clone ${REPO_URL}.git`,
    copy: "Copy",
    copied: "Copied to clipboard",
    platformsStrip:
      "Windows 10/11 • macOS 12+ (Apple Silicon & Intel) • Linux (.deb / .rpm / .tar.gz) • Android 7+ (Split APK) • Chrome / Edge / Firefox",
    demoTitle: "Interactive workspace preview",
    demoSubtitle:
      "Try category filters, simulated multi-connection acceleration, live segment inspection, speed graph, and all 6 native VivaZipline color themes.",
    demoAdd: "Add Demo",
    demoPauseAll: "Pause All",
    demoResumeAll: "Resume All",
    demoFilter: "Filter downloads...",
    demoCats: ["All", "Downloading", "Completed", "Torrents", "Video"],
    demoTabs: ["Segments", "Speed Chart", "Engine"],
    demoTheme: "Theme",
    demoRunning: "Downloading",
    demoPaused: "Paused",
    demoCompleted: "Completed",
    demoDone: "Done",
    demoAddedToast: "Added simulated download",
    featuresTitle: "Architecture & core capabilities",
    featuresSubtitle:
      "Built cleanly in modular Go packages across desktop, browser extensions, and Android.",
    installTitle: "Download & installation",
    installSubtitle:
      "Prebuilt installers, packages, split Android APKs, and browser extensions published automatically on GitHub Releases with SHA-256 checksums.",
    openReleases: "All Releases",
    cliTitle: "CLI automation & queues",
    cliSubtitle:
      "Trigger silent background downloads, schedule named queues, or control running instances.",
    modulesTitle: "Repository structure",
    modulesSubtitle: "Clean separation across protocols, engine, native GPU UI, mobile, and web.",
    footerTagline: `VivaZipline Download Manager • v${APP_VERSION}`,
    footerBuilt: "Static TypeScript + React site • Built for instant loading on GitHub Pages",
    license: "MIT License",
    issues: "Issues",
  },
  ru: {
    navOverview: "Обзор",
    navDemo: "Живое демо",
    navFeatures: "Возможности",
    navInstall: "Установка",
    navDocs: "CLI и код",
    releases: "Релизы",
    heroBadge: `Pure Go • Viva GPU v0.6.12 • Zero WebView / Electron • v${APP_VERSION}`,
    heroTitle: "Нативный многопоточный менеджер загрузок на GPU",
    heroSubtitle:
      "VivaZipline объединяет чистый многопоточный движок на Go (HTTP/HTTPS, FTP/FTPS, BitTorrent/uTP, HLS/DASH) и лёгкий нативный интерфейс Viva без WebView, браузерных обёрток и лишнего веса (~18 МБ).",
    heroCta: `Скачать v${APP_VERSION}`,
    heroGithub: "Открыть GitHub",
    heroDemoBtn: "Живое превью",
    heroQuickCmd: `git clone ${REPO_URL}.git`,
    copy: "Копировать",
    copied: "Скопировано в буфер обмена",
    platformsStrip:
      "Windows 10/11 • macOS 12+ (Apple Silicon & Intel) • Linux (.deb / .rpm / .tar.gz) • Android 7+ (Split APK) • Chrome / Edge / Firefox",
    demoTitle: "Интерактивное превью рабочего пространства",
    demoSubtitle:
      "Переключайте категории, паузу и возобновление потоков, инспектор сегментов, график скорости и все 6 нативных тем VivaZipline.",
    demoAdd: "Демо-ссылка",
    demoPauseAll: "Пауза всем",
    demoResumeAll: "Возобновить",
    demoFilter: "Фильтр загрузок...",
    demoCats: ["Все", "Загрузка", "Готовые", "Торренты", "Видео"],
    demoTabs: ["Сегменты", "График скорости", "Движок"],
    demoTheme: "Тема",
    demoRunning: "Скачивание",
    demoPaused: "Пауза",
    demoCompleted: "Готово",
    demoDone: "Завершено",
    demoAddedToast: "Добавлена демо-загрузка",
    featuresTitle: "Архитектура и ключевые возможности",
    featuresSubtitle:
      "Продуманная экосистема для быстрых загрузок на ПК, в браузерах и на Android.",
    installTitle: "Скачать и установить",
    installSubtitle:
      "Готовые установщики, пакеты, Android APK по архитектурам и расширения браузеров в GitHub Releases с проверкой SHA-256.",
    openReleases: "Все релизы",
    cliTitle: "Примеры CLI и очередей",
    cliSubtitle:
      "Запуск фоновых загрузок, очередей по расписанию и интеграция со скриптами.",
    modulesTitle: "Модульная структура репозитория",
    modulesSubtitle: "Чёткое разделение сетевого ядра, протоколов, GPU-интерфейса и Android.",
    footerTagline: `VivaZipline Download Manager • v${APP_VERSION}`,
    footerBuilt: "Быстрый статический сайт (TypeScript + React + Vite) на GitHub Pages",
    license: "Лицензия MIT",
    issues: "Баги и идеи",
  },
} as const;

export function getFeatures(lang: Lang): FeatureItem[] {
  if (lang === "ru") {
    return [
      {
        badge: "HTTP(S) / FTP(S)",
        title: "Многопоточное ускорение",
        body: "Динамическое разбиение до 32 потоков с докачкой, RFC 6266 Content-Disposition, HTTP Basic/Digest, PAC-прокси и очисткой Zone.Identifier на Windows.",
      },
      {
        badge: "BitTorrent + uTP",
        title: "Торренты на чистом Go",
        body: "Собственный bencode-парсер .torrent, поддержка magnet-ссылок, DHT/PEX/трекеров и транспортного протокола uTP (LEDBAT/UDP) в internal/utp.",
      },
      {
        badge: "HLS / DASH",
        title: "Анализ видеопотоков",
        body: "Разбор мастер-плейлистов .m3u8 и MPD-манифестов с выбором разрешения, битрейта и автоматической сборкой видеосегментов.",
      },
      {
        badge: "Chrome • Edge • Firefox",
        title: "Перехват из браузера",
        body: "Нативный Native Messaging + локальный аутентифицированный HTTP-мост с выбором автостарта или окна подтверждения.",
      },
      {
        badge: "Android • Compose",
        title: "Liquid Glass APK",
        body: "Клиент Jetpack Compose со встроенным WebView-перехватчиком (Cookie, Referer, User-Agent), 24 языками (RTL) и сборками arm64-v8a / armeabi-v7a / x86_64 / universal.",
      },
      {
        badge: "Viva GPU UI",
        title: "6 тем и 24 языка",
        body: "Прямой рендеринг на Direct3D 11, Vulkan и Metal, встроенные шрифты Inter, Manrope и IBM Plex Sans и автообновление с проверкой SHA-256.",
      },
    ];
  }
  return [
    {
      badge: "HTTP(S) / FTP(S)",
      title: "Segmented Acceleration",
      body: "Dynamic range splitting up to 32 connections, resume support, RFC 6266 filenames, Basic/Digest auth, PAC proxy, and Windows MOTW cleanup.",
    },
    {
      badge: "BitTorrent + uTP",
      title: "Pure-Go Torrents",
      body: "Native bencode .torrent codec, magnet: links, DHT/PEX/trackers, and LEDBAT/UDP congestion control in internal/utp.",
    },
    {
      badge: "HLS / DASH",
      title: "Stream Probing",
      body: "Probes master .m3u8 and DASH manifests to select quality/bitrate variants and assemble video segments cleanly.",
    },
    {
      badge: "Chrome • Edge • Firefox",
      title: "Browser Extensions",
      body: "MV3 & Firefox extensions using Native Messaging and authenticated local HTTP bridge with configurable instant download start.",
    },
    {
      badge: "Android • Compose",
      title: "Liquid Glass APK",
      body: "Jetpack Compose Android companion with built-in WebView download capture (Cookie, Referer, User-Agent) and split ABIs + universal APK.",
    },
    {
      badge: "Viva GPU UI",
      title: "6 Themes & 24 Languages",
      body: "Direct GPU rendering via D3D11, Vulkan & Metal, bundled Inter / Manrope / IBM Plex Sans fonts, RTL layouts, and SHA-256 auto-updater.",
    },
  ];
}

export function getPlatformGuides(lang: Lang): PlatformGuide[] {
  const v = APP_VERSION;
  const dl = `${RELEASES_URL}/download/v${v}`;
  if (lang === "ru") {
    return [
      {
        id: "windows",
        tab: "Windows",
        title: "Windows (x64) — Установщик и Portable",
        subtitle: "Очистка Mark of the Web, системный трей, автозагрузка и мост браузерных расширений.",
        assets: [
          { file: `VivaZipline-${v}-windows-amd64-setup.exe`, desc: "NSIS-установщик" },
          { file: `VivaZipline-${v}-windows-amd64.zip`, desc: "Портативный архив (все данные локально)" },
        ],
        command: `Invoke-WebRequest '${dl}/VivaZipline-${v}-windows-amd64-setup.exe' -OutFile VivaZipline-setup.exe`,
        assetUrl: `${dl}/VivaZipline-${v}-windows-amd64-setup.exe`,
        cta: "Скачать setup.exe",
      },
      {
        id: "macos",
        tab: "macOS",
        title: "macOS 12+ — Apple Silicon, Intel и Universal",
        subtitle: "Нативный рендеринг Metal, .dmg образы и готовые .zip бандлы.",
        assets: [
          { file: `VivaZipline-${v}-darwin-arm64.dmg`, desc: "Apple Silicon (M1–M4)" },
          { file: `VivaZipline-${v}-darwin-amd64.dmg`, desc: "Intel Mac" },
          { file: `VivaZipline-${v}-darwin-universal.zip`, desc: "Универсальный .app" },
        ],
        command: `curl -fLO '${dl}/VivaZipline-${v}-darwin-arm64.dmg' && open VivaZipline-${v}-darwin-arm64.dmg`,
        assetUrl: `${dl}/VivaZipline-${v}-darwin-arm64.dmg`,
        cta: "Скачать macOS arm64.dmg",
      },
      {
        id: "linux",
        tab: "Linux",
        title: "Linux (x86_64) — .deb, .rpm и .tar.gz",
        subtitle: "Vulkan + Cairo/Pango, пакеты для Debian/Ubuntu, Fedora/RHEL и общий архив.",
        assets: [
          { file: `vivazipline_${v}_amd64.deb`, desc: "Debian / Ubuntu" },
          { file: `vivazipline-${v}-1.x86_64.rpm`, desc: "Fedora / RHEL / openSUSE" },
          { file: `VivaZipline-${v}-linux-amd64.tar.gz`, desc: "Архив со скриптом установки" },
        ],
        command: `curl -fLO '${dl}/vivazipline_${v}_amd64.deb' && sudo apt install ./vivazipline_${v}_amd64.deb`,
        assetUrl: `${dl}/vivazipline_${v}_amd64.deb`,
        cta: "Скачать .deb",
      },
      {
        id: "android",
        tab: "Android",
        title: "Android 7+ — Split APK, Universal и AAR",
        subtitle: "Liquid Glass UI, встроенный WebView-перехватчик, постоянная релизная подпись v1/v2/v3.",
        assets: [
          { file: `VivaZipline-${v}-android-arm64-v8a.apk`, desc: "Современные телефоны (64-bit ARM)" },
          { file: `VivaZipline-${v}-android-armeabi-v7a.apk`, desc: "32-bit ARM устройства" },
          { file: `VivaZipline-${v}-android-x86_64.apk`, desc: "Эмуляторы и x86_64" },
          { file: `VivaZipline-${v}-android-universal.apk`, desc: "Универсальный APK" },
        ],
        command: `curl -fLO '${dl}/VivaZipline-${v}-android-arm64-v8a.apk' && adb install -r VivaZipline-${v}-android-arm64-v8a.apk`,
        assetUrl: `${dl}/VivaZipline-${v}-android-arm64-v8a.apk`,
        cta: "Скачать arm64-v8a.apk",
      },
      {
        id: "browsers",
        tab: "Браузеры",
        title: "Расширения Chrome, Edge и Firefox",
        subtitle: "Отправка ссылок, перехват загрузок и настраиваемый автозапуск в VivaZipline.",
        assets: [
          { file: "vivazipline-chrome.zip", desc: "Google Chrome (Manifest V3)" },
          { file: "vivazipline-edge.zip", desc: "Microsoft Edge (Manifest V3)" },
          { file: "vivazipline-firefox.xpi", desc: "Mozilla Firefox" },
        ],
        command: "go run tools/build_extensions.go",
        assetUrl: `${dl}/vivazipline-chrome.zip`,
        cta: "Скачать Chrome Zip",
      },
      {
        id: "source",
        tab: "Из исходников",
        title: "Сборка на Go 1.26 + Viva v0.6.12",
        subtitle: "Тесты, веттинг, нативный бинарник и сборка веб-сайта.",
        assets: [
          { file: "go tool viva vet && go test -count=1 ./...", desc: "Полный прогон проверок" },
          { file: "go tool viva build", desc: "Десктопный релиз в build/" },
          { file: "cd web && npm install && npm run build", desc: "Статический сайт в web/dist/" },
        ],
        command: `git clone ${REPO_URL}.git && cd VivaZipline && go test -count=1 ./... && go tool viva build`,
        assetUrl: REPO_URL,
        cta: "Открыть GitHub",
      },
    ];
  }

  return [
    {
      id: "windows",
      tab: "Windows",
      title: "Windows (x64) — Installer & Portable",
      subtitle: "Mark of the Web cleanup, system tray, autostart toggle, and native browser bridge.",
      assets: [
        { file: `VivaZipline-${v}-windows-amd64-setup.exe`, desc: "NSIS installer" },
        { file: `VivaZipline-${v}-windows-amd64.zip`, desc: "Self-contained portable zip" },
      ],
      command: `Invoke-WebRequest '${dl}/VivaZipline-${v}-windows-amd64-setup.exe' -OutFile VivaZipline-setup.exe`,
      assetUrl: `${dl}/VivaZipline-${v}-windows-amd64-setup.exe`,
      cta: "Download setup.exe",
    },
    {
      id: "macos",
      tab: "macOS",
      title: "macOS 12+ — Apple Silicon, Intel & Universal",
      subtitle: "Native Metal rendering, disk images (.dmg), and universal .app bundles.",
      assets: [
        { file: `VivaZipline-${v}-darwin-arm64.dmg`, desc: "Apple Silicon (M1–M4)" },
        { file: `VivaZipline-${v}-darwin-amd64.dmg`, desc: "Intel Macs" },
        { file: `VivaZipline-${v}-darwin-universal.zip`, desc: "Universal .app bundle" },
      ],
      command: `curl -fLO '${dl}/VivaZipline-${v}-darwin-arm64.dmg' && open VivaZipline-${v}-darwin-arm64.dmg`,
      assetUrl: `${dl}/VivaZipline-${v}-darwin-arm64.dmg`,
      cta: "Download arm64.dmg",
    },
    {
      id: "linux",
      tab: "Linux",
      title: "Linux (x86_64) — .deb, .rpm & .tar.gz",
      subtitle: "Vulkan + Cairo/Pango backend with native X11 packaging.",
      assets: [
        { file: `vivazipline_${v}_amd64.deb`, desc: "Debian / Ubuntu" },
        { file: `vivazipline-${v}-1.x86_64.rpm`, desc: "Fedora / RHEL / openSUSE" },
        { file: `VivaZipline-${v}-linux-amd64.tar.gz`, desc: "Tarball with install script" },
      ],
      command: `curl -fLO '${dl}/vivazipline_${v}_amd64.deb' && sudo apt install ./vivazipline_${v}_amd64.deb`,
      assetUrl: `${dl}/vivazipline_${v}_amd64.deb`,
      cta: "Download .deb",
    },
    {
      id: "android",
      tab: "Android",
      title: "Android 7+ — Split APKs, Universal & AAR",
      subtitle: "Liquid Glass Compose UI, WebView download interceptor, persistent v1/v2/v3 release signature.",
      assets: [
        { file: `VivaZipline-${v}-android-arm64-v8a.apk`, desc: "Modern 64-bit ARM devices" },
        { file: `VivaZipline-${v}-android-armeabi-v7a.apk`, desc: "32-bit ARM devices" },
        { file: `VivaZipline-${v}-android-x86_64.apk`, desc: "Emulators & Android x86_64" },
        { file: `VivaZipline-${v}-android-universal.apk`, desc: "Universal multi-ABI APK" },
      ],
      command: `curl -fLO '${dl}/VivaZipline-${v}-android-arm64-v8a.apk' && adb install -r VivaZipline-${v}-android-arm64-v8a.apk`,
      assetUrl: `${dl}/VivaZipline-${v}-android-arm64-v8a.apk`,
      cta: "Download arm64-v8a.apk",
    },
    {
      id: "browsers",
      tab: "Browsers",
      title: "Chrome, Edge & Firefox Extensions",
      subtitle: "Capture downloads from your browser with optional instant auto-start.",
      assets: [
        { file: "vivazipline-chrome.zip", desc: "Google Chrome (Manifest V3)" },
        { file: "vivazipline-edge.zip", desc: "Microsoft Edge (Manifest V3)" },
        { file: "vivazipline-firefox.xpi", desc: "Mozilla Firefox" },
      ],
      command: "go run tools/build_extensions.go",
      assetUrl: `${dl}/vivazipline-chrome.zip`,
      cta: "Download Chrome Zip",
    },
    {
      id: "source",
      tab: "From Source",
      title: "Build from Go 1.26 + Viva v0.6.12",
      subtitle: "Run vet/tests, compile native desktop binary, or build static website.",
      assets: [
        { file: "go tool viva vet && go test -count=1 ./...", desc: "Verify and run tests" },
        { file: "go tool viva build", desc: "Build release binary into build/" },
        { file: "cd web && npm install && npm run build", desc: "Build static site into web/dist/" },
      ],
      command: `git clone ${REPO_URL}.git && cd VivaZipline && go test -count=1 ./... && go tool viva build`,
      assetUrl: REPO_URL,
      cta: "Open Repository",
    },
  ];
}

export function getCLIExamples(lang: Lang): CLIItem[] {
  if (lang === "ru") {
    return [
      { title: "Добавить ссылку через диалоговое окно", command: "VivaZipline https://example.com/archive.zip" },
      { title: "Тихая загрузка без окна в нужную папку", command: "VivaZipline --silent --start -o ~/Downloads/ISO https://example.com/image.iso" },
      { title: "Очередь Night и её запуск", command: "VivaZipline -q Night --silent https://example.com/pack.zip && VivaZipline --start-queue Night" },
      { title: "Свернуть в системный трей и показать версию", command: "VivaZipline --nowindow && VivaZipline --version" },
    ];
  }
  return [
    { title: "Add URL with interactive dialog", command: "VivaZipline https://example.com/archive.zip" },
    { title: "Silent background download into custom directory", command: "VivaZipline --silent --start -o ~/Downloads/ISO https://example.com/image.iso" },
    { title: "Enqueue and trigger Night queue", command: "VivaZipline -q Night --silent https://example.com/pack.zip && VivaZipline --start-queue Night" },
    { title: "Start in system tray & print version", command: "VivaZipline --nowindow && VivaZipline --version" },
  ];
}

export function getModules(lang: Lang): ModuleItem[] {
  if (lang === "ru") {
    return [
      { pkg: "internal/engine", role: "Многопоточные HTTP/FTP/HLS/Torrent загрузки, очереди, автообновление SHA-256 и MOTW" },
      { pkg: "internal/bencode & utp", role: "Парсер .torrent метаданных и транспорт uTP (LEDBAT/UDP) для BitTorrent" },
      { pkg: "internal/bridge", role: "Native Messaging и защищённый локальный HTTP-мост для Chrome / Edge / Firefox" },
      { pkg: "internal/branding", role: "Общие палитры 6 тем, векторные иконки, растровый логотип и встроенные шрифты" },
      { pkg: "internal/uiapp", role: "Десктопный нативный GPU UI (Viva v0.6.12), инспектор, 24 языка и системный трей" },
      { pkg: "mobile/core & android", role: "C-shared Go-ядро (.so/.aar) и Jetpack Compose Android-клиент Liquid Glass" },
      { pkg: "web/", role: "Быстрый статический сайт на TypeScript + React + Vite для GitHub Pages" },
    ];
  }
  return [
    { pkg: "internal/engine", role: "Multi-connection HTTP/FTP/HLS/Torrent engine, queues, SHA-256 updater & MOTW" },
    { pkg: "internal/bencode & utp", role: "Pure-Go .torrent metadata codec and LEDBAT/UDP transport for BitTorrent" },
    { pkg: "internal/bridge", role: "Native Messaging host and authenticated local HTTP bridge for browser extensions" },
    { pkg: "internal/branding", role: "Shared 6-theme palettes, vector icons, logo bitmaps, and bundled TTF fonts" },
    { pkg: "internal/uiapp", role: "Native desktop Viva GPU UI, speed inspector, 24 languages, and system tray" },
    { pkg: "mobile/core & android", role: "C-shared Go core (.so/.aar) + Android Jetpack Compose Liquid Glass client" },
    { pkg: "web/", role: "Fast static TypeScript + React + Vite landing & docs site for GitHub Pages" },
  ];
}
