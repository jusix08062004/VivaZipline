package main

import "vivazipline/internal/branding"

const (
	repoURL      = "https://github.com/jusix08062004/VivaZipline"
	releasesURL  = "https://github.com/jusix08062004/VivaZipline/releases"
	latestRelURL = "https://github.com/jusix08062004/VivaZipline/releases/latest"
	issuesURL    = "https://github.com/jusix08062004/VivaZipline/issues"
	licenseURL   = "https://github.com/jusix08062004/VivaZipline/blob/main/LICENSE"
	vivaURL      = "https://github.com/vivaui/viva"
	ziplineURL   = "https://github.com/Oshan96/Zipline"
	authorURL    = "https://github.com/jusix08062004"
	siteVersion  = "0.4.15"
)

type siteStrings struct {
	NavOverview string
	NavDemo     string
	NavFeatures string
	NavInstall  string
	NavDocs     string
	ReleasesBtn string
	GitHubBtn   string

	HeroBadge     string
	HeroTitle     string
	HeroSubtitle  string
	HeroCTA       string
	HeroSecondary string
	HeroQuickCmd  string
	CopyCmdLabel  string
	CopiedToast   string

	PlatformsLabel string

	DemoSectionTitle string
	DemoSectionSub   string
	DemoAddBtn       string
	DemoPauseAll     string
	DemoResumeAll    string
	DemoSearchHint   string
	DemoAll          string
	DemoDownloading  string
	DemoCompleted    string
	DemoTorrents     string
	DemoVideo        string
	DemoTabSegments  string
	DemoTabChart     string
	DemoTabSpecs     string
	DemoActiveTheme  string
	DemoStatusRun    string
	DemoStatusPause  string
	DemoStatusDone   string
	DemoEtaDone      string
	DemoAddedToast   string

	FeaturesTitle string
	FeaturesSub   string

	InstallTitle string
	InstallSub   string
	OpenRelease  string
	CopySnippet  string

	CLITitle     string
	CLISub       string
	ModulesTitle string
	ModulesSub   string

	FooterTagline string
	FooterBuilt   string
	FooterLicense string
}

type featureCard struct {
	Badge string
	Title string
	Body  string
}

type platformGuide struct {
	TabLabel string
	Title    string
	Subtitle string
	Assets   []string
	Command  string
	AssetURL string
	CTA      string
}

type cliExample struct {
	Title   string
	Command string
}

type moduleEntry struct {
	Pkg  string
	Role string
}

func getSiteStrings(lang string) siteStrings {
	if lang == "ru" {
		return siteStrings{
			NavOverview: "Обзор",
			NavDemo:     "Живое демо",
			NavFeatures: "Возможности",
			NavInstall:  "Установка",
			NavDocs:     "CLI и код",
			ReleasesBtn: "Релизы",
			GitHubBtn:   "GitHub",

			HeroBadge:     "Pure Go • Viva GPU v0.6.12 • Zero WebView / Electron • v" + siteVersion,
			HeroTitle:     "Нативный многопоточный менеджер загрузок на GPU",
			HeroSubtitle:  "VivaZipline объединяет чистый многопоточный движок на Go (HTTP/HTTPS, FTP/FTPS, BitTorrent/uTP, HLS/DASH) и лёгкий нативный интерфейс Viva без WebView, браузерных обёрток и лишнего потребления памяти.",
			HeroCTA:       "Скачать v" + siteVersion,
			HeroSecondary: "Открыть GitHub",
			HeroQuickCmd:  "git clone https://github.com/jusix08062004/VivaZipline.git",
			CopyCmdLabel:  "Копировать",
			CopiedToast:   "Скопировано в буфер обмена",

			PlatformsLabel: "Поддержка: Windows 10/11 • macOS 12+ (Apple Silicon & Intel) • Linux (.deb / .rpm / .tar.gz) • Android (APK) • Chrome / Edge / Firefox",

			DemoSectionTitle: "Интерактивное превью интерфейса прямо в браузере",
			DemoSectionSub:   "Этот виджет собран на том же UI-движке Viva и скомпилирован в WebAssembly. Переключайте темы, фильтры категорий, паузу/возобновление и график скорости.",
			DemoAddBtn:       "+ Демо-ссылка",
			DemoPauseAll:     "Пауза всем",
			DemoResumeAll:    "Возобновить",
			DemoSearchHint:   "Фильтр загрузок...",
			DemoAll:          "Все",
			DemoDownloading:  "Загрузка",
			DemoCompleted:    "Готовые",
			DemoTorrents:     "Торренты",
			DemoVideo:        "Видео",
			DemoTabSegments:  "Сегменты",
			DemoTabChart:     "График скорости",
			DemoTabSpecs:     "Движок",
			DemoActiveTheme:  "Тема",
			DemoStatusRun:    "Скачивание",
			DemoStatusPause:  "Пауза",
			DemoStatusDone:   "Готово",
			DemoEtaDone:      "Завершено",
			DemoAddedToast:   "Добавлена демо-загрузка в предпросмотр",

			FeaturesTitle: "Архитектура и ключевые возможности",
			FeaturesSub:   "Продуманная экосистема для быстрых загрузок на ПК, в браузерах и на Android.",

			InstallTitle: "Скачать и установить",
			InstallSub:   "Готовые пакеты для каждой платформы автоматически публикуются в GitHub Releases с проверкой контрольных сумм SHA-256.",
			OpenRelease:  "Скачать файл релиза",
			CopySnippet:  "Копировать команду",

			CLITitle:     "Примеры CLI и очередей",
			CLISub:       "Запуск фоновых загрузок, очередей по расписанию и интеграция со скриптами.",
			ModulesTitle: "Модульная структура репозитория",
			ModulesSub:   "Чёткое разделение сетевого ядра, протоколов, UI и мобильных/веб-сборок.",

			FooterTagline: "VivaZipline Download Manager • v" + siteVersion,
			FooterBuilt:   "Веб-сайт собран на Go + Viva (--target web / WebAssembly)",
			FooterLicense: "Лицензия MIT",
		}
	}

	return siteStrings{
		NavOverview: "Overview",
		NavDemo:     "Live Demo",
		NavFeatures: "Features",
		NavInstall:  "Install",
		NavDocs:     "CLI & Docs",
		ReleasesBtn: "Releases",
		GitHubBtn:   "GitHub",

		HeroBadge:     "Pure Go • Viva GPU v0.6.12 • Zero WebView / Electron • v" + siteVersion,
		HeroTitle:     "Native multi-threaded download manager rendered on the GPU",
		HeroSubtitle:  "VivaZipline pairs a pure-Go segmented download core (HTTP/HTTPS, FTP/FTPS, BitTorrent/uTP, HLS/DASH) with a lightweight Viva native interface—no Electron, no heavy WebView runtime, ~18 MB on disk.",
		HeroCTA:       "Download v" + siteVersion,
		HeroSecondary: "View on GitHub",
		HeroQuickCmd:  "git clone https://github.com/jusix08062004/VivaZipline.git",
		CopyCmdLabel:  "Copy",
		CopiedToast:   "Copied to clipboard",

		PlatformsLabel: "Runs everywhere: Windows 10/11 • macOS 12+ (Apple Silicon & Intel) • Linux (.deb / .rpm / .tar.gz) • Android (APK) • Chrome / Edge / Firefox",

		DemoSectionTitle: "Interactive Viva workspace preview in WebAssembly",
		DemoSectionSub:   "Powered directly by Viva UI compiled to wasm32. Switch themes, filter categories, toggle streams/downloads, and inspect live multi-connection segments.",
		DemoAddBtn:       "+ Add Demo",
		DemoPauseAll:     "Pause All",
		DemoResumeAll:    "Resume All",
		DemoSearchHint:   "Filter downloads...",
		DemoAll:          "All",
		DemoDownloading:  "Downloading",
		DemoCompleted:    "Completed",
		DemoTorrents:     "Torrents",
		DemoVideo:        "Video",
		DemoTabSegments:  "Segments",
		DemoTabChart:     "Speed Chart",
		DemoTabSpecs:     "Engine",
		DemoActiveTheme:  "Theme",
		DemoStatusRun:    "Downloading",
		DemoStatusPause:  "Paused",
		DemoStatusDone:   "Completed",
		DemoEtaDone:      "Done",
		DemoAddedToast:   "Added simulated download to preview",

		FeaturesTitle: "Architecture & core capabilities",
		FeaturesSub:   "Built cleanly in modular Go packages across desktop, browser extensions, Android, and WebAssembly.",

		InstallTitle: "Download & installation",
		InstallSub:   "Prebuilt signed installers, packages, APKs, and extensions published automatically on GitHub Releases with SHA-256 verification.",
		OpenRelease:  "Download release asset",
		CopySnippet:  "Copy command",

		CLITitle:     "CLI automation & queues",
		CLISub:       "Trigger silent downloads, manage named queues, and integrate with scripts or browser bridges.",
		ModulesTitle: "Repository architecture",
		ModulesSub:   "Clean separation between networking protocols, core engine, native Viva UI, mobile, and WebAssembly.",

		FooterTagline: "VivaZipline Download Manager • v" + siteVersion,
		FooterBuilt:   "Website built with Go + Viva (--target web / WebAssembly)",
		FooterLicense: "MIT License",
	}
}

func getFeatures(lang string) []featureCard {
	if lang == "ru" {
		return []featureCard{
			{
				Badge: "HTTP(S) / FTP(S)",
				Title: "Многопоточное ускорение",
				Body:  "Динамическое разбиение файла до 32 потоков с авто-докачкой, RFC 6266 Content-Disposition, HTTP Basic/Digest, PAC-прокси и очисткой Zone.Identifier на Windows.",
			},
			{
				Badge: "BitTorrent + uTP",
				Title: "Торренты на чистом Go",
				Body:  "Собственный bencode-парсер .torrent, поддержка magnet-ссылок, DHT/PEX/трекеров и транспортного протокола uTP (LEDBAT/UDP) без внешних библиотек.",
			},
			{
				Badge: "HLS / DASH",
				Title: "Анализ видеопотоков",
				Body:  "Разбор мастер-плейлистов .m3u8 и MPD-манифестов с выбором разрешения, битрейта и автоматической сборкой сегментов.",
			},
			{
				Badge: "Chrome • Edge • Firefox",
				Title: "Перехват из браузера",
				Body:  "Нативный обмен через Native Messaging и локальный защищённый мост с опцией автозапуска или подтверждения перед стартом.",
			},
			{
				Badge: "Android • Compose",
				Title: "Клиент Liquid Glass + APK",
				Body:  "Android-приложение со встроенным WebView-перехватчиком (Cookie, Referer, User-Agent), 24 языками (RTL) и отдельными APK под arm64-v8a, armeabi-v7a, x86_64 и universal.",
			},
			{
				Badge: "Viva GPU UI",
				Title: "6 тем и 24 языка",
				Body:  "Прямой рендеринг на Direct3D 11, Vulkan и Metal (и WebGL2/Canvas2D в вебе), встроенные шрифты Inter, Manrope и IBM Plex Sans и автообновление с SHA-256.",
			},
		}
	}
	return []featureCard{
		{
			Badge: "HTTP(S) / FTP(S)",
			Title: "Segmented Acceleration",
			Body:  "Dynamic range splitting up to 32 concurrent connections, resume support, RFC 6266 Content-Disposition, Basic/Digest auth, PAC proxy, and Windows MOTW cleanup.",
		},
		{
			Badge: "BitTorrent + uTP",
			Title: "Pure-Go Torrents",
			Body:  "Native bencode parser for .torrent metadata, magnet: links, DHT/PEX/trackers, and LEDBAT UDP congestion control implemented in internal/utp.",
		},
		{
			Badge: "HLS / DASH",
			Title: "Stream Probing",
			Body:  "Probes master .m3u8 and DASH manifests to pick resolution/bitrate variants and download video segments cleanly.",
		},
		{
			Badge: "Chrome • Edge • Firefox",
			Title: "Browser Bridge",
			Body:  "MV3 & Firefox WebExtensions paired via Native Messaging and authenticated local HTTP bridge with configurable auto-start behavior.",
		},
		{
			Badge: "Android • Compose",
			Title: "Liquid Glass APK",
			Body:  "Jetpack Compose Android companion with built-in WebView download capture (Cookie, Referer, User-Agent) and split APKs for arm64-v8a, armeabi-v7a, x86_64 & universal.",
		},
		{
			Badge: "Viva GPU UI",
			Title: "6 Themes & 24 Languages",
			Body:  "Direct GPU rendering (D3D11, Vulkan, Metal, WebAssembly), bundled Inter / Manrope / IBM Plex Sans fonts, RTL support, and SHA-256 verified updates.",
		},
	}
}

func getPlatformGuides(lang string) []platformGuide {
	ver := siteVersion
	dlBase := releasesURL + "/download/v" + ver + "/"
	if lang == "ru" {
		return []platformGuide{
			{
				TabLabel: "Windows",
				Title:    "Windows (x64) — Установщик и Portable",
				Subtitle: "Очистка Mark of the Web, системный трей, автозагрузка и нативные расширения.",
				Assets: []string{
					"VivaZipline-" + ver + "-windows-amd64-setup.exe  —  NSIS-установщик",
					"VivaZipline-" + ver + "-windows-amd64.zip        —  Портативная сборка (все данные в папке)",
				},
				Command:  "Invoke-WebRequest '" + dlBase + "VivaZipline-" + ver + "-windows-amd64-setup.exe' -OutFile VivaZipline-setup.exe",
				AssetURL: dlBase + "VivaZipline-" + ver + "-windows-amd64-setup.exe",
				CTA:      "Скачать setup.exe",
			},
			{
				TabLabel: "macOS",
				Title:    "macOS 12+ — Apple Silicon, Intel и Universal",
				Subtitle: "Нативный рендеринг Metal, .dmg образы и готовые .zip бандлы.",
				Assets: []string{
					"VivaZipline-" + ver + "-darwin-arm64.dmg         —  Apple Silicon (M1–M4)",
					"VivaZipline-" + ver + "-darwin-amd64.dmg         —  Intel Macs",
					"VivaZipline-" + ver + "-darwin-universal.zip     —  Универсальный .app",
				},
				Command:  "curl -fLO '" + dlBase + "VivaZipline-" + ver + "-darwin-arm64.dmg' && open VivaZipline-" + ver + "-darwin-arm64.dmg",
				AssetURL: dlBase + "VivaZipline-" + ver + "-darwin-arm64.dmg",
				CTA:      "Скачать macOS arm64.dmg",
			},
			{
				TabLabel: "Linux",
				Title:    "Linux (x86_64) — .deb, .rpm и .tar.gz",
				Subtitle: "Графический стек Vulkan + Cairo/Pango, установка в один шаг.",
				Assets: []string{
					"vivazipline_" + ver + "_amd64.deb                —  Debian / Ubuntu",
					"vivazipline-" + ver + "-1.x86_64.rpm             —  Fedora / RHEL / openSUSE",
					"VivaZipline-" + ver + "-linux-amd64.tar.gz       —  Архив со скриптом установки",
				},
				Command:  "curl -fLO '" + dlBase + "vivazipline_" + ver + "_amd64.deb' && sudo apt install ./vivazipline_" + ver + "_amd64.deb",
				AssetURL: dlBase + "vivazipline_" + ver + "_amd64.deb",
				CTA:      "Скачать .deb",
			},
			{
				TabLabel: "Android",
				Title:    "Android 7+ — Split APK, Universal и AAR",
				Subtitle: "Интерфейс Liquid Glass, встроенный WebView-перехватчик, постоянная релизная подпись v1/v2/v3.",
				Assets: []string{
					"VivaZipline-" + ver + "-android-arm64-v8a.apk    —  Современные телефоны (64-bit ARM)",
					"VivaZipline-" + ver + "-android-armeabi-v7a.apk  —  32-bit ARM устройства",
					"VivaZipline-" + ver + "-android-x86_64.apk       —  Эмуляторы и Android x86_64",
					"VivaZipline-" + ver + "-android-universal.apk    —  Единый универсальный APK",
				},
				Command:  "curl -fLO '" + dlBase + "VivaZipline-" + ver + "-android-arm64-v8a.apk' && adb install -r VivaZipline-" + ver + "-android-arm64-v8a.apk",
				AssetURL: dlBase + "VivaZipline-" + ver + "-android-arm64-v8a.apk",
				CTA:      "Скачать arm64-v8a.apk",
			},
			{
				TabLabel: "Браузеры",
				Title:    "Расширения Chrome, Edge и Firefox",
				Subtitle: "Отправка ссылок, перехват кликов и режим быстрого старта прямо в VivaZipline.",
				Assets: []string{
					"vivazipline-chrome.zip  —  Google Chrome (Manifest V3)",
					"vivazipline-edge.zip    —  Microsoft Edge (Manifest V3)",
					"vivazipline-firefox.xpi —  Mozilla Firefox",
				},
				Command:  "go run tools/build_extensions.go",
				AssetURL: dlBase + "vivazipline-chrome.zip",
				CTA:      "Скачать для Chrome/Edge",
			},
			{
				TabLabel: "Из исходников",
				Title:    "Сборка из Go 1.26 + Viva v0.6.12",
				Subtitle: "Полный цикл: проверка, тесты, десктопный бинарник и WebAssembly сайт.",
				Assets: []string{
					"go tool viva vet && go test -count=1 ./...",
					"go tool viva build                    —  Десктопный бинарник",
					"go tool viva build --target web -o build/web ./cmd/website",
				},
				Command:  "git clone " + repoURL + ".git && cd VivaZipline && go test -count=1 ./... && go tool viva build",
				AssetURL: repoURL,
				CTA:      "Репозиторий на GitHub",
			},
		}
	}

	return []platformGuide{
		{
			TabLabel: "Windows",
			Title:    "Windows (x64) — Installer & Portable",
			Subtitle: "Mark of the Web cleanup, system tray integration, autostart toggle, and native browser bridge.",
			Assets: []string{
				"VivaZipline-" + ver + "-windows-amd64-setup.exe  —  NSIS installer",
				"VivaZipline-" + ver + "-windows-amd64.zip        —  Portable package (self-contained)",
			},
			Command:  "Invoke-WebRequest '" + dlBase + "VivaZipline-" + ver + "-windows-amd64-setup.exe' -OutFile VivaZipline-setup.exe",
			AssetURL: dlBase + "VivaZipline-" + ver + "-windows-amd64-setup.exe",
			CTA:      "Download setup.exe",
		},
		{
			TabLabel: "macOS",
			Title:    "macOS 12+ — Apple Silicon, Intel & Universal",
			Subtitle: "Native Metal rendering, disk images (.dmg), and universal bundles.",
			Assets: []string{
				"VivaZipline-" + ver + "-darwin-arm64.dmg         —  Apple Silicon (M1–M4)",
				"VivaZipline-" + ver + "-darwin-amd64.dmg         —  Intel Macs",
				"VivaZipline-" + ver + "-darwin-universal.zip     —  Universal .app archive",
			},
			Command:  "curl -fLO '" + dlBase + "VivaZipline-" + ver + "-darwin-arm64.dmg' && open VivaZipline-" + ver + "-darwin-arm64.dmg",
			AssetURL: dlBase + "VivaZipline-" + ver + "-darwin-arm64.dmg",
			CTA:      "Download arm64.dmg",
		},
		{
			TabLabel: "Linux",
			Title:    "Linux (x86_64) — .deb, .rpm & .tar.gz",
			Subtitle: "Vulkan / software rendering fallback, native X11 integration.",
			Assets: []string{
				"vivazipline_" + ver + "_amd64.deb                —  Debian / Ubuntu",
				"vivazipline-" + ver + "-1.x86_64.rpm             —  Fedora / RHEL / openSUSE",
				"VivaZipline-" + ver + "-linux-amd64.tar.gz       —  Tarball with install script",
			},
			Command:  "curl -fLO '" + dlBase + "vivazipline_" + ver + "_amd64.deb' && sudo apt install ./vivazipline_" + ver + "_amd64.deb",
			AssetURL: dlBase + "vivazipline_" + ver + "_amd64.deb",
			CTA:      "Download .deb",
		},
		{
			TabLabel: "Android",
			Title:    "Android 7+ — Split APKs, Universal & AAR",
			Subtitle: "Liquid Glass Compose UI, built-in WebView interceptor, persistent v1/v2/v3 release signature.",
			Assets: []string{
				"VivaZipline-" + ver + "-android-arm64-v8a.apk    —  Modern 64-bit ARM devices",
				"VivaZipline-" + ver + "-android-armeabi-v7a.apk  —  32-bit ARM devices",
				"VivaZipline-" + ver + "-android-x86_64.apk       —  Emulators & Android x86_64",
				"VivaZipline-" + ver + "-android-universal.apk    —  All ABIs combined",
			},
			Command:  "curl -fLO '" + dlBase + "VivaZipline-" + ver + "-android-arm64-v8a.apk' && adb install -r VivaZipline-" + ver + "-android-arm64-v8a.apk",
			AssetURL: dlBase + "VivaZipline-" + ver + "-android-arm64-v8a.apk",
			CTA:      "Download arm64-v8a.apk",
		},
		{
			TabLabel: "Browsers",
			Title:    "Chrome, Edge & Firefox Extensions",
			Subtitle: "Intercept browser downloads with instant start or prompt confirmation.",
			Assets: []string{
				"vivazipline-chrome.zip  —  Google Chrome (Manifest V3)",
				"vivazipline-edge.zip    —  Microsoft Edge (Manifest V3)",
				"vivazipline-firefox.xpi —  Mozilla Firefox",
			},
			Command:  "go run tools/build_extensions.go",
			AssetURL: dlBase + "vivazipline-chrome.zip",
			CTA:      "Download Chrome Zip",
		},
		{
			TabLabel: "From Source",
			Title:    "Build with Go 1.26 + Viva v0.6.12",
			Subtitle: "Run tests, build the native desktop binary, or compile this WebAssembly site.",
			Assets: []string{
				"go tool viva vet && go test -count=1 ./...",
				"go tool viva build                    —  Native desktop release",
				"go tool viva build --target web -o build/web ./cmd/website",
			},
			Command:  "git clone " + repoURL + ".git && cd VivaZipline && go test -count=1 ./... && go tool viva build",
			AssetURL: repoURL,
			CTA:      "Open Repository",
		},
	}
}

func getCLIExamples(lang string) []cliExample {
	if lang == "ru" {
		return []cliExample{
			{Title: "Добавить ссылку с диалогом выбора папки", Command: "VivaZipline https://example.com/archive.zip"},
			{Title: "Мгновенная фоновая загрузка без окна", Command: "VivaZipline --silent --start -o ~/Downloads/ISO https://example.com/image.iso"},
			{Title: "Управление очередью загрузок Night", Command: "VivaZipline -q Night --silent https://example.com/pack1.zip && VivaZipline --start-queue Night"},
			{Title: "Запуск в системный трей и версия", Command: "VivaZipline --nowindow && VivaZipline --version"},
		}
	}
	return []cliExample{
		{Title: "Open Add Download dialog for a URL", Command: "VivaZipline https://example.com/archive.zip"},
		{Title: "Silent background download into custom directory", Command: "VivaZipline --silent --start -o ~/Downloads/ISO https://example.com/image.iso"},
		{Title: "Enqueue and start scheduled Night queue", Command: "VivaZipline -q Night --silent https://example.com/pack1.zip && VivaZipline --start-queue Night"},
		{Title: "Start minimized to system tray & print version", Command: "VivaZipline --nowindow && VivaZipline --version"},
	}
}

func getModules(lang string) []moduleEntry {
	if lang == "ru" {
		return []moduleEntry{
			{Pkg: "internal/engine", Role: "Многопоточные HTTP/FTP/HLS/Torrent загрузки, очереди, автообновление SHA-256 и MOTW"},
			{Pkg: "internal/bencode & utp", Role: "Парсер .torrent метаданных и транспорт uTP (LEDBAT/UDP) для BitTorrent"},
			{Pkg: "internal/bridge", Role: "Native Messaging и аутентифицированный HTTP-мост для Chrome / Edge / Firefox"},
			{Pkg: "internal/branding", Role: "Общие палитры 6 тем, растровый логотип и встроенные шрифты (совместимо с WASM)"},
			{Pkg: "internal/uiapp", Role: "Десктопный нативный GPU UI (Viva v0.6.12), инспектор, 24 языка и системный трей"},
			{Pkg: "mobile/core & android", Role: "C-shared Go-ядро (.so/.aar) и Jetpack Compose Android-клиент Liquid Glass"},
			{Pkg: "cmd/website", Role: "Этот интерактивный сайт-документация на Go + Viva для сборки в WebAssembly"},
		}
	}
	return []moduleEntry{
		{Pkg: "internal/engine", Role: "Multi-connection HTTP/FTP/HLS/Torrent engine, queues, SHA-256 updater & MOTW"},
		{Pkg: "internal/bencode & utp", Role: "Pure-Go .torrent metadata codec and LEDBAT/UDP transport for BitTorrent"},
		{Pkg: "internal/bridge", Role: "Native Messaging host and authenticated local HTTP bridge for browser extensions"},
		{Pkg: "internal/branding", Role: "Shared 6-theme palettes, embedded vector icons & bundled fonts (WASM-safe)"},
		{Pkg: "internal/uiapp", Role: "Native desktop Viva GPU UI, speed inspector, 24 languages, and system tray"},
		{Pkg: "mobile/core & android", Role: "C-shared Go core (.so/.aar) + Android Jetpack Compose Liquid Glass client"},
		{Pkg: "cmd/website", Role: "This interactive Go + Viva landing page compiled to WebAssembly for GitHub Pages"},
	}
}

func themeDisplayName(id, lang string) string {
	switch branding.NormalizeThemeID(id) {
	case "dark":
		if lang == "ru" {
			return "Тёмная"
		}
		return "Dark"
	case "ocean":
		return "Ocean"
	case "emerald":
		return "Emerald"
	case "sunset":
		return "Sunset"
	case "nord":
		return "Nord"
	default:
		if lang == "ru" {
			return "Светлая"
		}
		return "Light"
	}
}
