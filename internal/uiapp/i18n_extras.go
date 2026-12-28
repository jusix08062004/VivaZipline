package uiapp

func registerDesktopEnhancementPacks() {
	type extraStrings struct {
		CtxRedownload         string
		CtxToggleDetails      string
		CtxDeleteFile         string
		CtxClearCompleted     string
		CtxClearHistory       string
		ClearHistoryTitle     string
		ClearHistoryDesc      string
		ClearHistoryWithFiles string
		ClearHistoryConfirm   string
		UpdateModalTitle      string
		UpdateHide            string
		UpdateVerifying       string
		UpdateRetry           string
		SettingsAutoGroup     string
		SettingsAutoGroupHint string
		SettingsGroupFolders  string
		SettingsResetGroups   string
		SettingsTabGroups     string
		AboutChangelogHeader  string

		// Enhanced Torrent UI
		AddPickTorrent      string
		AddPickTorrentDlg   string
		TorMetaTitle        string
		TorPiecesFmt        string
		TorTrackersFmt      string
		TorPrivate          string
		TorFilesSummaryFmt  string
		TorSelectAll        string
		TorSelectNone       string
		TorSequential       string
		TorFirstLast        string
		TorNeedMetaWait     string
		TorAlreadyExistsFmt string
		TorPrioLow          string
		TorPrioNormal       string
		TorPrioHigh         string
		TorSkip             string
		TabTorOverview      string
		TabTorFiles         string
		TabTorPeers         string
		TorSeeding          string
		TorCheckingFmt      string
		TorFetchingMetaFmt  string
		TorUploadLabel      string
		TorUploadedLabel    string
		TorRatioLabel       string
		TorPeersSeedsFmt    string
		TorHashLabel        string
		TorRecheck          string
		TorCopyMagnet       string
		TorCopiedMagnet     string
		TorPeersHeader      string
		TorTrackersHeader   string
		TorNoPeers          string
		TorNoTrackers       string
		SettingsTabTorrents string
		SettingsTorPort     string
		SettingsTorMaxPeers string
		SettingsTorUpLimit  string
		SettingsTorSeedRat  string
		SettingsTorSeedMin  string
		SettingsTorDHT      string
		SettingsTorPortMap  string
		SettingsTorChkDone  string
		SettingsTorEnc      string
		SettingsTorEncPref  string
		SettingsTorEncReq   string
		SettingsTorEncPlain string
		SettingsTorAssoc    string
		AboutLinksClean     string
		TabTorPeersShort    string
		CtxUpdateLink       string
		RefreshLinkTitle    string
		RefreshLinkDesc     string
		RefreshLinkCurrent  string
		RefreshLinkNew      string
		RefreshLinkHolder   string
		RefreshLinkPaste    string
		RefreshLinkBrowser  string
		RefreshLinkApply    string
		RefreshLinkSuccess  string
		RefreshLinkBrowserM string
		ChangelogLoading    string
		ChangelogRefresh    string
		CtxShowQR           string
		QRModalTitle        string
		QRModalDesc         string
	}

	en := extraStrings{
		CtxRedownload:         "Redownload",
		CtxToggleDetails:      "Toggle details",
		CtxDeleteFile:         "Delete with file",
		CtxClearCompleted:     "Clear completed",
		CtxClearHistory:       "Clear all history...",
		ClearHistoryTitle:     "Clear all history?",
		ClearHistoryDesc:      "Remove every entry from the download list? Active downloads will be stopped.",
		ClearHistoryWithFiles: "Also delete downloaded files from disk",
		ClearHistoryConfirm:   "Clear all",
		UpdateModalTitle:      "VivaZipline Update",
		UpdateHide:            "Hide",
		UpdateVerifying:       "Verifying SHA-256 signature...",
		UpdateRetry:           "Retry update",
		SettingsAutoGroup:     "Auto-group downloaded files into category folders",
		SettingsAutoGroupHint: "Automatically sort completed downloads into Archives, Programs, Video, Music, Documents, Images, and Torrents.",
		SettingsGroupFolders:  "Category folders & file extensions",
		SettingsResetGroups:   "Reset defaults",
		SettingsTabGroups:     "Grouping",
		AboutChangelogHeader:  "Changelog",

		AddPickTorrent:      "Open .torrent",
		AddPickTorrentDlg:   "Choose a .torrent file",
		TorMetaTitle:        "Torrent metadata",
		TorPiecesFmt:        "%d pieces × %s",
		TorTrackersFmt:      "%d trackers",
		TorPrivate:          "Private",
		TorFilesSummaryFmt:  "Selected files: %d of %d (%s)",
		TorSelectAll:        "All",
		TorSelectNone:       "None",
		TorSequential:       "Sequential download (stream-friendly)",
		TorFirstLast:        "Prioritize first & last pieces",
		TorNeedMetaWait:     "Magnet link — file list will be retrieved from peers after starting.",
		TorAlreadyExistsFmt: "Already in list: %s",
		TorPrioLow:          "Low",
		TorPrioNormal:       "Normal",
		TorPrioHigh:         "High",
		TorSkip:             "Skip",
		TabTorOverview:      "Overview & Pieces",
		TabTorFiles:         "Files",
		TabTorPeers:         "Peers & Trackers",
		TorSeeding:          "Seeding",
		TorCheckingFmt:      "Checking %d%%",
		TorFetchingMetaFmt:  "Metadata %d%%",
		TorUploadLabel:      "Upload",
		TorUploadedLabel:    "Uploaded",
		TorRatioLabel:       "Ratio",
		TorPeersSeedsFmt:    "Peers: %d (seeds: %d, known: %d)",
		TorHashLabel:        "Info hash",
		TorRecheck:          "Recheck files",
		TorCopyMagnet:       "Copy Magnet",
		TorCopiedMagnet:     "Magnet link copied",
		TorPeersHeader:      "Connected peers",
		TorTrackersHeader:   "Trackers",
		TorNoPeers:          "No connected peers",
		TorNoTrackers:       "No trackers configured (using DHT / PEX)",
		SettingsTabTorrents: "Torrents",
		SettingsTorPort:     "Listening port (0 = auto)",
		SettingsTorMaxPeers: "Max peers per torrent",
		SettingsTorUpLimit:  "Upload limit (KB/s, 0 = unlimited)",
		SettingsTorSeedRat:  "Seed until ratio (0 = stop when done)",
		SettingsTorSeedMin:  "Max seed duration (minutes)",
		SettingsTorDHT:      "Enable DHT peer discovery",
		SettingsTorPortMap:  "Automatic port mapping (UPnP / NAT-PMP)",
		SettingsTorChkDone:  "Verify piece integrity after completion",
		SettingsTorEnc:      "Protocol encryption",
		SettingsTorEncPref:  "Prefer",
		SettingsTorEncReq:   "Require",
		SettingsTorEncPlain: "Off",
		SettingsTorAssoc:    "Associate .torrent files and magnet links",
		AboutLinksClean:     "Links",
		TabTorPeersShort:    "Peers",
		CtxUpdateLink:       "Update link...",
		RefreshLinkTitle:    "Update download link",
		RefreshLinkDesc:     "If a time-limited link expired, paste a new link for the same file to continue downloading from where it stopped.",
		RefreshLinkCurrent:  "Current link",
		RefreshLinkNew:      "New link (http/https)",
		RefreshLinkHolder:   "https://...",
		RefreshLinkPaste:    "Paste",
		RefreshLinkBrowser:  "Find in browser",
		RefreshLinkApply:    "Resume download",
		RefreshLinkSuccess:  "Link updated — resuming download",
		RefreshLinkBrowserM: "Source page opened — click the download link again",
		ChangelogLoading:    "Loading changelog from GitHub...",
		ChangelogRefresh:    "Refresh",
		CtxShowQR:           "Show QR code...",
		QRModalTitle:        "QR Code",
		QRModalDesc:         "Scan with VivaZipline on Android to transfer this link",
	}

	ru := extraStrings{
		CtxRedownload:         "Скачать заново",
		CtxToggleDetails:      "Показать / скрыть детали",
		CtxDeleteFile:         "Удалить вместе с файлом",
		CtxClearCompleted:     "Очистить завершённые",
		CtxClearHistory:       "Очистить всю историю...",
		ClearHistoryTitle:     "Очистить всю историю?",
		ClearHistoryDesc:      "Удалить все записи из списка загрузок? Активные загрузки будут остановлены.",
		ClearHistoryWithFiles: "Также удалить скачанные файлы с диска",
		ClearHistoryConfirm:   "Очистить всё",
		UpdateModalTitle:      "Обновление VivaZipline",
		UpdateHide:            "Скрыть",
		UpdateVerifying:       "Проверка подписи SHA-256...",
		UpdateRetry:           "Повторить обновление",
		SettingsAutoGroup:     "Автогруппировка скачанных файлов по папкам",
		SettingsAutoGroupHint: "Автоматически раскладывать файлы по подпапкам: Архивы, Программы, Видео, Музыка, Документы, Изображения и Торренты.",
		SettingsGroupFolders:  "Папки категорий и расширения файлов",
		SettingsResetGroups:   "Сбросить",
		SettingsTabGroups:     "Группировка",
		AboutChangelogHeader:  "История версий",

		AddPickTorrent:      "Выбрать .torrent",
		AddPickTorrentDlg:   "Выберите .torrent файл",
		TorMetaTitle:        "Сводка торрента",
		TorPiecesFmt:        "%d кусков по %s",
		TorTrackersFmt:      "%d трекеров",
		TorPrivate:          "Приватный",
		TorFilesSummaryFmt:  "Выбрано файлов: %d из %d (%s)",
		TorSelectAll:        "Все",
		TorSelectNone:       "Снять",
		TorSequential:       "Последовательная загрузка (для видео)",
		TorFirstLast:        "Сначала первые и последние куски",
		TorNeedMetaWait:     "Magnet-ссылка — список файлов загрузится от пиров после запуска.",
		TorAlreadyExistsFmt: "Уже в списке: %s",
		TorPrioLow:          "Низкий",
		TorPrioNormal:       "Обычный",
		TorPrioHigh:         "Высокий",
		TorSkip:             "Пропуск",
		TabTorOverview:      "Обзор и куски",
		TabTorFiles:         "Файлы",
		TabTorPeers:         "Пиры и трекеры",
		TorSeeding:          "Раздача",
		TorCheckingFmt:      "Проверка %d%%",
		TorFetchingMetaFmt:  "Метаданные %d%%",
		TorUploadLabel:      "Отдача",
		TorUploadedLabel:    "Отдано",
		TorRatioLabel:       "Рейтинг",
		TorPeersSeedsFmt:    "Пиры: %d (сидов: %d, известно: %d)",
		TorHashLabel:        "Инфо-хеш",
		TorRecheck:          "Проверить целостность",
		TorCopyMagnet:       "Копировать Magnet",
		TorCopiedMagnet:     "Magnet-ссылка скопирована",
		TorPeersHeader:      "Подключённые пиры",
		TorTrackersHeader:   "Трекеры",
		TorNoPeers:          "Нет подключённых пиров",
		TorNoTrackers:       "Трекеры не заданы (работает DHT / PEX)",
		SettingsTabTorrents: "Торренты",
		SettingsTorPort:     "Порт входящих подключений (0 = авто)",
		SettingsTorMaxPeers: "Максимум пиров на торрент",
		SettingsTorUpLimit:  "Лимит отдачи (КБ/с, 0 = без лимита)",
		SettingsTorSeedRat:  "Раздавать до рейтинга (0 = не раздавать)",
		SettingsTorSeedMin:  "Макс. время раздачи (минут)",
		SettingsTorDHT:      "Поиск пиров без трекера (DHT)",
		SettingsTorPortMap:  "Автопроброс порта на роутере (UPnP / NAT-PMP)",
		SettingsTorChkDone:  "Проверять хэши кусков после завершения",
		SettingsTorEnc:      "Шифрование протокола",
		SettingsTorEncPref:  "Предпочитать",
		SettingsTorEncReq:   "Требовать",
		SettingsTorEncPlain: "Откл.",
		SettingsTorAssoc:    "Ассоциировать .torrent файлы и magnet-ссылки",
		AboutLinksClean:     "Ссылки",
		TabTorPeersShort:    "Пиры",
		CtxUpdateLink:       "Обновить ссылку...",
		RefreshLinkTitle:    "Обновить ссылку для продолжения",
		RefreshLinkDesc:     "Если временная ссылка истекла, вставьте новую ссылку на тот же файл — загрузка продолжится с сохранённого прогресса.",
		RefreshLinkCurrent:  "Текущая ссылка",
		RefreshLinkNew:      "Новая ссылка (http/https)",
		RefreshLinkHolder:   "https://...",
		RefreshLinkPaste:    "Вставить",
		RefreshLinkBrowser:  "Найти через браузер",
		RefreshLinkApply:    "Продолжить загрузку",
		RefreshLinkSuccess:  "Ссылка обновлена — продолжаем загрузку",
		RefreshLinkBrowserM: "Страница источника открыта — нажмите на ссылку скачивания снова",
		ChangelogLoading:    "Загрузка истории версий с GitHub...",
		ChangelogRefresh:    "Обновить",
		CtxShowQR:           "Показать QR-код...",
		QRModalTitle:        "QR-код ссылки",
		QRModalDesc:         "Отсканируйте в VivaZipline на телефоне для передачи ссылки",
	}

	packs := map[string]extraStrings{
		"en": en,
		"ru": ru,
		"uz": {
			CtxRedownload: "Qayta yuklash", CtxToggleDetails: "Tafsilotlarni koʻrsatish", CtxDeleteFile: "Fayli bilan oʻchirish",
			CtxClearCompleted: "Tayyorlarini tozalash", CtxClearHistory: "Barcha tarixni tozalash...",
			ClearHistoryTitle: "Barcha tarix tozalansinmi?", ClearHistoryDesc: "Yuklamalar roʻyxatidagi barcha yozuvlar oʻchiriladi.",
			ClearHistoryWithFiles: "Diskdagi fayllarni ham oʻchirish", ClearHistoryConfirm: "Tozalash",
			UpdateModalTitle: "VivaZipline yangilanishi", UpdateHide: "Yashirish", UpdateVerifying: "SHA-256 tekshirilmoqda...", UpdateRetry: "Qayta urinish",
			SettingsAutoGroup: "Yuklangan fayllarni jildlarga avto-guruhlash", SettingsAutoGroupHint: "Arxivlar, Dasturlar, Video, Musiqa, Hujjatlar, Rasmlar jildlariga ajratish.",
			SettingsGroupFolders: "Toifa jildlari va kengaytmalar", SettingsResetGroups: "Tiklash", SettingsTabGroups: "Guruhlash",
		},
		"tk": {
			CtxRedownload: "Täzeden ýükle", CtxToggleDetails: "Jikme-jikligi görkez", CtxDeleteFile: "Faýly bilen poz",
			CtxClearCompleted: "Tamamlananlary arassala", CtxClearHistory: "Ähli taryhy arassala...",
			ClearHistoryTitle: "Ähli taryh arassalanmalymy?", ClearHistoryDesc: "Ýükleme sanawyndaky ähli ýazgylar pozular.",
			ClearHistoryWithFiles: "Diskdäki faýllary hem poz", ClearHistoryConfirm: "Arassala",
			UpdateModalTitle: "VivaZipline täzelenmesi", UpdateHide: "Gizle", UpdateVerifying: "SHA-256 barlanýar...", UpdateRetry: "Täzeden synanyş",
			SettingsAutoGroup: "Ýüklenen faýllary bukjalara awto-toparlamak", SettingsAutoGroupHint: "Arhiwler, Programmalar, Wideo, Aýdym, Resminamalar, Suratlar boýunça bölüň.",
			SettingsGroupFolders: "Kategoriýa bukjalary we giňeltmeler", SettingsResetGroups: "Asylky ýagdaý", SettingsTabGroups: "Toparlama",
		},
		"tt": {
			CtxRedownload: "Яңадан йөкләү", CtxToggleDetails: "Тәфсиллекләрне күрсәтү", CtxDeleteFile: "Файлы белән бетерү",
			CtxClearCompleted: "Тәмамланганнарны чистарту", CtxClearHistory: "Бөтен тарихны чистарту...",
			ClearHistoryTitle: "Бөтен тарих чистартылсынмы?", ClearHistoryDesc: "Йөкләмәләр исемлегендәге барлык язмалар бетереләчәк.",
			ClearHistoryWithFiles: "Дисктагы файлларны да бетерү", ClearHistoryConfirm: "Чистарту",
			UpdateModalTitle: "VivaZipline яңартуы", UpdateHide: "Яшерү", UpdateVerifying: "SHA-256 имзасын тикшерү...", UpdateRetry: "Кабатлау",
			SettingsAutoGroup: "Файлларны папкаларга авто-төркемләү", SettingsAutoGroupHint: "Архивлар, Программалар, Видео, Музыка, Документлар папкаларына бүлү.",
			SettingsGroupFolders: "Категория папкалары һәм киңәйтмәләр", SettingsResetGroups: "Ташлау", SettingsTabGroups: "Төркемләү",
		},
		"uk": {
			CtxRedownload: "Завантажити знову", CtxToggleDetails: "Показати / сховати деталі", CtxDeleteFile: "Видалити разом із файлом",
			CtxClearCompleted: "Очистити завершені", CtxClearHistory: "Очистити всю історію...",
			ClearHistoryTitle: "Очистити всю історію?", ClearHistoryDesc: "Видалити всі записи зі списку завантажень?",
			ClearHistoryWithFiles: "Також видалити завантажені файли з диска", ClearHistoryConfirm: "Очистити",
			UpdateModalTitle: "Оновлення VivaZipline", UpdateHide: "Сховати", UpdateVerifying: "Перевірка SHA-256...", UpdateRetry: "Повторити",
			SettingsAutoGroup: "Автогрупування файлів у теки категорій", SettingsAutoGroupHint: "Архіви, Програми, Відео, Музика, Документи, Зображення, Торренти.",
			SettingsGroupFolders: "Теки категорій та розширення", SettingsResetGroups: "Скинути", SettingsTabGroups: "Групування",
		},
		"tr": {
			CtxRedownload: "Yeniden indir", CtxToggleDetails: "Ayrıntıları aç/kapat", CtxDeleteFile: "Dosyayla birlikte sil",
			CtxClearCompleted: "Tamamlananları temizle", CtxClearHistory: "Tüm geçmişi temizle...",
			ClearHistoryTitle: "Tüm geçmiş temizlensin mi?", ClearHistoryDesc: "İndirme listesindeki tüm kayıtlar kaldırılacak.",
			ClearHistoryWithFiles: "İndirilen dosyaları diskten de sil", ClearHistoryConfirm: "Temizle",
			UpdateModalTitle: "VivaZipline Güncellemesi", UpdateHide: "Gizle", UpdateVerifying: "SHA-256 doğrulanıyor...", UpdateRetry: "Yeniden dene",
			SettingsAutoGroup: "İndirilen dosyaları klasörlere otomatik grupla", SettingsAutoGroupHint: "Arşivler, Programlar, Video, Müzik, Belgeler ve Görseller klasörlerine ayırır.",
			SettingsGroupFolders: "Kategori klasörleri ve uzantılar", SettingsResetGroups: "Sıfırla", SettingsTabGroups: "Gruplama",
		},
		"de": {
			CtxRedownload: "Erneut laden", CtxToggleDetails: "Details ein-/ausblenden", CtxDeleteFile: "Mit Datei löschen",
			CtxClearCompleted: "Abgeschlossene leeren", CtxClearHistory: "Gesamten Verlauf leeren...",
			ClearHistoryTitle: "Gesamten Verlauf leeren?", ClearHistoryDesc: "Alle Einträge aus der Download-Liste entfernen?",
			ClearHistoryWithFiles: "Heruntergeladene Dateien auch von der Festplatte löschen", ClearHistoryConfirm: "Alles leeren",
			UpdateModalTitle: "VivaZipline Update", UpdateHide: "Ausblenden", UpdateVerifying: "SHA-256 wird geprüft...", UpdateRetry: "Wiederholen",
			SettingsAutoGroup: "Dateien automatisch in Kategorieordner sortieren", SettingsAutoGroupHint: "Archive, Programme, Video, Musik, Dokumente, Bilder und Torrents.",
			SettingsGroupFolders: "Kategorieordner & Dateiendungen", SettingsResetGroups: "Zurücksetzen", SettingsTabGroups: "Gruppierung",
		},
		"fr": {
			CtxRedownload: "Retélécharger", CtxToggleDetails: "Afficher/masquer détails", CtxDeleteFile: "Supprimer avec le fichier",
			CtxClearCompleted: "Effacer terminés", CtxClearHistory: "Effacer tout l'historique...",
			ClearHistoryTitle: "Effacer tout l'historique ?", ClearHistoryDesc: "Supprimer toutes les entrées de la liste ?",
			ClearHistoryWithFiles: "Supprimer aussi les fichiers téléchargés", ClearHistoryConfirm: "Tout effacer",
			UpdateModalTitle: "Mise à jour VivaZipline", UpdateHide: "Masquer", UpdateVerifying: "Vérification SHA-256...", UpdateRetry: "Réessayer",
			SettingsAutoGroup: "Regrouper les fichiers par dossiers de catégorie", SettingsAutoGroupHint: "Archives, Programmes, Vidéo, Musique, Documents, Images et Torrents.",
			SettingsGroupFolders: "Dossiers et extensions", SettingsResetGroups: "Réinitialiser", SettingsTabGroups: "Groupement",
		},
		"es": {
			CtxRedownload: "Volver a descargar", CtxToggleDetails: "Mostrar/ocultar detalles", CtxDeleteFile: "Eliminar con archivo",
			CtxClearCompleted: "Limpiar completadas", CtxClearHistory: "Borrar todo el historial...",
			ClearHistoryTitle: "¿Borrar todo el historial?", ClearHistoryDesc: "¿Eliminar todas las entradas de la lista?",
			ClearHistoryWithFiles: "Eliminar también los archivos del disco", ClearHistoryConfirm: "Borrar todo",
			UpdateModalTitle: "Actualización de VivaZipline", UpdateHide: "Ocultar", UpdateVerifying: "Verificando SHA-256...", UpdateRetry: "Reintentar",
			SettingsAutoGroup: "Agrupar automáticamente por carpetas", SettingsAutoGroupHint: "Archivos, Programas, Video, Música, Documentos, Imágenes y Torrents.",
			SettingsGroupFolders: "Carpetas de categoría y extensiones", SettingsResetGroups: "Restablecer", SettingsTabGroups: "Agrupación",
		},
		"zh": {
			CtxRedownload: "重新下载", CtxToggleDetails: "切换详情面板", CtxDeleteFile: "连同文件一起删除",
			CtxClearCompleted: "清除已完成", CtxClearHistory: "清空全部历史...",
			ClearHistoryTitle: "确认清空全部历史？", ClearHistoryDesc: "将从下载列表中移除所有记录并停止活动任务。",
			ClearHistoryWithFiles: "同时删除磁盘上的已下载文件", ClearHistoryConfirm: "全部清空",
			UpdateModalTitle: "VivaZipline 更新", UpdateHide: "隐藏", UpdateVerifying: "正在验证 SHA-256...", UpdateRetry: "重试更新",
			SettingsAutoGroup: "按文件类型自动分组到分类文件夹", SettingsAutoGroupHint: "自动分类到压缩包、程序、视频、音乐、文档、图片与种子目录。",
			SettingsGroupFolders: "分类文件夹与扩展名", SettingsResetGroups: "恢复默认", SettingsTabGroups: "自动分组",
		},
		"ja": {
			CtxRedownload: "再ダウンロード", CtxToggleDetails: "詳細の表示切替", CtxDeleteFile: "ファイルも削除",
			CtxClearCompleted: "完了済みを消去", CtxClearHistory: "すべての履歴を消去...",
			ClearHistoryTitle: "すべての履歴を消去しますか？", ClearHistoryDesc: "ダウンロード一覧からすべての項目を削除します。",
			ClearHistoryWithFiles: "ディスク上のファイルも削除する", ClearHistoryConfirm: "すべて消去",
			UpdateModalTitle: "VivaZipline アップデート", UpdateHide: "隠す", UpdateVerifying: "SHA-256 を検証中...", UpdateRetry: "再試行",
			SettingsAutoGroup: "ダウンロードをカテゴリフォルダへ自動整理", SettingsAutoGroupHint: "アーカイブ、プログラム、動画、音楽、ドキュメント等に自動振分します。",
			SettingsGroupFolders: "カテゴリフォルダと拡張子", SettingsResetGroups: "リセット", SettingsTabGroups: "自動整理",
		},
		"ar": {
			CtxRedownload: "إعادة التنزيل", CtxToggleDetails: "إظهار/إخفاء التفاصيل", CtxDeleteFile: "حذف مع الملف",
			CtxClearCompleted: "مسح المكتمل", CtxClearHistory: "مسح كل السجل...",
			ClearHistoryTitle: "مسح كل السجل؟", ClearHistoryDesc: "هل تريد إزالة جميع العناصر من قائمة التنزيلات؟",
			ClearHistoryWithFiles: "حذف الملفات المحمّلة من القرص أيضاً", ClearHistoryConfirm: "مسح الكل",
			UpdateModalTitle: "تحديث VivaZipline", UpdateHide: "إخفاء", UpdateVerifying: "جارٍ التحقق من SHA-256...", UpdateRetry: "إعادة المحاولة",
			SettingsAutoGroup: "تجميع الملفات تلقائياً في مجلدات", SettingsAutoGroupHint: "تصنيف الملفات إلى الأرشيفات والبرامج والفيديو والموسيقى والمستندات.",
			SettingsGroupFolders: "مجلدات التصنيف والامتدادات", SettingsResetGroups: "إعادة تعيين", SettingsTabGroups: "التجميع",
		},
	}

	for code, p := range langPacks {
		if p == nil {
			continue
		}
		ex, ok := packs[code]
		if !ok {
			ex = en
		}
		p.CtxRedownload = ex.CtxRedownload
		p.CtxToggleDetails = ex.CtxToggleDetails
		p.CtxDeleteFile = ex.CtxDeleteFile
		p.CtxClearCompleted = ex.CtxClearCompleted
		p.CtxClearHistory = ex.CtxClearHistory
		p.CtxPauseAll = p.TrayPauseAll
		p.CtxResumeAll = p.TrayResumeAll
		p.ClearHistoryTitle = ex.ClearHistoryTitle
		p.ClearHistoryDesc = ex.ClearHistoryDesc
		p.ClearHistoryWithFiles = ex.ClearHistoryWithFiles
		p.ClearHistoryConfirm = ex.ClearHistoryConfirm
		p.UpdateModalTitle = ex.UpdateModalTitle
		p.UpdateHide = ex.UpdateHide
		p.UpdateVerifying = ex.UpdateVerifying
		p.UpdateRetry = ex.UpdateRetry
		p.SettingsAutoGroup = ex.SettingsAutoGroup
		p.SettingsAutoGroupHint = ex.SettingsAutoGroupHint
		p.SettingsGroupFolders = ex.SettingsGroupFolders
		p.SettingsResetGroups = ex.SettingsResetGroups
		p.SettingsTabGroups = ex.SettingsTabGroups
		if ex.AboutChangelogHeader != "" {
			p.AboutChangelogHeader = ex.AboutChangelogHeader
		} else {
			p.AboutChangelogHeader = en.AboutChangelogHeader
		}

		// Populate torrent UI strings with fallback to English for languages that only override subset.
		pick := func(v, fallback string) string {
			if v != "" {
				return v
			}
			return fallback
		}
		p.AddPickTorrent = pick(ex.AddPickTorrent, en.AddPickTorrent)
		p.AddPickTorrentDlg = pick(ex.AddPickTorrentDlg, en.AddPickTorrentDlg)
		p.TorMetaTitle = pick(ex.TorMetaTitle, en.TorMetaTitle)
		p.TorPiecesFmt = pick(ex.TorPiecesFmt, en.TorPiecesFmt)
		p.TorTrackersFmt = pick(ex.TorTrackersFmt, en.TorTrackersFmt)
		p.TorPrivate = pick(ex.TorPrivate, en.TorPrivate)
		p.TorFilesSummaryFmt = pick(ex.TorFilesSummaryFmt, en.TorFilesSummaryFmt)
		p.TorSelectAll = pick(ex.TorSelectAll, en.TorSelectAll)
		p.TorSelectNone = pick(ex.TorSelectNone, en.TorSelectNone)
		p.TorSequential = pick(ex.TorSequential, en.TorSequential)
		p.TorFirstLast = pick(ex.TorFirstLast, en.TorFirstLast)
		p.TorNeedMetaWait = pick(ex.TorNeedMetaWait, en.TorNeedMetaWait)
		p.TorAlreadyExistsFmt = pick(ex.TorAlreadyExistsFmt, en.TorAlreadyExistsFmt)
		p.TorPrioLow = pick(ex.TorPrioLow, en.TorPrioLow)
		p.TorPrioNormal = pick(ex.TorPrioNormal, en.TorPrioNormal)
		p.TorPrioHigh = pick(ex.TorPrioHigh, en.TorPrioHigh)
		p.TorSkip = pick(ex.TorSkip, en.TorSkip)
		p.TabTorOverview = pick(ex.TabTorOverview, en.TabTorOverview)
		p.TabTorFiles = pick(ex.TabTorFiles, en.TabTorFiles)
		p.TabTorPeers = pick(ex.TabTorPeers, en.TabTorPeers)
		p.TorSeeding = pick(ex.TorSeeding, en.TorSeeding)
		p.TorCheckingFmt = pick(ex.TorCheckingFmt, en.TorCheckingFmt)
		p.TorFetchingMetaFmt = pick(ex.TorFetchingMetaFmt, en.TorFetchingMetaFmt)
		p.TorUploadLabel = pick(ex.TorUploadLabel, en.TorUploadLabel)
		p.TorUploadedLabel = pick(ex.TorUploadedLabel, en.TorUploadedLabel)
		p.TorRatioLabel = pick(ex.TorRatioLabel, en.TorRatioLabel)
		p.TorPeersSeedsFmt = pick(ex.TorPeersSeedsFmt, en.TorPeersSeedsFmt)
		p.TorHashLabel = pick(ex.TorHashLabel, en.TorHashLabel)
		p.TorRecheck = pick(ex.TorRecheck, en.TorRecheck)
		p.TorCopyMagnet = pick(ex.TorCopyMagnet, en.TorCopyMagnet)
		p.TorCopiedMagnet = pick(ex.TorCopiedMagnet, en.TorCopiedMagnet)
		p.TorPeersHeader = pick(ex.TorPeersHeader, en.TorPeersHeader)
		p.TorTrackersHeader = pick(ex.TorTrackersHeader, en.TorTrackersHeader)
		p.TorNoPeers = pick(ex.TorNoPeers, en.TorNoPeers)
		p.TorNoTrackers = pick(ex.TorNoTrackers, en.TorNoTrackers)
		p.SettingsTabTorrents = pick(ex.SettingsTabTorrents, en.SettingsTabTorrents)
		p.SettingsTorPort = pick(ex.SettingsTorPort, en.SettingsTorPort)
		p.SettingsTorMaxPeers = pick(ex.SettingsTorMaxPeers, en.SettingsTorMaxPeers)
		p.SettingsTorUpLimit = pick(ex.SettingsTorUpLimit, en.SettingsTorUpLimit)
		p.SettingsTorSeedRat = pick(ex.SettingsTorSeedRat, en.SettingsTorSeedRat)
		p.SettingsTorSeedMin = pick(ex.SettingsTorSeedMin, en.SettingsTorSeedMin)
		p.SettingsTorDHT = pick(ex.SettingsTorDHT, en.SettingsTorDHT)
		p.SettingsTorPortMap = pick(ex.SettingsTorPortMap, en.SettingsTorPortMap)
		p.SettingsTorChkDone = pick(ex.SettingsTorChkDone, en.SettingsTorChkDone)
		p.SettingsTorEnc = pick(ex.SettingsTorEnc, en.SettingsTorEnc)
		p.SettingsTorEncPref = pick(ex.SettingsTorEncPref, en.SettingsTorEncPref)
		p.SettingsTorEncReq = pick(ex.SettingsTorEncReq, en.SettingsTorEncReq)
		p.SettingsTorEncPlain = pick(ex.SettingsTorEncPlain, en.SettingsTorEncPlain)
		p.SettingsTorAssoc = pick(ex.SettingsTorAssoc, en.SettingsTorAssoc)
		if ex.AboutLinksClean != "" {
			p.AboutLinksHeader = ex.AboutLinksClean
		}
		p.TabTorPeersShort = pick(ex.TabTorPeersShort, en.TabTorPeersShort)
		p.CtxUpdateLink = pick(ex.CtxUpdateLink, en.CtxUpdateLink)
		p.RefreshLinkTitle = pick(ex.RefreshLinkTitle, en.RefreshLinkTitle)
		p.RefreshLinkDesc = pick(ex.RefreshLinkDesc, en.RefreshLinkDesc)
		p.RefreshLinkCurrent = pick(ex.RefreshLinkCurrent, en.RefreshLinkCurrent)
		p.RefreshLinkNew = pick(ex.RefreshLinkNew, en.RefreshLinkNew)
		p.RefreshLinkHolder = pick(ex.RefreshLinkHolder, en.RefreshLinkHolder)
		p.RefreshLinkPaste = pick(ex.RefreshLinkPaste, en.RefreshLinkPaste)
		p.RefreshLinkBrowser = pick(ex.RefreshLinkBrowser, en.RefreshLinkBrowser)
		p.RefreshLinkApply = pick(ex.RefreshLinkApply, en.RefreshLinkApply)
		p.RefreshLinkSuccess = pick(ex.RefreshLinkSuccess, en.RefreshLinkSuccess)
		p.RefreshLinkBrowserMsg = pick(ex.RefreshLinkBrowserM, en.RefreshLinkBrowserM)
		p.ChangelogLoading = pick(ex.ChangelogLoading, en.ChangelogLoading)
		p.ChangelogRefresh = pick(ex.ChangelogRefresh, en.ChangelogRefresh)
		p.CtxShowQR = pick(ex.CtxShowQR, en.CtxShowQR)
		p.QRModalTitle = pick(ex.QRModalTitle, en.QRModalTitle)
		p.QRModalDesc = pick(ex.QRModalDesc, en.QRModalDesc)
	}
}
