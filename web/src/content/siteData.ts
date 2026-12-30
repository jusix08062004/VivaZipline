export type Lang = "en" | "ru";
export type RouteName = "home" | "docs" | "download" | "changelog" | "compare";

export const APP_VERSION = "0.4.31";
export const REPO_URL = "https://github.com/jusix08062004/VivaZipline";
export const RELEASES_URL = `${REPO_URL}/releases`;
export const LATEST_RELEASE_URL = `${REPO_URL}/releases/latest`;
export const LICENSE_URL = `${REPO_URL}/blob/main/LICENSE`;
export const VIVA_URL = "https://github.com/vivaui/viva";
export const ZIPLINE_URL = "https://github.com/Oshan96/Zipline";

export const NAV_COPY: Record<
  Lang,
  {
    docs: string;
    download: string;
    changelog: string;
    compare: string;
    github: string;
    theme: string;
  }
> = {
  en: {
    docs: "Documentation",
    download: "Download",
    changelog: "Changelog",
    compare: "Compare",
    github: "GitHub",
    theme: "Toggle theme",
  },
  ru: {
    docs: "Документация",
    download: "Скачать",
    changelog: "История версий",
    compare: "Сравнение",
    github: "GitHub",
    theme: "Сменить тему",
  },
};

export interface LandingData {
  badge: string;
  title: string;
  subtitle: string;
  start: string;
  install: string;
  showcase: { title: string; body: string }[];
  featuresTitle: string;
  features: {
    icon: "zap" | "layers" | "film" | "globe" | "smartphone" | "shield";
    title: string;
    body: string;
  }[];
  screensTitle: string;
  screens: {
    kind: "workspace" | "inspector" | "extensions";
    title: string;
    body: string;
  }[];
  aboutTitle: string;
  about: string;
  faqTitle: string;
  faq: { q: string; a: string }[];
  footer: {
    copyright: string;
    platforms: string;
    license: string;
  };
}

export const LANDING_DATA: Record<Lang, LandingData> = {
  en: {
    badge: `Pure Go • Viva GPU v0.7.1 • Free & Open Source • v${APP_VERSION}`,
    title: "Your fast, native download workspace.",
    subtitle:
      "Multi-connection HTTP(S) & FTP(S) acceleration, BitTorrent over uTP, HLS/DASH probing, browser extensions and Android — rendered straight on your GPU with zero WebView or Electron overhead.",
    start: "Get started",
    install: `Download v${APP_VERSION}`,
    showcase: [
      {
        title: "Light & Dark modes, and six native themes",
        body: "Circular reveal theme switching across Light, Dark, Ocean, Emerald, Sunset and Nord with adaptive app and tray icons.",
      },
      {
        title: "Real-time Speed Chart & Segment Inspector",
        body: "Track individual HTTP range chunks up to 32 threads, inspect connection logs and detach the inspector into its own window.",
      },
      {
        title: "Pure-Go BitTorrent, Magnet & uTP Engine",
        body: "Parse .torrent files by drag-and-drop or magnet links with native DHT, PEX, trackers and LEDBAT/UDP congestion control.",
      },
      {
        title: "Browser Extensions & Android App",
        body: "Capture links with cookies from Chrome, Edge and Firefox, or use the Jetpack Compose Android client with split ABI APKs.",
      },
    ],
    featuresTitle: "Everything you need for high-speed downloads",
    features: [
      {
        icon: "zap",
        title: "Multi-Connection HTTP & FTP",
        body: "Splits downloads dynamically up to 32 concurrent threads with resume support, RFC 6266 filenames, Basic/Digest auth and PAC proxy routing.",
      },
      {
        icon: "layers",
        title: "BitTorrent & uTP Transport",
        body: "Built-in pure-Go bencode codec and internal/utp LEDBAT transport handle .torrent and magnet: downloads without external libraries.",
      },
      {
        icon: "film",
        title: "HLS & DASH Video Probing",
        body: "Inspect .m3u8 master playlists and DASH manifests to pick resolution and bitrate variants before starting segmented capture.",
      },
      {
        icon: "globe",
        title: "Chrome, Edge & Firefox Bridge",
        body: "Native Messaging and authenticated local HTTP bridge forward browser cookies and referers with optional one-click instant start.",
      },
      {
        icon: "smartphone",
        title: "Android Companion Client",
        body: "Jetpack Compose client with external browser Share/Intent capture, 24 languages (including RTL), and signed arm64-v8a / armeabi-v7a / x86_64 / universal APKs.",
      },
      {
        icon: "shield",
        title: "Private, Compact & Verified",
        body: "Around 18 MB on disk with zero telemetry, Windows Mark of the Web cleanup, system keychain secrets and SHA-256 verified updates.",
      },
    ],
    screensTitle: "Built for clarity across every workflow",
    screens: [
      {
        kind: "workspace",
        title: "Focused download list, queues & instant search",
        body: "Organize downloads by status, queues, torrents or video streams. Drop .torrent or .txt/.url lists directly onto the window to start immediately.",
      },
      {
        kind: "inspector",
        title: "Live segment bars, throughput curve & connection logs",
        body: "Watch every segment chunk advance in real time with accurate ETA calculations and per-host HTTP/TLS logs.",
      },
      {
        kind: "extensions",
        title: "Seamless capture across Desktop browsers & Android",
        body: "Turn on instant download or ask-before-starting inside the Chrome/Edge/Firefox popup, or forward links straight from your Android browser via Share or clipboard.",
      },
    ],
    aboutTitle: "What is VivaZipline?",
    about:
      "VivaZipline is a free, open-source MIT-licensed download manager built in Go with Viva, a native GPU UI toolkit that draws directly via Direct3D 11, Vulkan and Metal without bundling Chromium, WebView or Electron. It pairs the multi-threaded VivaZipline download core with a ~18 MB desktop client supporting HTTP/HTTPS, FTP/FTPS, BitTorrent/uTP and HLS/DASH streams across Windows, macOS and Linux, plus native Manifest V3 / Firefox browser extensions and a Jetpack Compose Android app localized into 24 languages.",
    faqTitle: "Frequently asked questions",
    faq: [
      {
        q: "Why does VivaZipline avoid Electron and WebView?",
        a: "Shipping Chromium just to render a download list adds hundreds of megabytes and background RAM usage. Viva renders directly on the OS GPU pipeline, keeping the release binary ~18 MB and startup near-instant.",
      },
      {
        q: "What protocols and formats are supported?",
        a: "HTTP/HTTPS, FTP/FTPS, BitTorrent (.torrent & magnet: over TCP/uTP), and adaptive HLS (.m3u8) / DASH (.mpd) video streams.",
      },
      {
        q: "How does browser extension integration work?",
        a: "The Chrome, Edge and Firefox extensions pair via Native Messaging and a local authenticated HTTP bridge, forwarding cookies and user-agent headers with an option to auto-start or prompt.",
      },
      {
        q: "Does VivaZipline collect telemetry or phone home?",
        a: "No. Zero analytics or tracking. Network connections go only to your download sources and optional GitHub Releases update checks.",
      },
    ],
    footer: {
      copyright: `© ${new Date().getFullYear()} VivaZipline`,
      platforms: "Windows · macOS · Linux · Android",
      license: "MIT License",
    },
  },
  ru: {
    badge: `Pure Go • Viva GPU v0.7.1 • Открытый код MIT • v${APP_VERSION}`,
    title: "Быстрый нативный менеджер загрузок на GPU.",
    subtitle:
      "Многопоточное ускорение HTTP(S) и FTP(S), BitTorrent через uTP, захват HLS/DASH-потоков, расширения для браузеров и Android — без WebView и Electron.",
    start: "Быстрый старт",
    install: `Скачать v${APP_VERSION}`,
    showcase: [
      {
        title: "Светлая, тёмная и ещё 4 нативные темы",
        body: "Плавное переключение тем Light, Dark, Ocean, Emerald, Sunset и Nord со сменой иконки окна и системного трея.",
      },
      {
        title: "График скорости и инспектор сегментов",
        body: "Наглядная полоса потоков (до 32 сегментов), расчёт ETA, логи подключений и отдельное окно инспектора.",
      },
      {
        title: "Торренты и uTP на чистом Go",
        body: "Перетаскивание .torrent файлов и magnet-ссылок с поддержкой DHT, PEX, трекеров и транспорта LEDBAT/UDP.",
      },
      {
        title: "Расширения браузеров и Android-клиент",
        body: "Перехват загрузок с Cookie/Referer из Chrome, Edge и Firefox, а также мобильный клиент с перехватом из внешнего браузера и split-APK.",
      },
    ],
    featuresTitle: "Всё необходимое для быстрой и надёжной загрузки",
    features: [
      {
        icon: "zap",
        title: "Многопоточные HTTP и FTP",
        body: "Разбиение файла до 32 потоков с докачкой, разбором RFC 6266 Content-Disposition, Basic/Digest аутентификацией и PAC-прокси.",
      },
      {
        icon: "layers",
        title: "BitTorrent и uTP на чистом Go",
        body: "Встроенный bencode-парсер и транспорт LEDBAT/UDP обрабатывают .torrent и magnet: без сторонних C-библиотек.",
      },
      {
        icon: "film",
        title: "Анализ видеопотоков HLS / DASH",
        body: "Разбор мастер-плейлистов .m3u8 и MPD с выбором качества/разрешения и сборкой видеосегментов.",
      },
      {
        icon: "globe",
        title: "Мост для Chrome, Edge и Firefox",
        body: "Native Messaging и защищённый локальный HTTP-мост с опцией мгновенного старта загрузки прямо из браузера.",
      },
      {
        icon: "smartphone",
        title: "Клиент для Android",
        body: "Клиент Jetpack Compose с приёмом ссылок из внешнего браузера («Поделиться»), 24 языками (RTL) и отдельными подписанными APK под все ABI.",
      },
      {
        icon: "shield",
        title: "Компактность и безопасность",
        body: "Бинарник ~18 МБ без телеметрии, очистка Zone.Identifier на Windows, системное хранилище ключей и автообновление SHA-256.",
      },
    ],
    screensTitle: "Продуманная эргономика в каждой детали",
    screens: [
      {
        kind: "workspace",
        title: "Удобный список загрузок, очереди и перетаскивание",
        body: "Фильтрация по статусам, очередям, торрентам и видео. Перетаскивайте .torrent и списки .txt/.url прямо в окно.",
      },
      {
        kind: "inspector",
        title: "Детальная статистика сегментов, график скорости и логи",
        body: "Отслеживайте каждый поток в реальном времени с точным расчётом оставшегося времени и логами HTTP/TLS.",
      },
      {
        kind: "extensions",
        title: "Единый перехват ссылок на ПК и Android",
        body: "Включайте автозапуск загрузки в расширении Chrome/Edge/Firefox или отправляйте ссылки из внешнего браузера на Android через «Поделиться» и буфер обмена.",
      },
    ],
    aboutTitle: "Что такое VivaZipline?",
    about:
      "VivaZipline — свободный менеджер загрузок под лицензией MIT, написанный на Go с интерфейсом на Viva (прямой рендеринг через Direct3D 11, Vulkan и Metal без Electron и Chromium). Приложение весит около 18 МБ, поддерживает HTTP/HTTPS, FTP/FTPS, BitTorrent/uTP и видеопотоки HLS/DASH на Windows, macOS и Linux, включает расширения для Chrome, Edge и Firefox, а также Android-версию с полной локализацией на 24 языка.",
    faqTitle: "Частые вопросы",
    faq: [
      {
        q: "Почему без Electron и WebView?",
        a: "Встроенный Chromium для окна загрузок расходует сотни мегабайт диска и ОЗУ. Viva рисует интерфейс напрямую через GPU ОС — бинарник занимает ~18 МБ и открывается мгновенно.",
      },
      {
        q: "Какие протоколы поддерживаются?",
        a: "HTTP/HTTPS, FTP/FTPS, BitTorrent (.torrent и magnet: через TCP/uTP), а также потоковое видео HLS (.m3u8) и DASH (.mpd).",
      },
      {
        q: "Как работает расширение для браузера?",
        a: "Расширение для Chrome, Edge и Firefox соединяется через Native Messaging и локальный мост с токеном, передаёт Cookie и User-Agent и умеет либо спрашивать, либо сразу начинать скачивание.",
      },
      {
        q: "Есть ли телеметрия или скрытая сеть?",
        a: "Нет. Приложение не отправляет аналитику — запросы идут только на источники ваших файлов и по желанию в GitHub Releases при проверке обновлений.",
      },
    ],
    footer: {
      copyright: `© ${new Date().getFullYear()} VivaZipline`,
      platforms: "Windows · macOS · Linux · Android",
      license: "Лицензия MIT",
    },
  },
};

export interface DownloadFileEntry {
  key: string;
  ext: string;
  labelEn: string;
  labelRu: string;
  archEn: string;
  archRu: string;
}

export interface DownloadGroupEntry {
  id: "windows" | "macos" | "linux" | "android" | "extensions";
  titleEn: string;
  titleRu: string;
  files: DownloadFileEntry[];
}

export const DOWNLOAD_GROUPS: DownloadGroupEntry[] = [
  {
    id: "windows",
    titleEn: "Windows",
    titleRu: "Windows",
    files: [
      {
        key: `VivaZipline-${APP_VERSION}-windows-amd64-setup.exe`,
        ext: ".exe",
        labelEn: "Installer",
        labelRu: "Установщик",
        archEn: "x64",
        archRu: "x64",
      },
      {
        key: `VivaZipline-${APP_VERSION}-windows-amd64.zip`,
        ext: ".zip",
        labelEn: "Portable",
        labelRu: "Портативная",
        archEn: "x64",
        archRu: "x64",
      },
    ],
  },
  {
    id: "macos",
    titleEn: "macOS",
    titleRu: "macOS",
    files: [
      {
        key: `VivaZipline-${APP_VERSION}-darwin-arm64.dmg`,
        ext: ".dmg",
        labelEn: "Disk image",
        labelRu: "Образ диска",
        archEn: "Apple silicon",
        archRu: "Apple silicon",
      },
      {
        key: `VivaZipline-${APP_VERSION}-darwin-amd64.dmg`,
        ext: ".dmg",
        labelEn: "Disk image",
        labelRu: "Образ диска",
        archEn: "Intel",
        archRu: "Intel",
      },
      {
        key: `VivaZipline-${APP_VERSION}-darwin-universal.zip`,
        ext: ".zip",
        labelEn: "Universal bundle",
        labelRu: "Универсальный .app",
        archEn: "arm64 + x64",
        archRu: "arm64 + x64",
      },
    ],
  },
  {
    id: "linux",
    titleEn: "Linux",
    titleRu: "Linux",
    files: [
      {
        key: `vivazipline_${APP_VERSION}_amd64.deb`,
        ext: ".deb",
        labelEn: "Debian / Ubuntu",
        labelRu: "Debian / Ubuntu",
        archEn: "x64",
        archRu: "x64",
      },
      {
        key: `vivazipline-${APP_VERSION}-1.x86_64.rpm`,
        ext: ".rpm",
        labelEn: "Fedora / RHEL",
        labelRu: "Fedora / RHEL",
        archEn: "x64",
        archRu: "x64",
      },
      {
        key: `VivaZipline-${APP_VERSION}-linux-amd64.tar.gz`,
        ext: ".tar.gz",
        labelEn: "Archive",
        labelRu: "Архив",
        archEn: "x64",
        archRu: "x64",
      },
    ],
  },
  {
    id: "android",
    titleEn: "Android",
    titleRu: "Android",
    files: [
      {
        key: `VivaZipline-${APP_VERSION}-android-arm64-v8a.apk`,
        ext: ".apk",
        labelEn: "Android package",
        labelRu: "Установщик APK",
        archEn: "arm64-v8a",
        archRu: "arm64-v8a",
      },
      {
        key: `VivaZipline-${APP_VERSION}-android-armeabi-v7a.apk`,
        ext: ".apk",
        labelEn: "Android package",
        labelRu: "Установщик APK",
        archEn: "armeabi-v7a",
        archRu: "armeabi-v7a",
      },
      {
        key: `VivaZipline-${APP_VERSION}-android-x86_64.apk`,
        ext: ".apk",
        labelEn: "Android package",
        labelRu: "Установщик APK",
        archEn: "x86_64",
        archRu: "x86_64",
      },
      {
        key: `VivaZipline-${APP_VERSION}-android-universal.apk`,
        ext: ".apk",
        labelEn: "Universal package",
        labelRu: "Универсальный APK",
        archEn: "All ABIs",
        archRu: "Все ABI",
      },
      {
        key: `vivazipline-engine-${APP_VERSION}.aar`,
        ext: ".aar",
        labelEn: "Android library",
        labelRu: "Библиотека AAR",
        archEn: "JNI core",
        archRu: "JNI-ядро",
      },
    ],
  },
  {
    id: "extensions",
    titleEn: "Browser Extensions",
    titleRu: "Расширения браузеров",
    files: [
      {
        key: "vivazipline-chrome.zip",
        ext: ".zip",
        labelEn: "Google Chrome",
        labelRu: "Google Chrome",
        archEn: "Manifest V3",
        archRu: "Manifest V3",
      },
      {
        key: "vivazipline-edge.zip",
        ext: ".zip",
        labelEn: "Microsoft Edge",
        labelRu: "Microsoft Edge",
        archEn: "Manifest V3",
        archRu: "Manifest V3",
      },
      {
        key: "vivazipline-firefox.xpi",
        ext: ".xpi",
        labelEn: "Mozilla Firefox",
        labelRu: "Mozilla Firefox",
        archEn: "WebExtension",
        archRu: "WebExtension",
      },
    ],
  },
];

export interface ChangelogRelease {
  version: string;
  date: string;
  sections: {
    headingEn: string;
    headingRu: string;
    itemsEn: string[];
    itemsRu: string[];
  }[];
}

export const CHANGELOG_RELEASES: ChangelogRelease[] = [
  {
    version: "v0.4.31",
    date: "2026-12-30",
    sections: [
      {
        headingEn: "Pure SVG Vector Language Flags",
        headingRu: "Векторные SVG-флаги языков",
        itemsEn: [
          "Replaced raster flag PNGs with native vector SVG rendering across Desktop (GPU vector paths compiled from lipis/flag-icons SVGs) and Android (direct SVG rendering from assets).",
        ],
        itemsRu: [
          "Заменены растровые PNG-флаги на чисто векторный рендеринг SVG на ПК (GPU-векторы из SVG lipis/flag-icons) и Android (прямой рендеринг SVG из ассетов).",
        ],
      },
    ],
  },
  {
    version: "v0.4.30",
    date: "2026-12-30",
    sections: [
      {
        headingEn: "Official Flag Icons, Working Command Palette & Android QR Scanner",
        headingRu: "Флаги языков из flag-icons, Палитра команд и QR-сканер для Android",
        itemsEn: [
          "Added crisp 4:3 country flag graphics from lipis/flag-icons across all 24 UI languages on Desktop and Android.",
          "Rebuilt Desktop Command Palette (Ctrl+K) so clicking commands, live search typing, and arrow/Enter selection all work reliably.",
          "Added built-in QR Code Scanner to the Android app (CameraX live scanner with flashlight toggle + gallery image scan) for seamless link transfer.",
        ],
        itemsRu: [
          "Добавлены чёткие флаги 4:3 из репозитория lipis/flag-icons для всех 24 языков на ПК и Android.",
          "Исправлена работа Палитры команд (Ctrl+K) на ПК: мгновенный фокус поиска, фильтрация, клики и управление с клавиатуры.",
          "Добавлен встроенный сканер QR-кода на Android (камера с фонариком и распознавание с фото из галереи).",
        ],
      },
    ],
  },
  {
    version: "v0.4.29",
    date: "2026-12-30",
    sections: [
      {
        headingEn: "Command Palette, Real Language Flags, Torrent Extension Ellipsis & UX Polish",
        headingRu: "Палитра команд, флаги языков, расширения торрентов и доработка UI",
        itemsEn: [
          "Fixed Command Palette (Ctrl+K) rendering, Update dialog button alignment, fixed top block in About with scrollable release history, and sidebar minimum width & button alignment.",
          "Redesigned Site Grabber onboarding, preserved file extensions with middle ellipsis in torrent lists, routed QR codes into the detached Inspector window, and added VivaZipline export file filters.",
          "Added crisp flag graphics for all 24 languages across desktop and Android and fixed the Android language search placeholder.",
        ],
        itemsRu: [
          "Исправлены палитра команд (Ctrl+K), отступы окна обновлений, раздельная прокрутка истории в «О программе», выравнивание кнопок и минимальная ширина сайдбара.",
          "Улучшен Граббер сайтов, добавлено отображение расширений у длинных имён файлов в торрентах, показ QR-кода в отдельном окне инспектора, фильтры типов и имя VivaZipline при экспорте.",
          "Добавлены векторные флаги для всех 24 языков на ПК и Android и исправлена подсказка поиска языка.",
        ],
      },
    ],
  },
  {
    version: "v0.4.28",
    date: "2026-12-30",
    sections: [
      {
        headingEn: "Command Palette, Site Grabber, Cloud Folders & Full 24-Language Parity",
        headingRu: "Палитра команд, граббер сайтов, облачные папки и 24 языка",
        itemsEn: [
          "Added Command Palette (Ctrl+K), Site Grabber & browser page-link filtering, multi-file cloud folder selection, list import/export, archive extraction, antivirus scan, traffic profiles, quotas, free night hours, and torrent tracker/limit controls.",
          "Updated Android with QR code viewing, expired link refresh, cloud folders, queues, history cleanup, and full 24-language native localization across desktop and mobile.",
        ],
        itemsRu: [
          "Добавлены палитра команд (Ctrl+K), граббер сайтов, выбор файлов облачных папок, импорт/экспорт списков, распаковка архивов, антивирусная проверка, очереди, профили трафика, квоты, редактор трекеров и лимиты торрентов.",
          "В Android-приложении добавлены QR-коды, обновление истёкших ссылок, облачные папки, очереди, очистка истории и полная локализация на все 24 языка.",
        ],
      },
    ],
  },
  {
    version: "v0.4.27",
    date: "2026-12-29",
    sections: [
      {
        headingEn: "Android Torrent UI & QR Link Transfer",
        headingRu: "Торрент-интерфейс Android и передача по QR-коду",
        itemsEn: [
          "Added full torrent metadata inspection, per-file selection checkboxes, sequential/first-last toggles, and BitTorrent settings to the Android app, along with a 4-tab Torrent Details bottom sheet (Overview with live piece map, Files, Trackers & Peers, and Logs).",
          "Added QR code generation on desktop (from the row context menu and Details bar) to quickly transfer download and magnet links to mobile devices.",
        ],
        itemsRu: [
          "Обновлено меню добавления и детальный просмотр торрентов на Android: выбор файлов перед загрузкой, опции последовательной загрузки, 4-вкладочный инспектор (Обзор с картой кусков, Файлы, Трекеры и пиры, Логи) и настройки BitTorrent.",
          "На ПК добавлена генерация QR-кода для быстрой передачи ссылок и magnet на телефон (в контекстном меню и панели деталей).",
        ],
      },
    ],
  },
  {
    version: "v0.4.26",
    date: "2026-12-27",
    sections: [
      {
        headingEn: "Automatic Window Activation for .torrent Files",
        headingRu: "Автооткрытие окна при запуске .torrent-файлов",
        itemsEn: [
          "Fixed opening .torrent files from Explorer or browsers so the main window immediately restores from the system tray (or launches visibly) with the Add Torrent dialog shown.",
        ],
        itemsRu: [
          "Исправлено открытие .torrent-файлов: окно приложения теперь сразу разворачивается из трея (или открывается при холодном запуске) и показывает меню добавления торрента.",
        ],
      },
    ],
  },
  {
    version: "v0.4.25",
    date: "2026-12-27",
    sections: [
      {
        headingEn: "Torrent Fixes, Expired Link Resume & Dynamic Changelog",
        headingRu: "Исправления торрентов, обновление ссылок и история версий",
        itemsEn: [
          "Fixed opening completed torrent files on Windows while seeding by releasing write locks and keeping read-only file handles.",
          "Improved the Torrent Inspector: Trackers are displayed above Peers, responsive tab labels prevent clipping at smaller widths, and completion ETA/pluralization are formatted cleanly.",
          "Automatically closed the empty Details panel after clearing the selected completed download.",
          "Added an Update Link dialog to replace expired HTTP/HTTPS download URLs and resume from already saved bytes.",
          "Loaded release history dynamically from GitHub Releases in About (Desktop & Android) and on the website.",
        ],
        itemsRu: [
          "Исправлено открытие завершённых торрент-файлов на Windows во время раздачи за счёт освобождения эксклюзивных прав записи.",
          "Улучшен инспектор торрентов: трекеры перенесены наверх, исправлены обрезанные вкладки в отдельном окне, склонение счётчика пиров и статус «Готово».",
          "Панель деталей теперь автоматически закрывается после очистки выбранной завершённой загрузки.",
          "Добавлено диалоговое окно «Обновить ссылку» для замены просроченных HTTP/HTTPS-ссылок и докачки с сохранённого прогресса.",
          "История версий на ПК, Android и сайте теперь динамически загружается с GitHub Releases.",
        ],
      },
    ],
  },
  {
    version: "v0.4.24",
    date: "2026-12-27",
    sections: [
      {
        headingEn: "Engine Shutdown & Queue Reliability",
        headingRu: "Надёжность сохранения и завершения работы",
        itemsEn: [
          "Improved clean queue and settings persistence on application shutdown.",
          "Includes all v0.4.23 torrent Add dialog, 5-tab Inspector, context menu, and Torrents Settings improvements.",
        ],
        itemsRu: [
          "Повышена надёжность сохранения очереди и настроек при завершении работы приложения.",
          "Включает все улучшения v0.4.23: обновлённое меню добавления торрентов, 5-вкладочный инспектор, контекстное меню и вкладку настроек «Торренты».",
        ],
      },
    ],
  },
  {
    version: "v0.4.23",
    date: "2026-12-27",
    sections: [
      {
        headingEn: "Torrent Menu & Inspector Upgrade",
        headingRu: "Обновление меню и инспектора торрентов",
        itemsEn: [
          "Enhanced the Add modal with a `.torrent` picker, metadata summary card (pieces, trackers, private badge), per-file selection & priority cycler, and sequential / first-last options.",
          "Upgraded the Torrent Inspector with 5 dedicated tabs: Overview & live piece map, interactive Files manager, connected Peers & Trackers, Speed Chart, and Logs.",
          "Added torrent context menu actions (Copy Magnet, Recheck integrity, Sequential & First/Last toggles) and a dedicated Torrents tab inside Settings.",
        ],
        itemsRu: [
          "Расширен диалог добавления: кнопка «Выбрать .torrent», карточка сводки торрента (куски, трекеры, приватный флаг), выбор файлов с приоритетами и опции последовательной загрузки.",
          "Инспектор торрентов получил 5 вкладок: Обзор с картой кусков, интерактивный список файлов, Пиры и трекеры, График скорости и Логи подключений.",
          "Добавлены торрент-команды в контекстное меню и отдельная вкладка «Торренты» в настройках.",
        ],
      },
    ],
  },
  {
    version: "v0.4.22",
    date: "2026-12-23",
    sections: [
      {
        headingEn: "UI Engine Upgrade",
        headingRu: "Обновление графического движка",
        itemsEn: [
          "Upgraded the GPU UI engine with modern controls while preserving Light and Dark signature palettes.",
          "Updated Settings layout spacing and interactive visual responsiveness.",
        ],
        itemsRu: [
          "Обновлён графический движок интерфейса: улучшены элементы управления, скроллинг и сохранены фирменные светлая и тёмная палитры.",
          "Скорректированы отступы в окне настроек.",
        ],
      },
    ],
  },
  {
    version: "v0.4.21",
    date: "2026-12-23",
    sections: [
      {
        headingEn: "Android UI Polish",
        headingRu: "Улучшение интерфейса Android",
        itemsEn: [
          "Aligned Check Updates, Changelog, and GitHub buttons cleanly inside the Android About card.",
        ],
        itemsRu: [
          "Исправлено выравнивание кнопок «Проверить обновления», «История версий» и GitHub в разделе «О программе» на Android.",
        ],
      },
    ],
  },
  {
    version: "v0.4.20",
    date: "2026-12-22",
    sections: [
      {
        headingEn: "Built-in Changelog & Storage",
        headingRu: "История версий в приложении и профиль",
        itemsEn: [
          "Added a built-in Changelog section directly inside the About dialog (Desktop & Android).",
          "Updated application settings and cache storage path to `VivaZipline`.",
        ],
        itemsRu: [
          "Добавлен встроенный раздел Changelog (история версий) прямо в окне «О программе» на ПК и Android.",
          "Путь хранения настроек и кэша программы приведён к директории `VivaZipline`.",
        ],
      },
    ],
  },
  {
    version: "v0.4.19",
    date: "2026-12-13",
    sections: [
      {
        headingEn: "Silent Autostart, Android UI & Website Polish",
        headingRu: "Тихий автозапуск, обновление интерфейса Android и сайта",
        itemsEn: [
          "Eliminated the ~0.1–0.3s startup window flash on Windows login (`--nowindow`) using thread-local show-suppression hooks around initial hidden window creation.",
          "Strengthened border and divider contrast across all 6 Desktop and Android themes (`light`, `dark`, `ocean`, `emerald`, `sunset`, `nord`).",
          "Redesigned Android Settings theme and language selectors into bottom-sheet pickers with search and palette previews, and prevented rapid taps from stacking multiple `Toast` popups.",
          "Hardened Android release APK verification (`zipalign -c` + `apksigner verify` v1+v2+v3) and enforced release signing in release builds.",
          "Switched the website light/dark palettes strictly to VivaZipline's own `LightTheme` and `DarkTheme`, added entrance/scroll reveal animations, upgraded the workspace preview into a live interactive demo, and removed redundant buzzwords across docs and UI.",
        ],
        itemsRu: [
          "Устранена вспышка окна на 0.1–0.3 с при автозапуске в Windows (`--nowindow`) до сворачивания в трей.",
          "Повышена чёткость и контрастность границ и разделителей во всех 6 темах на ПК и Android (`light`, `dark`, `ocean`, `emerald`, `sunset`, `nord`).",
          "Переделан выбор темы и языка в настройках Android: вместо громоздких тегов добавлены удобные всплывающие панели с поиском и превью, а также исправлено наложение повторных уведомлений.",
          "Усилена проверка подписи релизных APK (`zipalign -c` + `apksigner verify` v1+v2+v3) со строгим требованием релизного ключа.",
          "Цветовая схема сайта переведена на светлую и тёмную темы самой программы, добавлены плавные анимации, интерактивная демонстрация рабочего окна и очищены лишние формулировки.",
        ],
      },
    ],
  },
  {
    version: "v0.4.18",
    date: "2026-12-12",
    sections: [
      {
        headingEn: "Desktop Fixes, Auto-Grouping & Rich Context Menu",
        headingRu: "Исправления ПК-версии, автогруппировка и контекстное меню",
        itemsEn: [
          "Fixed opening downloaded files on Windows without process leaks and added category folder auto-grouping.",
          "Reduced BitTorrent peak RAM usage and trimmed idle buffers cleanly.",
          "Added actionable update notifications plus a dedicated Update Progress Modal showing download percentage, SHA-256 verification, and install status.",
          "Added an expanded right-click context menu across download rows and workspace areas (Redownload, Open/Reveal, Clear Completed, Clear All History confirmation) and exposed Auto-Grouping subfolder settings (`Compressed`, `Programs`, `Video`, `Music`, `Documents`, `Images`, `Torrents`).",
        ],
        itemsRu: [
          "Исправлено открытие скачанных файлов на Windows и добавлена автоматическая группировка многофайловых торрентов и архивов.",
          "Снижено пиковое потребление оперативной памяти при скачивании торрентов.",
          "Добавлены кликабельные уведомления об обновлении и отдельное модальное окно загрузки и установки обновления с прогресс-баром и проверкой SHA-256.",
          "Расширено меню правой кнопки мыши (Перекачать, Открыть/Показать в папке, Очистить завершённые, Очистить всю историю с подтверждением) и добавлены настройки автогруппировки файлов по папкам.",
        ],
      },
      {
        headingEn: "Android Frosted Surface & Alignment",
        headingRu: "Android: выравнивание интерфейса и контрастность",
        itemsEn: [
          "Updated Android card surfaces with frosted depth (`RenderEffect` blur + subtle sheen) powered strictly by the desktop app's 6 color themes.",
          "Removed redundant `Open external browser` buttons for cleaner empty-state and settings alignment.",
        ],
        itemsRu: [
          "Карточки Android переведены на настоящее матовое стекло (`RenderEffect` размытие + блик) со схемами цветов строго из 6 тем десктопного приложения.",
          "Убраны кнопки «Открыть браузер» для более аккуратного выравнивания интерфейса.",
        ],
      },
    ],
  },
  {
    version: "v0.4.17",
    date: "2026-12-07",
    sections: [
      {
        headingEn: "Android Dark Theme & External Browser",
        headingRu: "Android: тёмная тема и внешний браузер",
        itemsEn: [
          "Fixed black text rendering in Android dark themes (`dark`, `emerald`, `sunset`, `nord`) by providing explicit `onBackground`, `onSurface`, `onSurfaceVariant` tokens and updating system bar contrast.",
          "Removed the embedded WebView Browser tab in favor of external browser Share/Intent capture, clipboard detection, and a quick-open browser action.",
          "Updated README documentation, repository Website link, and website feature matrix to match.",
        ],
        itemsRu: [
          "Исправлен чёрный цвет текста на тёмных темах Android (`dark`, `emerald`, `sunset`, `nord`): заданы контрастные токены `onSurface` / `onSurfaceVariant`, передан `contentColor` в `LiquidGlassSurface` и `LiquidGlassBackdrop`, обновлён контраст системной панели.",
          "Удалена встроенная вкладка «Браузер» (WebView) — вместо неё используется перехват из внешнего браузера через «Поделиться» -> VivaZipline, Intent и буфер обмена.",
          "Обновлены `README.md`, `README-RU.md`, ссылка на сайт в описании GitHub и тексты на сайте.",
        ],
      },
    ],
  },
  {
    version: "v0.4.16",
    date: "2026-12-07",
    sections: [
      {
        headingEn: "Desktop UI & Extension Fixes",
        headingRu: "Исправления интерфейса и расширений",
        itemsEn: [
          "Fixed step badge sizing, wrapping and scrollbar spacing in the Browser Extension guide modal (`modal_ext_guide.go`).",
          "Fixed the `Open Extensions Folder` button on Windows by launching `explorer.exe` visibly without `HideWindow: true`, and switched Linux/macOS folder opening away from `app.OpenPath` to native openers.",
          "Aligned the `Links & Libraries` section left-to-right across both button rows in the About modal (`modal_about.go`).",
          "Unified horizontal and icon/dot padding across category counts, queue dots and the browser status pill in the left sidebar (`sidebar.go`).",
        ],
        itemsRu: [
          "Исправлены размер синего бейджа шага, перенос текста и правый отступ под полосу прокрутки в окне установки расширения (`modal_ext_guide.go`).",
          "Исправлена кнопка «Папка расширений»: в Windows убран флаг `HideWindow: true` при запуске `explorer.exe`, а для Linux/macOS используется прямой запуск файлового менеджера.",
          "Выровнен блок кнопок в секции «Ссылки и библиотеки» по левому и правому краю относительно заголовка в окне «О программе».",
          "Выровнены отступы и не-сжимаемые размеры индикаторов и счётчиков в левом сайдбаре (`sidebar.go`).",
        ],
      },
      {
        headingEn: "Project Website",
        headingRu: "Веб-сайт проекта",
        itemsEn: [
          "Replaced the WebAssembly landing build with a fast static TypeScript + React + Vite + Tailwind site styled cleanly after the Motty scheme.",
        ],
        itemsRu: [
          "Тяжёлая WebAssembly-сборка сайта заменена на быстрый статический сайт (TypeScript + React + Vite + Tailwind) по схеме Motty.",
        ],
      },
    ],
  },
  {
    version: "v0.4.14",
    date: "2026-12-06",
    sections: [
      {
        headingEn: "Android Signing & Dialog Polish",
        headingRu: "Подпись Android APK и диалог добавления",
        itemsEn: [
          "Configured permanent v1+v2+v3 RSA-2048 Android release keystore via GitHub Secrets (`ANDROID_KEYSTORE_*`) verified with `apksigner`.",
          "Widened the Android `Add Download` modal and gave `Analyze` and `Pick .torrent` symmetrical single-line buttons.",
        ],
        itemsRu: [
          "Подключён постоянный релизный ключ подписи APK v1+v2+v3 (RSA-2048) через секреты GitHub (`ANDROID_KEYSTORE_*`).",
          "Выровнены кнопки «Проверить» и «Выбрать .torrent» в диалоге добавления ссылки на Android.",
        ],
      },
    ],
  },
  {
    version: "v0.4.13",
    date: "2026-12-06",
    sections: [
      {
        headingEn: "Android UI Redesign & Split APKs",
        headingRu: "Обновление Android-интерфейса и отдельные APK",
        itemsEn: [
          "Redesigned the Android Compose UI with 6 themes, project adaptive/monochrome icons and 24 languages (including RTL).",
          "Added built-in `WebView` browser tab intercepting downloads with `Cookie`, `Referer` and `User-Agent`, plus `.torrent`/`magnet:` intents and clipboard banner.",
          "Added ABI split APKs (`arm64-v8a`, `armeabi-v7a`, `x86_64`) alongside the `universal` APK.",
        ],
        itemsRu: [
          "Обновлён интерфейс Android с 6 темами, фирменными иконками проекта и 24 языками (включая RTL).",
          "Добавлена вкладка «Браузер» на базе WebView с перехватом `Cookie`, `Referer`, `User-Agent`, системные фильтры `.torrent`/`magnet:` и баннер буфера обмена.",
          "Настроена сборка отдельных APK (`arm64-v8a`, `armeabi-v7a`, `x86_64`) и `universal` APK.",
        ],
      },
    ],
  },
  {
    version: "v0.4.12",
    date: "2026-12-06",
    sections: [
      {
        headingEn: "Desktop Autostart & Android Debut",
        headingRu: "Автозагрузка и первая Android-версия",
        itemsEn: [
          "Added system autostart toggle across desktop Settings and tray menu.",
          "Introduced the Go C-shared JNI core (`mobile/core`, `mobile/androidbridge`) and Kotlin Jetpack Compose Android app.",
        ],
        itemsRu: [
          "Добавлено управление системной автозагрузкой в настройках и меню трея.",
          "Добавлено мобильное Go JNI ядро (`mobile/core`) и приложение Android на Jetpack Compose.",
        ],
      },
    ],
  },
];

export interface DocSection {
  slug: string;
  groupEn: string;
  groupRu: string;
  titleEn: string;
  titleRu: string;
  leadEn: string;
  leadRu: string;
  blocks: {
    id: string;
    headingEn: string;
    headingRu: string;
    bodyEn: string;
    bodyRu: string;
    code?: string;
  }[];
}

export const DOC_SECTIONS: DocSection[] = [
  {
    slug: "getting-started",
    groupEn: "Guides",
    groupRu: "Руководства",
    titleEn: "Getting Started",
    titleRu: "Быстрый старт",
    leadEn: "Install VivaZipline, add your first multi-threaded download, and connect your browser in under two minutes.",
    leadRu: "Установите VivaZipline, запустите первую многопоточную загрузку и подключите браузер за пару минут.",
    blocks: [
      {
        id: "add-first",
        headingEn: "Adding a download",
        headingRu: "Добавление загрузки",
        bodyEn: "Click `+ Add Link` (Ctrl/Cmd + N), paste an HTTP(S), FTP(S), magnet: or HLS/DASH link, optionally probe metadata or drop a `.torrent` file straight onto the main window.",
        bodyRu: "Нажмите «Добавить ссылку» (Ctrl/Cmd + N), вставьте HTTP(S), FTP(S), magnet: или HLS/DASH-ссылку, либо просто перетащите `.torrent` файл прямо в окно приложения.",
      },
      {
        id: "portable",
        headingEn: "Portable mode",
        headingRu: "Портативный режим",
        bodyEn: "Using the Windows portable `.zip` or passing custom CLI flags keeps configuration self-contained, letting you back up or move queues alongside the executable.",
        bodyRu: "Портативная сборка Windows `.zip` хранит состояние рядом с исполняемым файлом — программу удобно переносить на флешке без записи в систему.",
      },
    ],
  },
  {
    slug: "install",
    groupEn: "Guides",
    groupRu: "Руководства",
    titleEn: "Installation & Browser Setup",
    titleRu: "Установка и браузеры",
    leadEn: "Desktop installers, Android APKs, and Chrome/Edge/Firefox WebExtensions.",
    leadRu: "Установщики для ПК, Android APK и расширения Chrome, Edge и Firefox.",
    blocks: [
      {
        id: "desktop-pkg",
        headingEn: "Desktop packages",
        headingRu: "Пакеты для Windows, macOS и Linux",
        bodyEn: "Download the latest `.exe`, `.dmg`, `.deb`, `.rpm` or `.tar.gz` from GitHub Releases. Linux `.deb` installs both the desktop binary and bundled extensions cleanly.",
        bodyRu: "Скачайте актуальный `.exe`, `.dmg`, `.deb`, `.rpm` или `.tar.gz` из GitHub Releases. В пакетах для ПК уже включены расширения для браузеров.",
        code: `curl -fLO ${RELEASES_URL}/download/v${APP_VERSION}/vivazipline_${APP_VERSION}_amd64.deb && sudo apt install ./vivazipline_${APP_VERSION}_amd64.deb`,
      },
      {
        id: "browser-ext",
        headingEn: "Connecting Chrome, Edge or Firefox",
        headingRu: "Подключение расширения браузера",
        bodyEn: "Click the Browser status pill at the bottom of the left sidebar to open the guided setup modal, pick Chrome/Edge/Firefox, and open the unpacked `extensions` folder directly.",
        bodyRu: "Нажмите на статус браузера внизу левого сайдбара, выберите Chrome, Edge или Firefox и откройте папку с расширениями кнопкой «Папка расширений».",
      },
    ],
  },
  {
    slug: "cli",
    groupEn: "Reference",
    groupRu: "Справочник",
    titleEn: "CLI & Queues",
    titleRu: "Командная строка и очереди",
    leadEn: "Automate silent downloads, target directories and scheduled queues from your terminal.",
    leadRu: "Автоматизируйте фоновые загрузки, целевые папки и очереди из терминала.",
    blocks: [
      {
        id: "cli-examples",
        headingEn: "Common commands",
        headingRu: "Основные команды",
        bodyEn: "When a VivaZipline instance is already running, CLI arguments hand off smoothly via single-instance IPC.",
        bodyRu: "Если окно VivaZipline уже запущено, аргументы передаются в него через single-instance IPC.",
        code: `VivaZipline --silent --start -o ~/Downloads/ISO https://example.com/image.iso\nVivaZipline -q Night --silent https://example.com/pack.zip\nVivaZipline --start-queue Night\nVivaZipline --nowindow`,
      },
    ],
  },
  {
    slug: "shortcuts",
    groupEn: "Reference",
    groupRu: "Справочник",
    titleEn: "Keyboard Shortcuts",
    titleRu: "Горячие клавиши",
    leadEn: "Operate VivaZipline completely from your keyboard.",
    leadRu: "Быстрое управление загрузками, темами и настройками с клавиатуры.",
    blocks: [
      {
        id: "shortcut-ref",
        headingEn: "Global shortcuts",
        headingRu: "Глобальные сочетания",
        bodyEn: "Use Ctrl on Windows/Linux and Command on macOS.",
        bodyRu: "Ctrl на Windows/Linux или Command на macOS.",
      },
    ],
  },
  {
    slug: "build",
    groupEn: "Development",
    groupRu: "Разработка",
    titleEn: "Build from Source",
    titleRu: "Сборка из исходников",
    leadEn: "Requirements: Go 1.26+, Node.js 22+ (website only), and Android NDK 27+ (Android APK only).",
    leadRu: "Требования: Go 1.26+, Node.js 22+ (только для сайта) и Android NDK 27+ (только для Android).",
    blocks: [
      {
        id: "build-cmd",
        headingEn: "Verify, test & build",
        headingRu: "Проверка, тесты и сборка",
        bodyEn: "Viva CLI is pinned in `go.mod` via Go 1.26 tool directive so `go tool viva` requires no global installation.",
        bodyRu: "Инструмент `viva` закреплён в `go.mod` через директиву `tool`, поэтому отдельной глобальной установки не требуется.",
        code: `git clone ${REPO_URL}.git\ncd VivaZipline\ngo tool viva vet\ngo test -count=1 ./...\ngo tool viva build\ngo run tools/build_extensions.go`,
      },
    ],
  },
];

export const SHORTCUTS_LIST: { keys: string; en: string; ru: string }[] = [
  { keys: "Ctrl / Cmd + N", en: "Open Add Download modal", ru: "Открыть окно «Добавить ссылку»" },
  { keys: "Ctrl / Cmd + F", en: "Focus search filter", ru: "Фокус на строку поиска" },
  { keys: "Ctrl / Cmd + P", en: "Start or pause selected download", ru: "Запустить или поставить на паузу" },
  { keys: "Ctrl / Cmd + I", en: "Toggle details inspector", ru: "Показать / скрыть панель деталей" },
  { keys: "Alt + T / Ctrl+Shift+T", en: "Cycle UI theme", ru: "Переключить тему оформления" },
  { keys: "Ctrl / Cmd + ,", en: "Open Settings modal", ru: "Открыть настройки" },
  { keys: "F1", en: "Open About VivaZipline", ru: "Открыть «О программе»" },
];
