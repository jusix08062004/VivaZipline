package uiapp

func setUpdateStrings(code, checkUpdates, checkingUpdates, availFmt, upToDate, updateNow, downloadPkg, openRelease, downloadingFmt, installing, autoCheck, badgeFmt string) {
	p, ok := langPacks[code]
	if !ok || p == nil {
		return
	}
	p.CheckUpdates = checkUpdates
	p.CheckingUpdates = checkingUpdates
	p.UpdateAvailableFmt = availFmt
	p.UpToDate = upToDate
	p.UpdateNow = updateNow
	p.UpdateDownloadPkg = downloadPkg
	p.UpdateOpenRelease = openRelease
	p.UpdateDownloading = downloadingFmt
	p.UpdateInstalling = installing
	p.UpdateAutoCheck = autoCheck
	p.UpdateBadgeFmt = badgeFmt
}

func registerUpdatePacks() {
	setUpdateStrings("ru",
		"Проверить обновления", "Проверка...", "Доступна версия %s", "Установлена актуальная версия",
		"Обновить и перезапустить", "Скачать пакет", "Страница релиза",
		"Загрузка обновления (%d%%)", "Установка и перезапуск...", "Автоматически проверять обновления", "Обновить v%s",
	)
	setUpdateStrings("en",
		"Check for updates", "Checking...", "Version %s is available", "You're up to date",
		"Update & Restart", "Download package", "Release page",
		"Downloading update (%d%%)", "Installing & restarting...", "Automatically check for updates", "Update v%s",
	)
	setUpdateStrings("uz",
		"Yangilanishlarni tekshirish", "Tekshirilmoqda...", "%s versiyasi mavjud", "Eng soʻnggi versiya oʻrnatilgan",
		"Yangilash va qayta ishga tushirish", "Paketni yuklab olish", "Reliz sahifasi",
		"Yangilanish yuklanmoqda (%d%%)", "Oʻrnatilmoqda va qayta ishga tushirilmoqda...", "Yangilanishlarni avtomatik tekshirish", "Yangilash v%s",
	)
	setUpdateStrings("tk",
		"Täzelenmeleri barlamak", "Barlanýar...", "%s wersiýasy elýeterli", "Iň täze wersiýa gurnalan",
		"Täzelemek we täzeden açmak", "Paketi göçürip almak", "Reliz sahypasy",
		"Täzelenme göçürilýär (%d%%)", "Gurnalýar we täzeden açylýar...", "Täzelenmeleri awtomatik barlamak", "Täzele v%s",
	)
	setUpdateStrings("tt",
		"Яңартуларны тикшерү", "Тикшерелә...", "%s версиясе бар", "Иң яңа версия урнаштырылган",
		"Яңартырга һәм яңадан җибәрергә", "Пакетны йөкләү", "Чыгарылыш бите",
		"Яңарту йөкләнә (%d%%)", "Урнаштырыла һәм яңадан җибәрелә...", "Яңартуларны автоматик тикшерү", "Яңарту v%s",
	)
	setUpdateStrings("kk",
		"Жаңартуларды тексеру", "Тексерілуде...", "%s нұсқасы қолжетімді", "Соңғы нұсқа орнатылған",
		"Жаңартып қайта қосу", "Пакетті жүктеу", "Шығарылым беті",
		"Жаңарту жүктелуде (%d%%)", "Орнатылуда және қайта қосылуда...", "Жаңартуларды автоматты тексеру", "Жаңарту v%s",
	)
	setUpdateStrings("ky",
		"Жаңыртууларды текшерүү", "Текшерилүүдө...", "%s версиясы жеткиликтүү", "Эң акыркы версия орнотулган",
		"Жаңыртып кайра иштетүү", "Пакетти жүктөө", "Чыгарылыш барагы",
		"Жаңыртуу жүктөлүүдө (%d%%)", "Орнотулууда жана кайра иштетилүүдө...", "Жаңыртууларды автоматтык текшерүү", "Жаңыртуу v%s",
	)
	setUpdateStrings("az",
		"Yeniləmələri yoxla", "Yoxlanılır...", "%s versiyası mövcuddur", "Ən son versiya quraşdırılıb",
		"Yenilə və yenidən başlat", "Paketi yüklə", "Buraxılış səhifəsi",
		"Yeniləmə yüklənir (%d%%)", "Quraşdırılır və yenidən başladılır...", "Yeniləmələri avtomatik yoxla", "Yenilə v%s",
	)
	setUpdateStrings("tr",
		"Güncellemeleri denetle", "Denetleniyor...", "%s sürümü mevcut", "Güncel sürüm yüklü",
		"Güncelle ve Yeniden Başlat", "Paketi indir", "Sürüm sayfası",
		"Güncelleme indiriliyor (%d%%)", "Kuruluyor ve yeniden başlatılıyor...", "Güncellemeleri otomatik denetle", "Güncelle v%s",
	)
	setUpdateStrings("uk",
		"Перевірити оновлення", "Перевірка...", "Доступна версія %s", "Встановлено актуальну версію",
		"Оновити та перезапустити", "Завантажити пакет", "Сторінка релізу",
		"Завантаження оновлення (%d%%)", "Встановлення та перезапуск...", "Автоматично перевіряти оновлення", "Оновити v%s",
	)
	setUpdateStrings("be",
		"Праверыць абнаўленні", "Праверка...", "Даступная версія %s", "Усталявана актуальная версія",
		"Абнавіць і перазапусціць", "Спампаваць пакет", "Старонка рэлізу",
		"Спампоўка абнаўлення (%d%%)", "Усталяванне і перазапуск...", "Аўтаматычна правяраць абнаўленні", "Абнавіць v%s",
	)
	setUpdateStrings("de",
		"Nach Updates suchen", "Prüfung...", "Version %s verfügbar", "Sie verwenden die aktuelle Version",
		"Aktualisieren & neu starten", "Paket herunterladen", "Release-Seite",
		"Update wird geladen (%d%%)", "Installation & Neustart...", "Automatisch nach Updates suchen", "Update v%s",
	)
	setUpdateStrings("fr",
		"Vérifier les mises à jour", "Vérification...", "Version %s disponible", "Vous êtes à jour",
		"Mettre à jour et redémarrer", "Télécharger le paquet", "Page de publication",
		"Téléchargement (%d%%)", "Installation et redémarrage...", "Vérifier automatiquement les mises à jour", "MàJ v%s",
	)
	setUpdateStrings("es",
		"Buscar actualizaciones", "Buscando...", "Versión %s disponible", "Está actualizado",
		"Actualizar y reiniciar", "Descargar paquete", "Página de versión",
		"Descargando actualización (%d%%)", "Instalando y reiniciando...", "Buscar actualizaciones automáticamente", "Actualizar v%s",
	)
	setUpdateStrings("pt",
		"Verificar atualizações", "Verificando...", "Versão %s disponível", "Você está atualizado",
		"Atualizar e reiniciar", "Baixar pacote", "Página da versão",
		"Baixando atualização (%d%%)", "Instalando e reiniciando...", "Verificar atualizações automaticamente", "Atualizar v%s",
	)
	setUpdateStrings("it",
		"Verifica aggiornamenti", "Verifica...", "Versione %s disponibile", "Versione aggiornata",
		"Aggiorna e riavvia", "Scarica pacchetto", "Pagina del rilascio",
		"Download aggiornamento (%d%%)", "Installazione e riavvio...", "Verifica aggiornamenti automaticamente", "Aggiorna v%s",
	)
	setUpdateStrings("pl",
		"Sprawdź aktualizacje", "Sprawdzanie...", "Dostępna wersja %s", "Masz najnowszą wersję",
		"Aktualizuj i uruchom ponownie", "Pobierz pakiet", "Strona wydania",
		"Pobieranie aktualizacji (%d%%)", "Instalowanie i restart...", "Automatycznie sprawdzaj aktualizacje", "Aktualizuj v%s",
	)
	setUpdateStrings("zh",
		"检查更新", "正在检查...", "发现新版本 %s", "已是最新版本",
		"更新并重启", "下载安装包", "发布页面",
		"正在下载更新 (%d%%)", "正在安装并重启...", "自动检查更新", "更新 v%s",
	)
	setUpdateStrings("ja",
		"アップデートを確認", "確認中...", "バージョン %s が利用可能", "最新バージョンです",
		"更新して再起動", "パッケージをダウンロード", "リリースページ",
		"更新をダウンロード中 (%d%%)", "インストールして再起動中...", "アップデートを自動確認", "更新 v%s",
	)
	setUpdateStrings("ko",
		"업데이트 확인", "확인 중...", "버전 %s 사용 가능", "최신 버전입니다",
		"업데이트 및 재시작", "패키지 다운로드", "릴리스 페이지",
		"업데이트 다운로드 중 (%d%%)", "설치 및 재시작 중...", "업데이트 자동 확인", "업데이트 v%s",
	)
	setUpdateStrings("ar",
		"التحقق من التحديثات", "جارٍ التحقق...", "الإصدار %s متاح", "لديك أحدث إصدار",
		"تحديث وإعادة تشغيل", "تنزيل الحزمة", "صفحة الإصدار",
		"جارٍ تنزيل التحديث (%d%%)", "جارٍ التثبيت وإعادة التشغيل...", "التحقق التلقائي من التحديثات", "تحديث v%s",
	)
	setUpdateStrings("hi",
		"अपडेट जांचें", "जांच हो रही है...", "संस्करण %s उपलब्ध है", "आपका ऐप अद्यतित है",
		"अपडेट करें और पुनः प्रारंभ करें", "पैकेज डाउनलोड करें", "रिलीज़ पृष्ठ",
		"अपडेट डाउनलोड हो रहा है (%d%%)", "इंस्टॉल और पुनः प्रारंभ हो रहा है...", "अपडेट स्वचालित रूप से जांचें", "अपडेट v%s",
	)
	setUpdateStrings("fa",
		"بررسی به‌روزرسانی‌ها", "در حال بررسی...", "نسخه %s در دسترس است", "برنامه به‌روز است",
		"به‌روزرسانی و راه‌اندازی مجدد", "دانلود بسته", "صفحه انتشار",
		"در حال دانلود به‌روزرسانی (%d%%)", "در حال نصب و راه‌اندازی مجدد...", "بررسی خودکار به‌روزرسانی‌ها", "به‌روزرسانی v%s",
	)
	setUpdateStrings("id",
		"Periksa pembaruan", "Memeriksa...", "Versi %s tersedia", "Anda menggunakan versi terbaru",
		"Perbarui & Mulai Ulang", "Unduh paket", "Halaman rilis",
		"Mengunduh pembaruan (%d%%)", "Memasang & memulai ulang...", "Periksa pembaruan secara otomatis", "Perbarui v%s",
	)
	registerExtraPacks()
}

type extraStrings struct {
	b, kb, mb, gb, eta                             string
	themeLbl, ocean, emerald, sunset, nord         string
	pairTitle, pairDescFmt, pairAllow, pairDeny    string
	linksHdr, repo, author, license, libsHdr       string
	iconLbl, iconAuto, iconClassic                 string
	fontLbl, fontSys                               string
	guideTitle, guideDesc                          string
	guideStep1, guideChrome2, guideFf2, guideStep3 string
	guideCopy, guideCopied                         string
	guideOpenFolder, guideOpenSettings             string
	extEnabled, extAutoStart                       string
	autostart                                      string
}

func setExtraStrings(code string, x extraStrings) {
	p, ok := langPacks[code]
	if !ok || p == nil {
		return
	}
	p.UnitB = x.b
	p.UnitKB = x.kb
	p.UnitMB = x.mb
	p.UnitGB = x.gb
	p.ETALabel = x.eta
	p.ThemeLabel = x.themeLbl
	p.ThemeOcean = x.ocean
	p.ThemeEmerald = x.emerald
	p.ThemeSunset = x.sunset
	p.ThemeNord = x.nord
	p.PairTitle = x.pairTitle
	p.PairDescFmt = x.pairDescFmt
	p.PairAllow = x.pairAllow
	p.PairDeny = x.pairDeny
	p.AboutLinksHeader = x.linksHdr
	p.AboutRepo = x.repo
	p.AboutAuthor = x.author
	p.AboutLicense = x.license
	p.AboutLibsHeader = x.libsHdr
	p.IconLabel = x.iconLbl
	p.IconAuto = x.iconAuto
	p.IconClassic = x.iconClassic
	p.FontLabel = x.fontLbl
	p.FontSystem = x.fontSys
	p.ExtGuideTitle = x.guideTitle
	p.ExtGuideDesc = x.guideDesc
	p.ExtGuideStep1 = x.guideStep1
	p.ExtGuideChromeStep2 = x.guideChrome2
	p.ExtGuideFirefoxStep2 = x.guideFf2
	p.ExtGuideStep3 = x.guideStep3
	p.ExtGuideCopy = x.guideCopy
	p.ExtGuideCopied = x.guideCopied
	p.ExtGuideOpenFolder = x.guideOpenFolder
	p.ExtGuideOpenSettings = x.guideOpenSettings
	p.BrowserExtEnabled = x.extEnabled
	p.BrowserAutoStart = x.extAutoStart
	p.SettingsAutostart = x.autostart
}

func registerExtraPacks() {
	setExtraStrings("ru", extraStrings{
		b: "Б", kb: "КБ", mb: "МБ", gb: "ГБ", eta: "Ост.",
		themeLbl: "Тема оформления", ocean: "Океан", emerald: "Изумруд", sunset: "Закат", nord: "Nord",
		pairTitle: "Разрешить расширение браузера?", pairDescFmt: "Расширение из %s (v%s) хочет подключаться к VivaZipline. Разрешить?", pairAllow: "Разрешить", pairDeny: "Отклонить",
		linksHdr: "Ссылки и библиотеки", repo: "Репозиторий", author: "Автор", license: "Лицензия", libsHdr: "Библиотеки",
		iconLbl: "Иконка приложения", iconAuto: "Авто (по теме)", iconClassic: "Классическая",
		fontLbl: "Шрифт", fontSys: "Системный (System UI)",
		guideTitle: "Установка расширения браузера", guideDesc: "Пошаговая инструкция для Chrome, Edge и Firefox",
		guideStep1:   "Откройте страницу расширений в адресной строке браузера:",
		guideChrome2: "Включите «Режим разработчика», откройте папку кнопкой «Папка расширений» внизу (или скопируйте путь) и выберите «Загрузить распакованное расширение»:",
		guideFf2:     "Нажмите «Загрузить временное дополнение» и выберите manifest.json — папку легко открыть кнопкой «Папка расширений» внизу:",
		guideStep3:   "После установки нажмите «Разрешить» во всплывающем окне «VivaZipline» для сопряжения.",
		guideCopy:    "Копировать", guideCopied: "Скопировано: %s",
		guideOpenFolder: "Папка расширений", guideOpenSettings: "Настройки браузера",
		extEnabled: "Включить расширение браузера", extAutoStart: "Автозапуск скачивания по «Download with VivaZipline»",
		autostart: "Запускать при старте системы",
	})
	setExtraStrings("en", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "ETA",
		themeLbl: "Theme", ocean: "Ocean", emerald: "Emerald", sunset: "Sunset", nord: "Nord",
		pairTitle: "Allow browser extension?", pairDescFmt: "Browser extension from %s (v%s) wants to pair with VivaZipline. Allow access?", pairAllow: "Allow", pairDeny: "Deny",
		linksHdr: "Links & Libraries", repo: "Repository", author: "Author", license: "License", libsHdr: "Libraries",
		iconLbl: "App icon", iconAuto: "Auto (theme)", iconClassic: "Classic",
		fontLbl: "Font", fontSys: "System UI",
		guideTitle: "Install Browser Extension", guideDesc: "Setup guide for Chrome, Edge, and Firefox",
		guideStep1:   "Open the extensions page in your browser address bar:",
		guideChrome2: "Enable «Developer mode», click «Extensions Folder» below (or copy the full path), and choose «Load unpacked»:",
		guideFf2:     "Click «Load Temporary Add-on» and select manifest.json inside this folder (or click «Extensions Folder» below):",
		guideStep3:   "Once loaded, click «Allow» in the «VivaZipline» pairing prompt to connect.",
		guideCopy:    "Copy", guideCopied: "Copied: %s",
		guideOpenFolder: "Extensions Folder", guideOpenSettings: "Browser Settings",
		extEnabled: "Enable browser extension", extAutoStart: "Auto-start downloads on “Download with VivaZipline”",
		autostart: "Launch at system startup",
	})
	setExtraStrings("uz", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "Qoldi",
		themeLbl: "Mavzu", ocean: "Okean", emerald: "Zumrad", sunset: "Shafaq", nord: "Nord",
		pairTitle: "Brauzer kengaytmasiga ruxsat berilsinmi?", pairDescFmt: "%s brauzeridagi kengaytma (v%s) VivaZipline bilan ulanmoqchi. Ruxsat berasizmi?", pairAllow: "Ruxsat berish", pairDeny: "Rad etish",
		linksHdr: "Havolalar va kutubxonalar", repo: "Repozitoriy", author: "Muallif", license: "Litsenziya", libsHdr: "Kutubxonalar",
		iconLbl: "Ilova belgisi", iconAuto: "Avto (mavzu)", iconClassic: "Klassik",
		fontLbl: "Shrift", fontSys: "System UI",
		guideTitle: "Brauzer kengaytmasini oʻrnatish", guideDesc: "Chrome, Edge va Firefox uchun qoʻllanma",
		guideStep1:   "Brauzer manzil satrida kengaytmalar sahifasini oching:",
		guideChrome2: "«Dasturchi rejimi»ni yoqing, pastdagi «Kengaytmalar papkasi» tugmasini bosing (yoki yoʻlni nusxalang) va papkani yuklang:",
		guideFf2:     "«Vaqtinchalik qoʻshimchani yuklash»ni bosing va manifest.json faylini tanlang (papkani «Kengaytmalar papkasi» orqali ochishingiz mumkin):",
		guideStep3:   "Oʻrnatilgandan soʻng «VivaZipline» oynasida «Ruxsat berish» tugmasini bosing.",
		guideCopy:    "Nusxalash", guideCopied: "Nusxalandi: %s",
		guideOpenFolder: "Kengaytmalar papkasi", guideOpenSettings: "Brauzer sozlamalari",
		extEnabled: "Brauzer kengaytmasini yoqish", extAutoStart: "«Download with VivaZipline» bosilganda avto-yuklash",
		autostart: "Tizim bilan birga ishga tushirish",
	})
	setExtraStrings("tk", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "Galan",
		themeLbl: "Tema", ocean: "Umman", emerald: "Zümerret", sunset: "Şapak", nord: "Nord",
		pairTitle: "Brauzer giňeltmesine rugsat bermelimi?", pairDescFmt: "%s brauzerindäki giňeltme (v%s) VivaZipline bilen birikmek isleýär. Rugsat berýärsiňizmi?", pairAllow: "Rugsat ber", pairDeny: "Ret et",
		linksHdr: "Baglanyşyklar we kitaphanalar", repo: "Repozitoriý", author: "Awtor", license: "Ygtyýarnama", libsHdr: "Kitaphanalar",
		iconLbl: "Programma nyşany", iconAuto: "Awto (tema)", iconClassic: "Klassik",
		fontLbl: "Şrift", fontSys: "System UI",
		guideTitle: "Brauzer giňeltmesini gurnamak", guideDesc: "Chrome, Edge we Firefox üçin gollanma",
		guideStep1:   "Brauzeriň salgy setirinde giňeltmeler sahypasyny açyň:",
		guideChrome2: "«Öndüriji tertibini» açyň, aşakdaky «Giňeltmeler bukjasy» düwmesine basyň (ýa-da ýoly göçüriň) we bukjany ýükläň:",
		guideFf2:     "«Wagtlaýyn goşundyny ýükläň» we aşakdaky «Giňeltmeler bukjasy» içinden manifest.json saýlaň:",
		guideStep3:   "Gurnalansoň «VivaZipline» penjiresinde «Rugsat ber» düwmesine basyň.",
		guideCopy:    "Göçür", guideCopied: "Göçürildi: %s",
		guideOpenFolder: "Giňeltmeler bukjasy", guideOpenSettings: "Brauzer sazlamalary",
		extEnabled: "Brauzer giňeltmesini aç", extAutoStart: "«Download with VivaZipline» basylanda awto-ýükleme",
		autostart: "Ulgam açylanda awtomatik başlatmak",
	})
	setExtraStrings("tt", extraStrings{
		b: "Б", kb: "КБ", mb: "МБ", gb: "ГБ", eta: "Калды",
		themeLbl: "Тема", ocean: "Океан", emerald: "Зөбәрҗәт", sunset: "Шәфәкъ", nord: "Nord",
		pairTitle: "Браузер киңәйтмәсенә рөхсәт итәргәме?", pairDescFmt: "%s браузерыннан киңәйтмә (v%s) VivaZipline белән тоташырга сорый. Рөхсәт итәргәме?", pairAllow: "Рөхсәт", pairDeny: "Кире кагу",
		linksHdr: "Сылтамалар һәм китапханәләр", repo: "Репозиторий", author: "Автор", license: "Лицензия", libsHdr: "Китапханәләр",
		iconLbl: "Кушымта тамгасы", iconAuto: "Авто (тема)", iconClassic: "Классик",
		fontLbl: "Шрифт", fontSys: "System UI",
		guideTitle: "Браузер киңәйтмәсен урнаштыру", guideDesc: "Chrome, Edge һәм Firefox өчен күрсәтмә",
		guideStep1:   "Браузер юлында киңәйтмәләр битен ачыгыз:",
		guideChrome2: "«Эшкәртүче режимын» кабызыгыз, астагы «Киңәйтмәләр папкасы» аша папканы ачыгыз яки түбәндәге юлны күчерегез:",
		guideFf2:     "«Вакытлы өстәмәне йөкләгез» һәм «Киңәйтмәләр папкасы» эченнән manifest.json сайлагыз:",
		guideStep3:   "Урнаштырганнан соң «VivaZipline» тәрәзәсендә «Рөхсәт» төймәсенә басыгыз.",
		guideCopy:    "Күчерү", guideCopied: "Күчерелде: %s",
		guideOpenFolder: "Киңәйтмәләр папкасы", guideOpenSettings: "Браузер көйләүләре",
		extEnabled: "Браузер киңәйтмәсен кабызу", extAutoStart: "«Download with VivaZipline» буенча авто-йөкләү",
		autostart: "Система белән бергә эшләтеп җибәрү",
	})
	setExtraStrings("kk", extraStrings{
		b: "Б", kb: "КБ", mb: "МБ", gb: "ГБ", eta: "Қалды",
		themeLbl: "Тақырып", ocean: "Мұхит", emerald: "Зүмірет", sunset: "Шапақ", nord: "Nord",
		pairTitle: "Браузер кеңейтіміне рұқсат беру керек пе?", pairDescFmt: "%s браузеріндегі кеңейтім (v%s) VivaZipline-мен байланысуға сұранады. Рұқсат бересіз бе?", pairAllow: "Рұқсат беру", pairDeny: "Қабылдамау",
		linksHdr: "Сілтемелер мен кітапханалар", repo: "Репозиторий", author: "Автор", license: "Лицензия", libsHdr: "Кітапханалар",
		iconLbl: "Қолданба белгішесі", iconAuto: "Авто (тақырып)", iconClassic: "Классикалық",
		fontLbl: "Қаріп", fontSys: "System UI",
		guideTitle: "Браузер кеңейтімін орнату", guideDesc: "Chrome, Edge және Firefox нұсқаулығы",
		guideStep1:   "Браузер жолағында кеңейтімдер бетін ашыңыз:",
		guideChrome2: "«Әзірлеуші режимін» қосып, төмендегі «Кеңейтімдер бумасы» батырмасын басыңыз немесе жолды көшіріп буманы жүктеңіз:",
		guideFf2:     "«Уақытша кеңейтімді жүктеу» басып, «Кеңейтімдер бумасы» ішінен manifest.json таңдаңыз:",
		guideStep3:   "Орнатудан кейін «VivaZipline» терезесінде «Рұқсат беру» түймесін басыңыз.",
		guideCopy:    "Көшіру", guideCopied: "Көшірілді: %s",
		guideOpenFolder: "Кеңейтімдер бумасы", guideOpenSettings: "Браузер баптаулары",
		extEnabled: "Браузер кеңейтімін қосу", extAutoStart: "«Download with VivaZipline» бойынша авто-жүктеу",
		autostart: "Жүйемен бірге іске қосу",
	})
	setExtraStrings("ky", extraStrings{
		b: "Б", kb: "КБ", mb: "МБ", gb: "ГБ", eta: "Калды",
		themeLbl: "Тема", ocean: "Океан", emerald: "Зумурут", sunset: "Күн батыш", nord: "Nord",
		pairTitle: "Браузер кеңейтмесине уруксат берилсинби?", pairDescFmt: "%s браузеринен кеңейтме (v%s) VivaZipline менен туташууну суранат. Уруксат бересизби?", pairAllow: "Уруксат берүү", pairDeny: "Баш тартуу",
		linksHdr: "Шилтемелер жана китепканалар", repo: "Репозиторий", author: "Автор", license: "Лицензия", libsHdr: "Китепканалар",
		iconLbl: "Колдонмо сөлөкөтү", iconAuto: "Авто (тема)", iconClassic: "Классикалык",
		fontLbl: "Шрифт", fontSys: "System UI",
		guideTitle: "Браузер кеңейтмесин орнотуу", guideDesc: "Chrome, Edge жана Firefox үчүн колдонмо",
		guideStep1:   "Браузердин дарек сабында кеңейтмелер барагын ачыңыз:",
		guideChrome2: "«Иштеп чыгуучу режимин» күйгүзүп, төмөнкү «Кеңейтмелер папкасы» баскычын басыңыз же жолду көчүрүп жүктөңүз:",
		guideFf2:     "«Убактылуу кошумчаны жүктөө» басып, «Кеңейтмелер папкасы» ичинен manifest.json тандаңыз:",
		guideStep3:   "Орноткондон кийин «VivaZipline» терезесинде «Уруксат берүү» басыңыз.",
		guideCopy:    "Көчүрүү", guideCopied: "Көчүрүлдү: %s",
		guideOpenFolder: "Кеңейтмелер папкасы", guideOpenSettings: "Браузер жөндөөлөрү",
		extEnabled: "Браузер кеңейтмесин күйгүзүү", extAutoStart: "«Download with VivaZipline» аркылуу авто-жүктөө",
		autostart: "Система менен кошо иштетүү",
	})
	setExtraStrings("az", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "Qalan",
		themeLbl: "Mövzu", ocean: "Okean", emerald: "Zümrüd", sunset: "Qürub", nord: "Nord",
		pairTitle: "Brauzer əlavəsinə icazə verilsin?", pairDescFmt: "%s brauzerindəki əlavə (v%s) VivaZipline ilə qoşulmaq istəyir. İcazə verirsiniz?", pairAllow: "İcazə ver", pairDeny: "Rədd et",
		linksHdr: "Keçidlər və kitabxanalar", repo: "Repozitoriya", author: "Müəllif", license: "Lisenziya", libsHdr: "Kitabxanalar",
		iconLbl: "Tətbiq ikonu", iconAuto: "Avto (mövzu)", iconClassic: "Klassik",
		fontLbl: "Şrift", fontSys: "System UI",
		guideTitle: "Brauzer əlavəsini quraşdırın", guideDesc: "Chrome, Edge və Firefox üçün təlimat",
		guideStep1:   "Brauzerin ünvan sətrində əlavələr səhifəsini açın:",
		guideChrome2: "«Tərtibatçı rejimini» aktivləşdirib aşağıdakı «Əlavələr qovluğu» düyməsi ilə qovluğu açın (və ya yolu kopyalayın):",
		guideFf2:     "«Müvəqqəti əlavəni yükləyin» və «Əlavələr qovluğu» içindən manifest.json seçin:",
		guideStep3:   "Quraşdırıldıqdan sonra «VivaZipline» pəncərəsində «İcazə ver» düyməsini basın.",
		guideCopy:    "Kopyala", guideCopied: "Kopyalandı: %s",
		guideOpenFolder: "Əlavələr qovluğu", guideOpenSettings: "Brauzer ayarları",
		extEnabled: "Brauzer əlavəsini aktiv et", extAutoStart: "«Download with VivaZipline» ilə avtomatik yüklə",
		autostart: "Sistem açıldıqda avtomatik başlat",
	})
	setExtraStrings("tr", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "Kalan",
		themeLbl: "Tema", ocean: "Okyanus", emerald: "Zümrüt", sunset: "Gün Batımı", nord: "Nord",
		pairTitle: "Tarayıcı eklentisine izin verilsin mi?", pairDescFmt: "%s tarayıcısındaki eklenti (v%s) VivaZipline ile eşleşmek istiyor. İzin verilsin mi?", pairAllow: "İzin Ver", pairDeny: "Reddet",
		linksHdr: "Bağlantılar ve Kitaplıklar", repo: "Depo", author: "Yazar", license: "Lisans", libsHdr: "Kitaplıklar",
		iconLbl: "Uygulama simgesi", iconAuto: "Otomatik", iconClassic: "Klasik",
		fontLbl: "Yazı tipi", fontSys: "System UI",
		guideTitle: "Tarayıcı Eklentisini Yükle", guideDesc: "Chrome, Edge ve Firefox kurulum adımları",
		guideStep1:   "Tarayıcı adres çubuğunda eklentiler sayfasını açın:",
		guideChrome2: "«Geliştirici modunu» açın, alttaki «Eklenti Klasörü» düğmesine tıklayın (veya tam yolu kopyalayın) ve yükleyin:",
		guideFf2:     "«Geçici eklenti yükle»ye tıklayıp «Eklenti Klasörü» içinden manifest.json dosyasını seçin:",
		guideStep3:   "Yüklendikten sonra «VivaZipline» eşleştirme penceresinde «İzin Ver» deyin.",
		guideCopy:    "Kopyala", guideCopied: "Kopyalandı: %s",
		guideOpenFolder: "Eklenti Klasörü", guideOpenSettings: "Tarayıcı Ayarları",
		extEnabled: "Tarayıcı eklentisini etkinleştir", extAutoStart: "“Download with VivaZipline” ile otomatik başlat",
		autostart: "Sistem başlangıcında çalıştır",
	})
	setExtraStrings("uk", extraStrings{
		b: "Б", kb: "КБ", mb: "МБ", gb: "ГБ", eta: "Зал.",
		themeLbl: "Тема", ocean: "Океан", emerald: "Смарагд", sunset: "Захід", nord: "Nord",
		pairTitle: "Дозволити розширення браузера?", pairDescFmt: "Розширення з %s (v%s) хоче підключитися до VivaZipline. Дозволити?", pairAllow: "Дозволити", pairDeny: "Відхилити",
		linksHdr: "Посилання та бібліотеки", repo: "Репозиторій", author: "Автор", license: "Ліцензія", libsHdr: "Бібліотеки",
		iconLbl: "Іконка програми", iconAuto: "Авто (тема)", iconClassic: "Класична",
		fontLbl: "Шрифт", fontSys: "System UI",
		guideTitle: "Встановлення розширення браузера", guideDesc: "Покрокова інструкція для Chrome, Edge і Firefox",
		guideStep1:   "Відкрийте сторінку розширень в адресному рядку браузера:",
		guideChrome2: "Увімкніть «Режим розробника», відкрийте «Папка розширень» унизу (або скопіюйте шлях нижче) та завантажте:",
		guideFf2:     "Натисніть «Завантажити тимчасовий додаток» і виберіть manifest.json (відкрити легко кнопкою «Папка розширень»):",
		guideStep3:   "Після встановлення натисніть «Дозволити» у вікні «VivaZipline».",
		guideCopy:    "Копіювати", guideCopied: "Скопійовано: %s",
		guideOpenFolder: "Папка розширень", guideOpenSettings: "Налаштування браузера",
		extEnabled: "Увімкнути розширення браузера", extAutoStart: "Автозапуск при «Download with VivaZipline»",
		autostart: "Запускати разом із системою",
	})
	setExtraStrings("be", extraStrings{
		b: "Б", kb: "КБ", mb: "МБ", gb: "ГБ", eta: "Заст.",
		themeLbl: "Тэма", ocean: "Акіян", emerald: "Смарагд", sunset: "Захад", nord: "Nord",
		pairTitle: "Дазволіць пашырэнне браўзера?", pairDescFmt: "Пашырэнне з %s (v%s) хоча падключыцца да VivaZipline. Дазволіць?", pairAllow: "Дазволіць", pairDeny: "Адхіліць",
		linksHdr: "Спасылкі і бібліятэкі", repo: "Рэпазіторый", author: "Аўтар", license: "Ліцэнзія", libsHdr: "Бібліятэкі",
		iconLbl: "Значок праграмы", iconAuto: "Аўта (тэма)", iconClassic: "Класічны",
		fontLbl: "Шрыфт", fontSys: "System UI",
		guideTitle: "Усталяванне пашырэння браўзера", guideDesc: "Інструкцыя для Chrome, Edge і Firefox",
		guideStep1:   "Адкрыйце старонку пашырэнняў у адрасным радку браўзера:",
		guideChrome2: "Уключыце «Рэжым распрацоўшчыка», націсніце «Папка пашырэнняў» унізе (або скапіруйце шлях) і загрузіце:",
		guideFf2:     "Націсніце «Загрузіць часовае пашырэнне» і абярыце manifest.json з «Папка пашырэнняў»:",
		guideStep3:   "Пасля ўсталявання націсніце «Дазволіць» у акне «VivaZipline».",
		guideCopy:    "Капіраваць", guideCopied: "Скапіравана: %s",
		guideOpenFolder: "Папка пашырэнняў", guideOpenSettings: "Налады браўзера",
		extEnabled: "Уключыць пашырэнне браўзера", extAutoStart: "Аўтазапуск па «Download with VivaZipline»",
		autostart: "Запускаць пры старце сістэмы",
	})
	setExtraStrings("de", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "Rest",
		themeLbl: "Design", ocean: "Ozean", emerald: "Smaragd", sunset: "Sonnenuntergang", nord: "Nord",
		pairTitle: "Browser-Erweiterung zulassen?", pairDescFmt: "Die Erweiterung aus %s (v%s) möchte sich mit VivaZipline verbinden. Zulassen?", pairAllow: "Zulassen", pairDeny: "Ablehnen",
		linksHdr: "Links & Bibliotheken", repo: "Repository", author: "Autor", license: "Lizenz", libsHdr: "Bibliotheken",
		iconLbl: "App-Symbol", iconAuto: "Auto (Design)", iconClassic: "Klassisch",
		fontLbl: "Schriftart", fontSys: "System UI",
		guideTitle: "Browser-Erweiterung installieren", guideDesc: "Anleitung für Chrome, Edge und Firefox",
		guideStep1:   "Öffnen Sie die Erweiterungsseite in der Adressleiste:",
		guideChrome2: "«Entwicklermodus» aktivieren, unten auf «Erweiterungsordner» klicken (oder Pfad kopieren) und laden:",
		guideFf2:     "«Temporäres Add-on laden» wählen und manifest.json im «Erweiterungsordner» auswählen:",
		guideStep3:   "Klicken Sie danach in «VivaZipline» auf «Zulassen».",
		guideCopy:    "Kopieren", guideCopied: "Kopiert: %s",
		guideOpenFolder: "Erweiterungsordner", guideOpenSettings: "Browser-Einstellungen",
		extEnabled: "Browser-Erweiterung aktivieren", extAutoStart: "Downloads über „Download with VivaZipline“ direkt starten",
		autostart: "Mit System starten",
	})
	setExtraStrings("fr", extraStrings{
		b: "o", kb: "Ko", mb: "Mo", gb: "Go", eta: "Rest.",
		themeLbl: "Thème", ocean: "Océan", emerald: "Émeraude", sunset: "Crépuscule", nord: "Nord",
		pairTitle: "Autoriser l'extension du navigateur ?", pairDescFmt: "L'extension de %s (v%s) souhaite se connecter à VivaZipline. Autoriser ?", pairAllow: "Autoriser", pairDeny: "Refuser",
		linksHdr: "Liens et bibliothèques", repo: "Dépôt", author: "Auteur", license: "Licence", libsHdr: "Bibliothèques",
		iconLbl: "Icône de l'application", iconAuto: "Auto (thème)", iconClassic: "Classique",
		fontLbl: "Police", fontSys: "System UI",
		guideTitle: "Installer l'extension navigateur", guideDesc: "Guide pour Chrome, Edge et Firefox",
		guideStep1:   "Ouvrez la page des extensions dans le navigateur :",
		guideChrome2: "Activez le «Mode développeur», cliquez sur «Dossier extensions» ci-dessous (ou copiez le chemin) et chargez :",
		guideFf2:     "Cliquez sur «Charger un module temporaire» et choisissez manifest.json dans «Dossier extensions» :",
		guideStep3:   "Cliquez ensuite sur «Autoriser» dans la fenêtre «VivaZipline».",
		guideCopy:    "Copier", guideCopied: "Copié : %s",
		guideOpenFolder: "Dossier extensions", guideOpenSettings: "Paramètres navigateur",
		extEnabled: "Activer l'extension du navigateur", extAutoStart: "Démarrer automatiquement via « Download with VivaZipline »",
		autostart: "Lancer au démarrage du système",
	})
	setExtraStrings("es", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "Rest.",
		themeLbl: "Tema", ocean: "Océano", emerald: "Esmeralda", sunset: "Atardecer", nord: "Nord",
		pairTitle: "¿Permitir extensión del navegador?", pairDescFmt: "La extensión de %s (v%s) quiere conectarse con VivaZipline. ¿Permitir?", pairAllow: "Permitir", pairDeny: "Denegar",
		linksHdr: "Enlaces y bibliotecas", repo: "Repositorio", author: "Autor", license: "Licencia", libsHdr: "Bibliotecas",
		iconLbl: "Icono de la aplicación", iconAuto: "Auto (tema)", iconClassic: "Clásico",
		fontLbl: "Fuente", fontSys: "System UI",
		guideTitle: "Instalar extensión del navegador", guideDesc: "Guía para Chrome, Edge y Firefox",
		guideStep1:   "Abra la página de extensiones en el navegador:",
		guideChrome2: "Active el «Modo de desarrollador», pulse «Carpeta extensiones» abajo (o copie la ruta) y cargue:",
		guideFf2:     "Cargue un complemento temporal y elija manifest.json dentro de «Carpeta extensiones»:",
		guideStep3:   "Luego pulse «Permitir» en la ventana de «VivaZipline».",
		guideCopy:    "Copiar", guideCopied: "Copiado: %s",
		guideOpenFolder: "Carpeta extensiones", guideOpenSettings: "Ajustes de navegador",
		extEnabled: "Activar extensión del navegador", extAutoStart: "Iniciar automáticamente con «Download with VivaZipline»",
		autostart: "Iniciar al arrancar el sistema",
	})
	setExtraStrings("pt", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "Rest.",
		themeLbl: "Tema", ocean: "Oceano", emerald: "Esmeralda", sunset: "Pôr do Sol", nord: "Nord",
		pairTitle: "Permitir extensão do navegador?", pairDescFmt: "A extensão do %s (v%s) quer emparelhar com o VivaZipline. Permitir?", pairAllow: "Permitir", pairDeny: "Negar",
		linksHdr: "Links e bibliotecas", repo: "Repositório", author: "Autor", license: "Licença", libsHdr: "Bibliotecas",
		iconLbl: "Ícone do aplicativo", iconAuto: "Auto (tema)", iconClassic: "Clássico",
		fontLbl: "Fonte", fontSys: "System UI",
		guideTitle: "Instalar extensão do navegador", guideDesc: "Guia para Chrome, Edge e Firefox",
		guideStep1:   "Abra a página de extensões na barra de endereços:",
		guideChrome2: "Ative o «Modo de desenvolvedor», clique em «Pasta extensões» abaixo (ou copie o caminho) e carregue:",
		guideFf2:     "Carregue um complemento temporário e selecione manifest.json em «Pasta extensões»:",
		guideStep3:   "Depois, clique em «Permitir» no aviso do «VivaZipline».",
		guideCopy:    "Copiar", guideCopied: "Copiado: %s",
		guideOpenFolder: "Pasta extensões", guideOpenSettings: "Opções do navegador",
		extEnabled: "Ativar extensão do navegador", extAutoStart: "Iniciar automaticamente com “Download with VivaZipline”",
		autostart: "Iniciar com o sistema",
	})
	setExtraStrings("it", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "Rim.",
		themeLbl: "Tema", ocean: "Oceano", emerald: "Smeraldo", sunset: "Tramonto", nord: "Nord",
		pairTitle: "Consentire l'estensione del browser?", pairDescFmt: "L'estensione di %s (v%s) vuole associarsi a VivaZipline. Consentire?", pairAllow: "Consenti", pairDeny: "Nega",
		linksHdr: "Link e librerie", repo: "Repository", author: "Autore", license: "Licenza", libsHdr: "Librerie",
		iconLbl: "Icona dell'app", iconAuto: "Auto (tema)", iconClassic: "Classica",
		fontLbl: "Carattere", fontSys: "System UI",
		guideTitle: "Installa estensione browser", guideDesc: "Guida per Chrome, Edge e Firefox",
		guideStep1:   "Apri la pagina delle estensioni nella barra degli indirizzi:",
		guideChrome2: "Attiva «Modalità sviluppatore», fai clic su «Cartella estensioni» sotto (o copia il percorso) e carica:",
		guideFf2:     "Carica componente aggiuntivo temporaneo e scegli manifest.json in «Cartella estensioni»:",
		guideStep3:   "Poi fai clic su «Consenti» nella finestra «VivaZipline».",
		guideCopy:    "Copia", guideCopied: "Copiato: %s",
		guideOpenFolder: "Cartella estensioni", guideOpenSettings: "Impostazioni browser",
		extEnabled: "Attiva estensione browser", extAutoStart: "Avvia automaticamente con «Download with VivaZipline»",
		autostart: "Avvia all'accensione del sistema",
	})
	setExtraStrings("pl", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "Poz.",
		themeLbl: "Motyw", ocean: "Ocean", emerald: "Szmaragd", sunset: "Zachód", nord: "Nord",
		pairTitle: "Zezwolić rozszerzeniu przeglądarki?", pairDescFmt: "Rozszerzenie z %s (v%s) chce połączyć się z VivaZipline. Zezwolić?", pairAllow: "Zezwól", pairDeny: "Odmów",
		linksHdr: "Linki i biblioteki", repo: "Repozytorium", author: "Autor", license: "Licencja", libsHdr: "Biblioteki",
		iconLbl: "Ikona aplikacji", iconAuto: "Auto (motyw)", iconClassic: "Klasyczna",
		fontLbl: "Czcionka", fontSys: "System UI",
		guideTitle: "Instalacja rozszerzenia przeglądarki", guideDesc: "Instrukcja dla Chrome, Edge i Firefox",
		guideStep1:   "Otwórz stronę rozszerzeń w pasku adresu przeglądarki:",
		guideChrome2: "Włącz «Tryb dewelopera», kliknij «Folder rozszerzeń» poniżej (lub skopiuj ścieżkę) i wczytaj:",
		guideFf2:     "Wczytaj dodatek tymczasowy i wskaż manifest.json z «Folder rozszerzeń»:",
		guideStep3:   "Po instalacji kliknij «Zezwól» w oknie parowania «VivaZipline».",
		guideCopy:    "Kopiuj", guideCopied: "Skopiowano: %s",
		guideOpenFolder: "Folder rozszerzeń", guideOpenSettings: "Ustawienia przeglądarki",
		extEnabled: "Włącz rozszerzenie przeglądarki", extAutoStart: "Uruchamiaj automatycznie przez „Download with VivaZipline”",
		autostart: "Uruchamiaj przy starcie systemu",
	})
	setExtraStrings("zh", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "剩余",
		themeLbl: "外观主题", ocean: "海洋", emerald: "祖母绿", sunset: "日落", nord: "Nord",
		pairTitle: "允许浏览器扩展连接？", pairDescFmt: "来自 %s (v%s) 的扩展请求与 VivaZipline 配对。是否允许？", pairAllow: "允许", pairDeny: "拒绝",
		linksHdr: "链接与组件", repo: "代码仓库", author: "作者", license: "许可证", libsHdr: "依赖库",
		iconLbl: "应用图标", iconAuto: "跟随主题", iconClassic: "经典图标",
		fontLbl: "字体", fontSys: "System UI",
		guideTitle: "安装浏览器扩展", guideDesc: "Chrome、Edge 和 Firefox 安装指南",
		guideStep1:   "在浏览器地址栏打开扩展管理页：",
		guideChrome2: "开启“开发者模式”，点击下方“扩展目录”（或复制下方完整路径）并加载已解压的扩展：",
		guideFf2:     "点击“临时载入附加组件”，并通过“扩展目录”选择以下目录中的 manifest.json：",
		guideStep3:   "加载后，在“VivaZipline”配对弹窗中点击“允许”。",
		guideCopy:    "复制", guideCopied: "已复制：%s",
		guideOpenFolder: "扩展目录", guideOpenSettings: "浏览器设置",
		extEnabled: "启用浏览器扩展", extAutoStart: "点击“Download with VivaZipline”时自动开始下载",
		autostart: "开机自动启动",
	})
	setExtraStrings("ja", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "残り",
		themeLbl: "テーマ", ocean: "オーシャン", emerald: "エメラルド", sunset: "サンセット", nord: "Nord",
		pairTitle: "ブラウザ拡張機能を許可しますか？", pairDescFmt: "%s の拡張機能 (v%s) が VivaZipline との接続を求めています。許可しますか？", pairAllow: "許可", pairDeny: "拒否",
		linksHdr: "リンクとライブラリ", repo: "リポジトリ", author: "作者", license: "ライセンス", libsHdr: "ライブラリ",
		iconLbl: "アプリアイコン", iconAuto: "自動（テーマ）", iconClassic: "クラシック",
		fontLbl: "フォント", fontSys: "System UI",
		guideTitle: "ブラウザ拡張機能のインストール", guideDesc: "Chrome / Edge / Firefox 設定手順",
		guideStep1:   "ブラウザのアドレスバーで拡張機能ページを開きます：",
		guideChrome2: "「デベロッパーモード」を有効にし、下の「拡張フォルダ」ボタン（またはパスをコピー）から読み込みます：",
		guideFf2:     "「一時的なアドオンを読み込む」から「拡張フォルダ」内の manifest.json を選択します：",
		guideStep3:   "読み込み後、「VivaZipline」の接続確認で「許可」を押します。",
		guideCopy:    "コピー", guideCopied: "コピーしました: %s",
		guideOpenFolder: "拡張フォルダ", guideOpenSettings: "ブラウザ設定",
		extEnabled: "ブラウザ拡張機能を有効にする", extAutoStart: "「Download with VivaZipline」で自動開始",
		autostart: "システム起動時に自動起動",
	})
	setExtraStrings("ko", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "남음",
		themeLbl: "테마", ocean: "오션", emerald: "에메랄드", sunset: "선셋", nord: "Nord",
		pairTitle: "브라우저 확장을 허용할까요?", pairDescFmt: "%s 브라우저 확장 프로그램(v%s)이 VivaZipline 연결을 요청했습니다. 허용할까요?", pairAllow: "허용", pairDeny: "거부",
		linksHdr: "링크 및 라이브러리", repo: "저장소", author: "작성자", license: "라이선스", libsHdr: "라이브러리",
		iconLbl: "앱 아이콘", iconAuto: "자동 (테마)", iconClassic: "클래식",
		fontLbl: "글꼴", fontSys: "System UI",
		guideTitle: "브라우저 확장 프로그램 설치", guideDesc: "Chrome, Edge 및 Firefox 설치 안내",
		guideStep1:   "브라우저 주소창에서 확장 관리 페이지를 엽니다:",
		guideChrome2: "«개발자 모드»를 켜고 아래 «확장 폴더 열기» 버튼(또는 전체 경로 복사)으로 폴더를 불러옵니다:",
		guideFf2:     "«임시 부가 기능 로드»를 눌러 «확장 폴더 열기»에서 manifest.json을 선택합니다:",
		guideStep3:   "설치 후 «VivaZipline» 연결 창에서 «허용»을 누르세요.",
		guideCopy:    "복사", guideCopied: "복사됨: %s",
		guideOpenFolder: "확장 폴더 열기", guideOpenSettings: "브라우저 설정",
		extEnabled: "브라우저 확장 프로그램 사용", extAutoStart: "“Download with VivaZipline” 클릭 시 자동 시작",
		autostart: "시스템 시작 시 자동 실행",
	})
	setExtraStrings("ar", extraStrings{
		b: "بايت", kb: "ك.ب", mb: "م.ب", gb: "ج.ب", eta: "المتبقي",
		themeLbl: "السمة", ocean: "محيط", emerald: "زمرد", sunset: "غروب", nord: "Nord",
		pairTitle: "السماح لإضافة المتصفح؟", pairDescFmt: "تطلب إضافة %s (v%s) الاتصال بـ VivaZipline. هل تسمح؟", pairAllow: "سماح", pairDeny: "رفض",
		linksHdr: "الروابط والمكتبات", repo: "المستودع", author: "المؤلف", license: "الترخيص", libsHdr: "المكتبات",
		iconLbl: "أيقونة التطبيق", iconAuto: "تلقائي (السمة)", iconClassic: "كلاسيكي",
		fontLbl: "الخط", fontSys: "System UI",
		guideTitle: "تثبيت إضافة المتصفح", guideDesc: "خطوات التثبيت لمتصفحات Chrome و Edge و Firefox",
		guideStep1:   "افتح صفحة الإضافات في شريط عنوان المتصفح:",
		guideChrome2: "فعّل «وضع المطور» واضغط زر «مجلد الإضافات» أدناه (أو انسخ المسار الكامل) وحمّل المجلد:",
		guideFf2:     "اختر «تحميل إضافة مؤقتة» وحدد ملف manifest.json داخل «مجلد الإضافات»:",
		guideStep3:   "بعد التثبيت اضغط «سماح» في نافذة «VivaZipline» للربط.",
		guideCopy:    "نسخ", guideCopied: "تم النسخ: %s",
		guideOpenFolder: "مجلد الإضافات", guideOpenSettings: "إعدادات المتصفح",
		extEnabled: "تفعيل إضافة المتصفح", extAutoStart: "بدء التنزيل تلقائياً عبر «Download with VivaZipline»",
		autostart: "التشغيل تلقائياً مع بدء النظام",
	})
	setExtraStrings("hi", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "शेष",
		themeLbl: "थीम", ocean: "ओशन", emerald: "एमरल्ड", sunset: "सनसेट", nord: "Nord",
		pairTitle: "ब्राउज़र एक्सटेंशन की अनुमति दें?", pairDescFmt: "%s से एक्सटेंशन (v%s) VivaZipline से जुड़ना चाहता है। अनुमति दें?", pairAllow: "अनुमति दें", pairDeny: "अस्वीकार करें",
		linksHdr: "लिंक और लाइब्रेरी", repo: "रिपॉज़िटरी", author: "लेखक", license: "लाइसेंस", libsHdr: "लाइब्रेरी",
		iconLbl: "ऐप आइकन", iconAuto: "ऑटो (थीम)", iconClassic: "क्लासिक",
		fontLbl: "फ़ॉन्ट", fontSys: "System UI",
		guideTitle: "ब्राउज़र एक्सटेंशन इंस्टॉल करें", guideDesc: "Chrome, Edge और Firefox के लिए गाइड",
		guideStep1:   "ब्राउज़र के एड्रेस बार में एक्सटेंशन पेज खोलें:",
		guideChrome2: "«डेवलपर मोड» चालू करें, नीचे «एक्सटेंशन फ़ोल्डर» बटन दबाएँ (या पूरा पथ कॉपी करें) और लोड करें:",
		guideFf2:     "«टेम्परेरी ऐड-ऑन लोड करें» और «एक्सटेंशन फ़ोल्डर» से manifest.json चुनें:",
		guideStep3:   "इंस्टॉल के बाद «VivaZipline» प्रॉम्प्ट में «अनुमति दें» दबाएँ।",
		guideCopy:    "कॉपी करें", guideCopied: "कॉपी किया गया: %s",
		guideOpenFolder: "एक्सटेंशन फ़ोल्डर", guideOpenSettings: "ब्राउज़र सेटिंग्स",
		extEnabled: "ब्राउज़र एक्सटेंशन सक्षम करें", extAutoStart: "“Download with VivaZipline” से स्वतः प्रारंभ करें",
		autostart: "सिस्टम स्टार्टअप पर शुरू करें",
	})
	setExtraStrings("fa", extraStrings{
		b: "بایت", kb: "کیلوبایت", mb: "مگابایت", gb: "گیگابایت", eta: "مانده",
		themeLbl: "پوسته", ocean: "اقیانوس", emerald: "زمرد", sunset: "غروب", nord: "Nord",
		pairTitle: "اجازه اتصال به افزونه مرورگر؟", pairDescFmt: "افزونه %s (v%s) درخواست اتصال به VivaZipline را دارد. اجازه می‌دهید؟", pairAllow: "اجازه", pairDeny: "رد",
		linksHdr: "پیوندها و کتابخانه‌ها", repo: "مخزن", author: "نویسنده", license: "مجوز", libsHdr: "کتابخانه‌ها",
		iconLbl: "آیکون برنامه", iconAuto: "خودکار (پوسته)", iconClassic: "کلاسیک",
		fontLbl: "فونت", fontSys: "System UI",
		guideTitle: "نصب افزونه مرورگر", guideDesc: "راهنمای گام‌به‌گام برای Chrome، Edge و Firefox",
		guideStep1:   "صفحه افزونه‌ها را در نوار آدرس مرورگر باز کنید:",
		guideChrome2: "«حالت برنامه‌نویس» را فعال کنید، دکمه «پوشه افزونه‌ها» در پایین را بزنید (یا مسیر کامل را کپی کنید) و بارگذاری کنید:",
		guideFf2:     "«بارگذاری افزونه موقت» را بزنید و manifest.json را از «پوشه افزونه‌ها» انتخاب کنید:",
		guideStep3:   "پس از نصب، در پنجره «VivaZipline» گزینه «اجازه» را بزنید.",
		guideCopy:    "کپی", guideCopied: "کپی شد: %s",
		guideOpenFolder: "پوشه افزونه‌ها", guideOpenSettings: "تنظیمات مرورگر",
		extEnabled: "فعال‌سازی افزونه مرورگر", extAutoStart: "شروع خودکار دانلود با «Download with VivaZipline»",
		autostart: "اجرای خودکار هنگام بالا آمدن سیستم",
	})
	setExtraStrings("id", extraStrings{
		b: "B", kb: "KB", mb: "MB", gb: "GB", eta: "Sisa",
		themeLbl: "Tema", ocean: "Samudra", emerald: "Zamrud", sunset: "Senja", nord: "Nord",
		pairTitle: "Izinkan ekstensi peramban?", pairDescFmt: "Ekstensi dari %s (v%s) ingin terhubung ke VivaZipline. Izinkan?", pairAllow: "Izinkan", pairDeny: "Tolak",
		linksHdr: "Tautan & Pustaka", repo: "Repositori", author: "Penulis", license: "Lisensi", libsHdr: "Pustaka",
		iconLbl: "Ikon aplikasi", iconAuto: "Otomatis (tema)", iconClassic: "Klasik",
		fontLbl: "Font", fontSys: "System UI",
		guideTitle: "Pasang Ekstensi Peramban", guideDesc: "Panduan untuk Chrome, Edge, dan Firefox",
		guideStep1:   "Buka halaman ekstensi di bilah alamat peramban:",
		guideChrome2: "Aktifkan «Mode pengembang», klik «Folder Ekstensi» di bawah (atau salin jalur lengkap) lalu muat:",
		guideFf2:     "Muat pengaya sementara lalu pilih manifest.json di dalam «Folder Ekstensi»:",
		guideStep3:   "Setelah terpasang, klik «Izinkan» pada jendela «VivaZipline».",
		guideCopy:    "Salin", guideCopied: "Disalin: %s",
		guideOpenFolder: "Folder Ekstensi", guideOpenSettings: "Pengaturan Peramban",
		extEnabled: "Aktifkan ekstensi peramban", extAutoStart: "Mulai otomatis saat klik “Download with VivaZipline”",
		autostart: "Jalankan saat sistem dimulai",
	})
}
