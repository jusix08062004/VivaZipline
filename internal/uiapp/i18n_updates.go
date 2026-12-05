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
}
