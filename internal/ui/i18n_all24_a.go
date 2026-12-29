package ui

type fullPackExtra struct {
	// History, updates & auto-grouping
	CtxRedownload, CtxToggleDetails, CtxDeleteFile            string
	CtxClearCompleted, CtxClearHistory                        string
	ClearHistoryTitle, ClearHistoryDesc, ClearHistoryWithFile string
	ClearHistoryConfirm                                       string
	UpdateModalTitle, UpdateHide, UpdateVerifying, UpdRetry   string
	SettingsAutoGroup, SettingsAutoGroupHint                  string
	SettingsGroupFolders, SettingsResetGroups, SettingsTabGrp string
	AboutChangelogHeader, AboutLinksHeader, TabTorPeersShort  string
	// Torrents
	AddPickTorrent, AddPickTorrentDlg                          string
	TorMetaTitle, TorPiecesFmt, TorTrackersFmt, TorPrivate     string
	TorFilesSummaryFmt, TorSelectAll, TorSelectNone            string
	TorSequential, TorFirstLast, TorNeedMetaWait, TorExistsFmt string
	TorPrioLow, TorPrioNormal, TorPrioHigh, TorSkip            string
	TabTorOverview, TabTorFiles, TabTorPeers                   string
	TorSeeding, TorCheckingFmt, TorFetchingMetaFmt             string
	TorUploadLabel, TorUploadedLabel, TorRatioLabel            string
	TorPeersSeedsFmt, TorHashLabel, TorRecheck, TorCopyMagnet  string
	TorCopiedMagnet, TorPeersHeader, TorTrackersHeader         string
	TorNoPeers, TorNoTrackers, SettingsTabTorrents             string
	SettingsTorPort, SettingsTorMaxPeers, SettingsTorUpLimit   string
	SettingsTorSeedRat, SettingsTorSeedMin                     string
	SettingsTorDHT, SettingsTorPortMap, SettingsTorChkDone     string
	SettingsTorEnc, SettingsTorEncPref, SettingsTorEncReq      string
	SettingsTorEncPlain, SettingsTorAssoc                      string
	// Refresh link, changelog & QR
	CtxUpdateLink, RefreshLinkTitle, RefreshLinkDesc         string
	RefreshLinkCurrent, RefreshLinkNew, RefreshLinkPaste     string
	RefreshLinkBrowser, RefreshLinkApply, RefreshLinkSuccess string
	RefreshLinkBrowserM, ChangelogLoading, ChangelogRefresh  string
	CtxShowQR, QRModalTitle, QRModalDesc                     string
	// Palette, Cloud, Grabber, Queues, Profiles, Quotas, Automation
	CmdPaletteTitle, CmdPaletteHint, CmdPaletteEmpty                            string
	CmdGroupActions, CmdGroupProfiles, CmdGroupDownloads                        string
	AddCloudHeaderFmt, AddCloudMoreNote, AddErrInvalidURL                       string
	GrabSiteTitle, GrabSiteDesc, GrabLinksTitle                                 string
	GrabScopeSite, GrabScopeDomain, GrabScopeFolder                             string
	GrabDepthLabel, GrabMaxPagesLabel, GrabExtsLabel                            string
	GrabKeepDirs, GrabRobots, GrabSitemap                                       string
	GrabStartScan, GrabStopScan, GrabResumeScan, GrabStatsFmt                   string
	GrabFilterSearch, GrabDownloadSelFmt, GrabSaveProject                       string
	GrabProjectsHeader, GrabRunProject, GrabErrNoSelection                      string
	GrabCatAll, GrabCatMusic, GrabCatImages, GrabCatDocs, GrabCatProgs, GrabArc string
	GrabIntroTitle, GrabStepGuide, GrabAdvancedOpts, GrabNoFilesFound           string
	CtxUnpackNow, CtxScanNow, CtxMoveFolder, CtxMoveQueue                       string
	CtxMoveUp, CtxMoveDown, CtxImport, CtxExportJSON, CtxExportLn               string
	ImportSuccessFmt, ExportSuccessFmt                                          string
	UnpackStartedToast, ScanStartedToast, MoveFolderTitle, MoveOk               string
	PopconfirmDeleteTitle, PopconfirmDeleteDesc, PopconfirmConfirm              string
	ProfileHeader, ProfileAuto, QuotaHeader, QuotaCarryOn                       string
	PlanFreeHoursActive, PlanMeteredLabel                                       string
	QueueNewTitle, QueueNewPlaceholder, QueueCreateBtn, QStartAll               string
	DetailConnsLabel, DetailSpeedLimitLabel                                     string
	TorStopSharing, TorShareAgain, TorCustomLimits                              string
	TorTrackersEdit, TorTrackersSave, TorTrackersPlaceholder                    string
	TorTrackersSaved, TorShareToggled, BridgeHoverDesc                          string
	SettingsTabQueues, SettingsStartPaused, SettingsEarlyStart                  string
	SettingsChecksums, SettingsAutoRefresh, SettingsUnpackOn                    string
	SettingsUnpackDelete, SettingsScanOn, SettingsScanProgram                   string
	SettingsScanArgs, SettingsSoundsOn, SettingsSkipSites                       string
	SettingsSkipSitesHint, SettingsPlanFreeOn, SettingsPlanStart                string
	SettingsPlanEnd, SettingsPlanMetered, SettingsQuotaLimitMB                  string
	SettingsMultiNetMode, SettingsKeyBypass                                     string
	ExtGuideStepTitle1, ExtGuideStepTitle2, ExtGuideStepTitle3                  string
}

func applyFullPackExtra(code string, v fullPackExtra) {
	p := langPacks[code]
	if p == nil {
		return
	}
	p.CtxRedownload = v.CtxRedownload
	p.CtxToggleDetails = v.CtxToggleDetails
	p.CtxDeleteFile = v.CtxDeleteFile
	p.CtxClearCompleted = v.CtxClearCompleted
	p.CtxClearHistory = v.CtxClearHistory
	p.ClearHistoryTitle = v.ClearHistoryTitle
	p.ClearHistoryDesc = v.ClearHistoryDesc
	p.ClearHistoryWithFiles = v.ClearHistoryWithFile
	p.ClearHistoryConfirm = v.ClearHistoryConfirm
	p.UpdateModalTitle = v.UpdateModalTitle
	p.UpdateHide = v.UpdateHide
	p.UpdateVerifying = v.UpdateVerifying
	p.UpdateRetry = v.UpdRetry
	p.SettingsAutoGroup = v.SettingsAutoGroup
	p.SettingsAutoGroupHint = v.SettingsAutoGroupHint
	p.SettingsGroupFolders = v.SettingsGroupFolders
	p.SettingsResetGroups = v.SettingsResetGroups
	p.SettingsTabGroups = v.SettingsTabGrp
	p.AboutChangelogHeader = v.AboutChangelogHeader
	p.AboutLinksHeader = v.AboutLinksHeader
	p.TabTorPeersShort = v.TabTorPeersShort
	p.AddPickTorrent = v.AddPickTorrent
	p.AddPickTorrentDlg = v.AddPickTorrentDlg
	p.TorMetaTitle = v.TorMetaTitle
	p.TorPiecesFmt = v.TorPiecesFmt
	p.TorTrackersFmt = v.TorTrackersFmt
	p.TorPrivate = v.TorPrivate
	p.TorFilesSummaryFmt = v.TorFilesSummaryFmt
	p.TorSelectAll = v.TorSelectAll
	p.TorSelectNone = v.TorSelectNone
	p.TorSequential = v.TorSequential
	p.TorFirstLast = v.TorFirstLast
	p.TorNeedMetaWait = v.TorNeedMetaWait
	p.TorAlreadyExistsFmt = v.TorExistsFmt
	p.TorPrioLow = v.TorPrioLow
	p.TorPrioNormal = v.TorPrioNormal
	p.TorPrioHigh = v.TorPrioHigh
	p.TorSkip = v.TorSkip
	p.TabTorOverview = v.TabTorOverview
	p.TabTorFiles = v.TabTorFiles
	p.TabTorPeers = v.TabTorPeers
	p.TorSeeding = v.TorSeeding
	p.TorCheckingFmt = v.TorCheckingFmt
	p.TorFetchingMetaFmt = v.TorFetchingMetaFmt
	p.TorUploadLabel = v.TorUploadLabel
	p.TorUploadedLabel = v.TorUploadedLabel
	p.TorRatioLabel = v.TorRatioLabel
	p.TorPeersSeedsFmt = v.TorPeersSeedsFmt
	p.TorHashLabel = v.TorHashLabel
	p.TorRecheck = v.TorRecheck
	p.TorCopyMagnet = v.TorCopyMagnet
	p.TorCopiedMagnet = v.TorCopiedMagnet
	p.TorPeersHeader = v.TorPeersHeader
	p.TorTrackersHeader = v.TorTrackersHeader
	p.TorNoPeers = v.TorNoPeers
	p.TorNoTrackers = v.TorNoTrackers
	p.SettingsTabTorrents = v.SettingsTabTorrents
	p.SettingsTorPort = v.SettingsTorPort
	p.SettingsTorMaxPeers = v.SettingsTorMaxPeers
	p.SettingsTorUpLimit = v.SettingsTorUpLimit
	p.SettingsTorSeedRat = v.SettingsTorSeedRat
	p.SettingsTorSeedMin = v.SettingsTorSeedMin
	p.SettingsTorDHT = v.SettingsTorDHT
	p.SettingsTorPortMap = v.SettingsTorPortMap
	p.SettingsTorChkDone = v.SettingsTorChkDone
	p.SettingsTorEnc = v.SettingsTorEnc
	p.SettingsTorEncPref = v.SettingsTorEncPref
	p.SettingsTorEncReq = v.SettingsTorEncReq
	p.SettingsTorEncPlain = v.SettingsTorEncPlain
	p.SettingsTorAssoc = v.SettingsTorAssoc
	p.CtxUpdateLink = v.CtxUpdateLink
	p.RefreshLinkTitle = v.RefreshLinkTitle
	p.RefreshLinkDesc = v.RefreshLinkDesc
	p.RefreshLinkCurrent = v.RefreshLinkCurrent
	p.RefreshLinkNew = v.RefreshLinkNew
	p.RefreshLinkPaste = v.RefreshLinkPaste
	p.RefreshLinkBrowser = v.RefreshLinkBrowser
	p.RefreshLinkApply = v.RefreshLinkApply
	p.RefreshLinkSuccess = v.RefreshLinkSuccess
	p.RefreshLinkBrowserMsg = v.RefreshLinkBrowserM
	p.ChangelogLoading = v.ChangelogLoading
	p.ChangelogRefresh = v.ChangelogRefresh
	p.CtxShowQR = v.CtxShowQR
	p.QRModalTitle = v.QRModalTitle
	p.QRModalDesc = v.QRModalDesc
	p.CmdPaletteTitle = v.CmdPaletteTitle
	p.CmdPaletteHint = v.CmdPaletteHint
	p.CmdPaletteEmpty = v.CmdPaletteEmpty
	p.CmdGroupActions = v.CmdGroupActions
	p.CmdGroupProfiles = v.CmdGroupProfiles
	p.CmdGroupDownloads = v.CmdGroupDownloads
	p.AddCloudHeaderFmt = v.AddCloudHeaderFmt
	p.AddCloudMoreNote = v.AddCloudMoreNote
	p.AddErrInvalidURL = v.AddErrInvalidURL
	p.GrabSiteTitle = v.GrabSiteTitle
	p.GrabSiteDesc = v.GrabSiteDesc
	p.GrabLinksTitle = v.GrabLinksTitle
	p.GrabScopeSite = v.GrabScopeSite
	p.GrabScopeDomain = v.GrabScopeDomain
	p.GrabScopeFolder = v.GrabScopeFolder
	p.GrabDepthLabel = v.GrabDepthLabel
	p.GrabMaxPagesLabel = v.GrabMaxPagesLabel
	p.GrabExtsLabel = v.GrabExtsLabel
	p.GrabKeepDirs = v.GrabKeepDirs
	p.GrabRobots = v.GrabRobots
	p.GrabSitemap = v.GrabSitemap
	p.GrabStartScan = v.GrabStartScan
	p.GrabStopScan = v.GrabStopScan
	p.GrabResumeScan = v.GrabResumeScan
	p.GrabStatsFmt = v.GrabStatsFmt
	p.GrabFilterSearch = v.GrabFilterSearch
	p.GrabDownloadSelFmt = v.GrabDownloadSelFmt
	p.GrabSaveProject = v.GrabSaveProject
	p.GrabProjectsHeader = v.GrabProjectsHeader
	p.GrabRunProject = v.GrabRunProject
	p.GrabErrNoSelection = v.GrabErrNoSelection
	p.GrabCatAll = v.GrabCatAll
	p.GrabCatMusic = v.GrabCatMusic
	p.GrabCatImages = v.GrabCatImages
	p.GrabCatDocs = v.GrabCatDocs
	p.GrabCatPrograms = v.GrabCatProgs
	p.GrabCatArchives = v.GrabArc
	p.GrabIntroTitle = v.GrabIntroTitle
	p.GrabStepGuide = v.GrabStepGuide
	p.GrabAdvancedOpts = v.GrabAdvancedOpts
	p.GrabNoFilesFound = v.GrabNoFilesFound
	p.CtxUnpackNow = v.CtxUnpackNow
	p.CtxScanNow = v.CtxScanNow
	p.CtxMoveFolder = v.CtxMoveFolder
	p.CtxMoveQueue = v.CtxMoveQueue
	p.CtxMoveUp = v.CtxMoveUp
	p.CtxMoveDown = v.CtxMoveDown
	p.CtxImport = v.CtxImport
	p.CtxExportJSON = v.CtxExportJSON
	p.CtxExportLinks = v.CtxExportLn
	p.ImportSuccessFmt = v.ImportSuccessFmt
	p.ExportSuccessFmt = v.ExportSuccessFmt
	p.UnpackStartedToast = v.UnpackStartedToast
	p.ScanStartedToast = v.ScanStartedToast
	p.MoveFolderTitle = v.MoveFolderTitle
	p.MoveSuccessToast = v.MoveOk
	p.PopconfirmDeleteTitle = v.PopconfirmDeleteTitle
	p.PopconfirmDeleteDesc = v.PopconfirmDeleteDesc
	p.PopconfirmConfirm = v.PopconfirmConfirm
	p.ProfileHeader = v.ProfileHeader
	p.ProfileAuto = v.ProfileAuto
	p.QuotaHeader = v.QuotaHeader
	p.QuotaCarryOn = v.QuotaCarryOn
	p.PlanFreeHoursActive = v.PlanFreeHoursActive
	p.PlanMeteredLabel = v.PlanMeteredLabel
	p.QueueNewTitle = v.QueueNewTitle
	p.QueueNewPlaceholder = v.QueueNewPlaceholder
	p.QueueCreateBtn = v.QueueCreateBtn
	p.QueueStartAll = v.QStartAll
	p.DetailConnsLabel = v.DetailConnsLabel
	p.DetailSpeedLimitLabel = v.DetailSpeedLimitLabel
	p.TorStopSharing = v.TorStopSharing
	p.TorShareAgain = v.TorShareAgain
	p.TorCustomLimits = v.TorCustomLimits
	p.TorTrackersEdit = v.TorTrackersEdit
	p.TorTrackersSave = v.TorTrackersSave
	p.TorTrackersPlaceholder = v.TorTrackersPlaceholder
	p.TorTrackersSaved = v.TorTrackersSaved
	p.TorShareToggled = v.TorShareToggled
	p.BridgeHoverDesc = v.BridgeHoverDesc
	p.SettingsTabQueues = v.SettingsTabQueues
	p.SettingsStartPaused = v.SettingsStartPaused
	p.SettingsEarlyStart = v.SettingsEarlyStart
	p.SettingsChecksums = v.SettingsChecksums
	p.SettingsAutoRefresh = v.SettingsAutoRefresh
	p.SettingsUnpackOn = v.SettingsUnpackOn
	p.SettingsUnpackDelete = v.SettingsUnpackDelete
	p.SettingsScanOn = v.SettingsScanOn
	p.SettingsScanProgram = v.SettingsScanProgram
	p.SettingsScanArgs = v.SettingsScanArgs
	p.SettingsSoundsOn = v.SettingsSoundsOn
	p.SettingsSkipSites = v.SettingsSkipSites
	p.SettingsSkipSitesHint = v.SettingsSkipSitesHint
	p.SettingsPlanFreeOn = v.SettingsPlanFreeOn
	p.SettingsPlanStart = v.SettingsPlanStart
	p.SettingsPlanEnd = v.SettingsPlanEnd
	p.SettingsPlanMetered = v.SettingsPlanMetered
	p.SettingsQuotaLimitMB = v.SettingsQuotaLimitMB
	p.SettingsMultiNetMode = v.SettingsMultiNetMode
	p.SettingsKeyBypass = v.SettingsKeyBypass
	p.ExtGuideStepTitle1 = v.ExtGuideStepTitle1
	p.ExtGuideStepTitle2 = v.ExtGuideStepTitle2
	p.ExtGuideStepTitle3 = v.ExtGuideStepTitle3
}

func registerAll24PacksA() {
	apply := applyFullPackExtra
	apply("uz", fullPackExtra{
		CtxRedownload: "Qayta yuklash", CtxToggleDetails: "Tafsilotlarni koʻrsatish", CtxDeleteFile: "Fayli bilan oʻchirish",
		CtxClearCompleted: "Tayyorlarini tozalash", CtxClearHistory: "Barcha tarixni tozalash...",
		ClearHistoryTitle: "Barcha tarix tozalansinmi?", ClearHistoryDesc: "Yuklamalar roʻyxatidagi barcha yozuvlar oʻchiriladi.",
		ClearHistoryWithFile: "Diskdagi fayllarni ham oʻchirish", ClearHistoryConfirm: "Tozalash",
		UpdateModalTitle: "VivaZipline yangilanishi", UpdateHide: "Yashirish", UpdateVerifying: "SHA-256 tekshirilmoqda...", UpdRetry: "Qayta urinish",
		SettingsAutoGroup: "Yuklangan fayllarni jildlarga avto-guruhlash", SettingsAutoGroupHint: "Arxivlar, Dasturlar, Video, Musiqa, Hujjatlar va Rasmlar jildlariga ajratish.",
		SettingsGroupFolders: "Toifa jildlari va kengaytmalar", SettingsResetGroups: "Tiklash", SettingsTabGrp: "Guruhlash",
		AboutChangelogHeader: "Versiyalar tarixi", AboutLinksHeader: "Havolalar", TabTorPeersShort: "Pirlar",
		AddPickTorrent: ".torrent tanlash", AddPickTorrentDlg: ".torrent faylini tanlang",
		TorMetaTitle: "Torrent maʼlumotlari", TorPiecesFmt: "%d qism (%s)", TorTrackersFmt: "%d treker", TorPrivate: "Shaxsiy",
		TorFilesSummaryFmt: "Tanlandi: %d / %d (%s)", TorSelectAll: "Barchasi", TorSelectNone: "Bekor",
		TorSequential: "Ketma-ket yuklash (video uchun)", TorFirstLast: "Avval birinchi va oxirgi qismlar", TorNeedMetaWait: "Magnet — fayllar roʻyxati pirlardan olinmoqda.",
		TorExistsFmt: "Roʻyxatda mavjud: %s", TorPrioLow: "Past", TorPrioNormal: "Oddiy", TorPrioHigh: "Yuqori", TorSkip: "Oʻtkazish",
		TabTorOverview: "Umumiy", TabTorFiles: "Fayllar", TabTorPeers: "Pirlar va trekerlar",
		TorSeeding: "Tarqatilmoqda", TorCheckingFmt: "Tekshiruv %d%%", TorFetchingMetaFmt: "Metamaʼlumot %d%%",
		TorUploadLabel: "Uzatish", TorUploadedLabel: "Uzatildi", TorRatioLabel: "Reyting",
		TorPeersSeedsFmt: "Pirlar: %d (sidlar: %d, maʼlum: %d)", TorHashLabel: "Info-xesh", TorRecheck: "Butunlikni tekshirish",
		TorCopyMagnet: "Magnet nusxalash", TorCopiedMagnet: "Magnet havola nusxalandi", TorPeersHeader: "Ulangan pirlar", TorTrackersHeader: "Trekerlar",
		TorNoPeers: "Ulangan pirlar yoʻq", TorNoTrackers: "Trekerlar belgilanmagan (DHT ishlayapti)", SettingsTabTorrents: "Torrentlar",
		SettingsTorPort: "Kirish porti (0 = avto)", SettingsTorMaxPeers: "Har torrent uchun maks. pir", SettingsTorUpLimit: "Uzatish limiti (KB/s, 0 = cheksiz)",
		SettingsTorSeedRat: "Tarqatish reytingi (0 = toʻxtatish)", SettingsTorSeedMin: "Maks. tarqatish vaqti (daq)", SettingsTorDHT: "Trekerlarsiz qidiruv (DHT)",
		SettingsTorPortMap: "Router portini avto-ochish (UPnP)", SettingsTorChkDone: "Tugagach xeshni tekshirish", SettingsTorEnc: "Protokol shifrlash",
		SettingsTorEncPref: "Afzal", SettingsTorEncReq: "Majburiy", SettingsTorEncPlain: "Oʻchirilgan", SettingsTorAssoc: ".torrent va magnet havolalarni biriktirish",
		CtxUpdateLink: "Havolani yangilash...", RefreshLinkTitle: "Yuklash havolasini yangilash", RefreshLinkDesc: "Muddati tugagan havola oʻrniga yangisini kiriting.",
		RefreshLinkCurrent: "Joriy havola", RefreshLinkNew: "Yangi havola (http/https)", RefreshLinkPaste: "Qoʻyish", RefreshLinkBrowser: "Brauzerdan topish",
		RefreshLinkApply: "Davom ettirish", RefreshLinkSuccess: "Havola yangilandi — yuklash davom etmoqda", RefreshLinkBrowserM: "Sahifa ochildi — havolani qayta bosing",
		ChangelogLoading: "GitHub’dan versiyalar tarixi yuklanmoqda...", ChangelogRefresh: "Yangilash", CtxShowQR: "QR-kodni koʻrsatish...",
		QRModalTitle: "QR-kod", QRModalDesc: "Telefonga oʻtkazish uchun VivaZipline orqali skanerlang",
		CmdPaletteTitle: "Buyruqlar palitrasi", CmdPaletteHint: "Buyruq, profil yoki yuklamani qidiring...", CmdPaletteEmpty: "Mos keluvchi buyruq topilmadi",
		CmdGroupActions: "Amallar", CmdGroupProfiles: "Trafik profillari", CmdGroupDownloads: "Yuklamalar",
		AddCloudHeaderFmt: "%s bulutli jild • %d fayl", AddCloudMoreNote: "Qisman roʻyxat koʻrsatilmoqda", AddErrInvalidURL: "Toʻgʻri HTTP/HTTPS/FTP yoki magnet havola kiriting",
		GrabSiteTitle: "Sayt grabberi", GrabSiteDesc: "Saytni skanerlang yoki sahifadagi fayllarni tanlab yuklang.", GrabLinksTitle: "Sahifa havolalari",
		GrabScopeSite: "Shu sayt", GrabScopeDomain: "Domen", GrabScopeFolder: "Jild", GrabDepthLabel: "Chuqurlik", GrabMaxPagesLabel: "Maks. sahifa", GrabExtsLabel: "Kengaytmalar",
		GrabKeepDirs: "Sayt jild tuzilmasini saqlash", GrabRobots: "robots.txt ga amal qilish", GrabSitemap: "sitemap.xml ni oʻqish",
		GrabStartScan: "Skanerlash", GrabStopScan: "Toʻxtatish", GrabResumeScan: "Davom ettirish", GrabStatsFmt: "Sahifalar: %d • Topildi: %d • Navbatda: %d",
		GrabFilterSearch: "Fayllarni filtrlash...", GrabDownloadSelFmt: "Yuklash (%d)", GrabSaveProject: "Loyihani saqlash",
		GrabProjectsHeader: "Saqlangan grabber loyihalari", GrabRunProject: "Ishga tushirish", GrabErrNoSelection: "Kamida bitta fayl tanlang",
		GrabCatAll: "Barchasi", GrabCatMusic: "Musiqa", GrabCatImages: "Rasmlar", GrabCatDocs: "Hujjatlar", GrabCatProgs: "Dasturlar", GrabArc: "Arxivlar",
		GrabIntroTitle: "Sayt grabberi qanday ishlaydi", GrabStepGuide: "1. Sahifa havolasini kiriting  •  2. Skanerlashni bosing  •  3. Kerakli fayllarni belgilab yuklab oling.",
		GrabAdvancedOpts: "Qoʻshimcha sozlamalar", GrabNoFilesFound: "Tanlangan filtr boʻyicha bu sahifada fayl topilmadi.",
		CtxUnpackNow: "Arxivni hozir ochish", CtxScanNow: "Antivirus bilan tekshirish", CtxMoveFolder: "Jildga koʻchirish...",
		CtxMoveQueue: "Navbatga oʻtkazish", CtxMoveUp: "Yuqoriga", CtxMoveDown: "Pastga", CtxImport: "Roʻyxatni import qilish...",
		CtxExportJSON: "Eksport (JSON)...", CtxExportLn: "Havolalarni eksport (.txt)...", ImportSuccessFmt: "%d ta havola import qilindi (%s)",
		ExportSuccessFmt: "Eksport saqlandi: %s", UnpackStartedToast: "Arxivlar fonda ochilmoqda", ScanStartedToast: "Antivirus tekshiruvi boshlandi",
		MoveFolderTitle: "Yangi jildni tanlang", MoveOk: "Fayllar koʻchirildi", PopconfirmDeleteTitle: "Tanlangan yuklama oʻchirilsinmi?",
		PopconfirmDeleteDesc: "Vazifa yuklamalar roʻyxatidan oʻchiriladi.", PopconfirmConfirm: "Oʻchirish", ProfileHeader: "Trafik profili", ProfileAuto: "Avto",
		QuotaHeader: "Trafik kvotasi", QuotaCarryOn: "Limitsiz davom etish", PlanFreeHoursActive: "Tungi bepul soatlar faol", PlanMeteredLabel: "Limitli tarmoq",
		QueueNewTitle: "Yangi navbat", QueueNewPlaceholder: "Navbat nomi (mas. Tungi)", QueueCreateBtn: "Yaratish", QStartAll: "Barchasini boshlash",
		DetailConnsLabel: "Oqimlar", DetailSpeedLimitLabel: "Tezlik limiti (KB/s)", TorStopSharing: "Tarqatishni toʻxtatish", TorShareAgain: "Qayta tarqatish",
		TorCustomLimits: "Torrent tezlik va reyting limitlari", TorTrackersEdit: "Trekerlarni tahrirlash", TorTrackersSave: "Trekerlarni saqlash",
		TorTrackersPlaceholder: "Har satrda bitta treker URL", TorTrackersSaved: "Trekerlar yangilandi", TorShareToggled: "Tarqatish holati oʻzgartirildi",
		BridgeHoverDesc: "Brauzer koʻprigi Native Messaging va localhost orqali havola hamda cookie-larni qabul qiladi.", SettingsTabQueues: "Avtomatlashtirish",
		SettingsStartPaused: "Yangi yuklamalarni pauzada qoʻshish", SettingsEarlyStart: "Ushlanganda oldindan yuklashni boshlash", SettingsChecksums: "Nazorat summalarini avto-tekshirish",
		SettingsAutoRefresh: "Muddati oʻtgan havolalarni avto-yangilash", SettingsUnpackOn: "Tugagan arxivlarni avto-ochish", SettingsUnpackDelete: "Ochilgach arxivni oʻchirish",
		SettingsScanOn: "Tayyor fayllarni antivirusda tekshirish", SettingsScanProgram: "Antivirus dasturi", SettingsScanArgs: "Skaner parametrlari",
		SettingsSoundsOn: "Tugaganda tovushli bildirishnoma", SettingsSkipSites: "Istisno saytlar", SettingsSkipSitesHint: "Domen qoʻshish uchun Enter bosing",
		SettingsPlanFreeOn: "Tungi bepul tarif soatlarini yoqish", SettingsPlanStart: "Boshlanish vaqti (SS:DD)", SettingsPlanEnd: "Tugash vaqti (SS:DD)",
		SettingsPlanMetered: "Limitli tarmoqda yirik yuklamalarni toʻxtatish", SettingsQuotaLimitMB: "Trafik limiti MB (0 = oʻchirilgan)",
		SettingsMultiNetMode: "Bir nechta tarmoqni birlashtirish", SettingsKeyBypass: "Tutib olishni chetlab oʻtish tugmasi",
		ExtGuideStepTitle1: "Kengaytmalar", ExtGuideStepTitle2: "Paket yuklash", ExtGuideStepTitle3: "Bogʻlash",
	})

	apply("tk", fullPackExtra{
		CtxRedownload: "Täzeden ýükle", CtxToggleDetails: "Jikme-jikligi görkez", CtxDeleteFile: "Faýly bilen poz",
		CtxClearCompleted: "Tamamlananlary arassala", CtxClearHistory: "Ähli taryhy arassala...",
		ClearHistoryTitle: "Ähli taryh arassalanmalymy?", ClearHistoryDesc: "Ýükleme sanawyndaky ähli ýazgylar pozular.",
		ClearHistoryWithFile: "Diskdäki faýllary hem poz", ClearHistoryConfirm: "Arassala",
		UpdateModalTitle: "VivaZipline täzelenmesi", UpdateHide: "Gizle", UpdateVerifying: "SHA-256 barlanýar...", UpdRetry: "Täzeden synanyş",
		SettingsAutoGroup: "Ýüklenen faýllary bukjalara awto-toparlamak", SettingsAutoGroupHint: "Arhiwler, Programmalar, Wideo, Aýdym we Resminamalar bukjalaryna bölünýär.",
		SettingsGroupFolders: "Kategoriýa bukjalary we giňeltmeler", SettingsResetGroups: "Asylky ýagdaý", SettingsTabGrp: "Toparlama",
		AboutChangelogHeader: "Wersiýa taryhy", AboutLinksHeader: "Baglanyşyklar", TabTorPeersShort: "Pirler",
		AddPickTorrent: ".torrent saýla", AddPickTorrentDlg: ".torrent faýlyny saýlaň",
		TorMetaTitle: "Torrent maglumatlary", TorPiecesFmt: "%d bölek (%s)", TorTrackersFmt: "%d treker", TorPrivate: "Şahsy",
		TorFilesSummaryFmt: "Saýlanan: %d / %d (%s)", TorSelectAll: "Ählisi", TorSelectNone: "Hiçisi",
		TorSequential: "Yzygiderli ýükleme (wideo üçin)", TorFirstLast: "Ilki başky we soňky bölekler", TorNeedMetaWait: "Magnet — faýl sanawy pirlerden alynýar.",
		TorExistsFmt: "Sanawda bar: %s", TorPrioLow: "Pes", TorPrioNormal: "Adaty", TorPrioHigh: "Ýokary", TorSkip: "Geçir",
		TabTorOverview: "Syn", TabTorFiles: "Faýllar", TabTorPeers: "Pirler we trekerler",
		TorSeeding: "Paýlanýar", TorCheckingFmt: "Barlag %d%%", TorFetchingMetaFmt: "Meta-maglumat %d%%",
		TorUploadLabel: "Iberiş", TorUploadedLabel: "Iberildi", TorRatioLabel: "Gatnaşyk",
		TorPeersSeedsFmt: "Pirler: %d (sidler: %d, mälim: %d)", TorHashLabel: "Info-heş", TorRecheck: "Bütewiligi barla",
		TorCopyMagnet: "Magnet göçür", TorCopiedMagnet: "Magnet baglanyşygy göçürildi", TorPeersHeader: "Baglanan pirler", TorTrackersHeader: "Trekerler",
		TorNoPeers: "Baglanan pir ýok", TorNoTrackers: "Treker ýok (DHT işleýär)", SettingsTabTorrents: "Torrentler",
		SettingsTorPort: "Giriş porty (0 = awto)", SettingsTorMaxPeers: "Her torrentde maks. pir", SettingsTorUpLimit: "Iberiş çägi (KB/s, 0 = çäksiz)",
		SettingsTorSeedRat: "Paýlama gatnaşygy (0 = dur)", SettingsTorSeedMin: "Maks. paýlama wagty (min)", SettingsTorDHT: "Trekerleriz pir gözlegi (DHT)",
		SettingsTorPortMap: "Router portuny awto-aç (UPnP)", SettingsTorChkDone: "Tamamlananda heşi barla", SettingsTorEnc: "Protokol şifrlemek",
		SettingsTorEncPref: "Halaýan", SettingsTorEncReq: "Hökman", SettingsTorEncPlain: "Öçük", SettingsTorAssoc: ".torrent we magnet baglanyşyklary birikdir",
		CtxUpdateLink: "Baglanyşygy täzele...", RefreshLinkTitle: "Ýükleme baglanyşygyny täzele", RefreshLinkDesc: "Wagty geçen baglanyşygyň ýerine täzesini giriziň.",
		RefreshLinkCurrent: "Häzirki baglanyşyk", RefreshLinkNew: "Täze baglanyşyk (http/https)", RefreshLinkPaste: "Goý", RefreshLinkBrowser: "Brauzerden tap",
		RefreshLinkApply: "Dowam et", RefreshLinkSuccess: "Baglanyşyk täzelendi — ýükleme dowam edýär", RefreshLinkBrowserM: "Sahypa açyldy — baglanyşyga täzeden basyň",
		ChangelogLoading: "GitHub-dan wersiýa taryhy ýüklenýär...", ChangelogRefresh: "Täzele", CtxShowQR: "QR-kody görkez...",
		QRModalTitle: "QR-kod", QRModalDesc: "Telefona geçirmek üçin VivaZipline bilen skanirläň",
		CmdPaletteTitle: "Buýruk palitrasy", CmdPaletteHint: "Buýruk, profil ýa-da ýükleme gözle...", CmdPaletteEmpty: "Gabat gelýän buýruk tapylmady",
		CmdGroupActions: "Hereketler", CmdGroupProfiles: "Trafik profilleri", CmdGroupDownloads: "Ýüklemeler",
		AddCloudHeaderFmt: "%s bulut bukjasy • %d faýl", AddCloudMoreNote: "Bölekleýin sanaw görkezilýär", AddErrInvalidURL: "Dogry HTTP/HTTPS/FTP ýa-da magnet URL giriziň",
		GrabSiteTitle: "Saýt grabberi", GrabSiteDesc: "Saýty skanirläň ýa-da sahypadaky faýllary saýlap ýükläň.", GrabLinksTitle: "Sahypa baglanyşyklary",
		GrabScopeSite: "Şol saýt", GrabScopeDomain: "Domen", GrabScopeFolder: "Bukja", GrabDepthLabel: "Çuňluk", GrabMaxPagesLabel: "Maks. sahypa", GrabExtsLabel: "Giňeltmeler",
		GrabKeepDirs: "Saýt bukja gurluşyny sakla", GrabRobots: "robots.txt berjaý et", GrabSitemap: "sitemap.xml oka",
		GrabStartScan: "Skanirlemäge başla", GrabStopScan: "Duruz", GrabResumeScan: "Dowam et", GrabStatsFmt: "Sahypalar: %d • Tapyldy: %d • Nobatda: %d",
		GrabFilterSearch: "Tapylan faýllary süz...", GrabDownloadSelFmt: "Ýükle (%d)", GrabSaveProject: "Taslamany sakla",
		GrabProjectsHeader: "Saklanan grabber taslamalary", GrabRunProject: "Başlat", GrabErrNoSelection: "Iň az bir faýl saýlaň",
		GrabCatAll: "Ählisi", GrabCatMusic: "Aýdym", GrabCatImages: "Suratlar", GrabCatDocs: "Resminamalar", GrabCatProgs: "Programmalar", GrabArc: "Arhiwler",
		GrabIntroTitle: "Saýt grabberi nähili işleýär", GrabStepGuide: "1. Sahypa salgysyny giriziň  •  2. Skanirlemäge basyň  •  3. Gerekli faýllary saýlap ýükläň.",
		GrabAdvancedOpts: "Goşmaça sazlamalar", GrabNoFilesFound: "Saýlanan süzgüç boýunça bu sahypada faýl tapylmady.",
		CtxUnpackNow: "Arhiwi häzir aç", CtxScanNow: "Antiwarus bilen barla", CtxMoveFolder: "Bukja geçir...",
		CtxMoveQueue: "Nobata geçir", CtxMoveUp: "Ýokary süýşür", CtxMoveDown: "Aşak süýşür", CtxImport: "Baglanyşyklary import et...",
		CtxExportJSON: "Eksport (JSON)...", CtxExportLn: "Baglanyşyklary eksport (.txt)...", ImportSuccessFmt: "%d baglanyşyk import edildi (%s)",
		ExportSuccessFmt: "Eksport saklandy: %s", UnpackStartedToast: "Arhiwler fonda açylýar", ScanStartedToast: "Antiwarus barlagy başlandy",
		MoveFolderTitle: "Täze bukja saýlaň", MoveOk: "Faýllar geçirildi", PopconfirmDeleteTitle: "Saýlanan ýükleme pozulsynmy?",
		PopconfirmDeleteDesc: "Ýükleme sanawdan aýrylar.", PopconfirmConfirm: "Poz", ProfileHeader: "Trafik profili", ProfileAuto: "Awto",
		QuotaHeader: "Trafik kwotasy", QuotaCarryOn: "Çäksiz dowam et", PlanFreeHoursActive: "Gijeki mugt sagatlar işjeň", PlanMeteredLabel: "Çäkli tor",
		QueueNewTitle: "Täze nobat", QueueNewPlaceholder: "Nobat ady (mys. Gije)", QueueCreateBtn: "Döret", QStartAll: "Ählisini başlat",
		DetailConnsLabel: "Akymlar", DetailSpeedLimitLabel: "Tizlik çägi (KB/s)", TorStopSharing: "Paýlamany duruz", TorShareAgain: "Täzeden paýla",
		TorCustomLimits: "Torrent iberiş we paýlama çäkleri", TorTrackersEdit: "Trekerleri üýtget", TorTrackersSave: "Trekerleri sakla",
		TorTrackersPlaceholder: "Her setirde bir treker URL", TorTrackersSaved: "Trekerler täzelendi", TorShareToggled: "Paýlama ýagdaýy üýtgedildi",
		BridgeHoverDesc: "Brauzer köprüsi Native Messaging we localhost arkaly baglanyşyklary kabul edýär.", SettingsTabQueues: "Awtomatlaşdyrma",
		SettingsStartPaused: "Täze ýüklemeleri säginmede goş", SettingsEarlyStart: "Tutulanda öňünden ýükle", SettingsChecksums: "Barlag jemi awto-barlagy",
		SettingsAutoRefresh: "Wagty geçen baglanyşyklary awto-täzele", SettingsUnpackOn: "Tamamlanan arhiwleri awto-aç", SettingsUnpackDelete: "Açylandan soň arhiwi poz",
		SettingsScanOn: "Taýyn faýllary antiwarusda barla", SettingsScanProgram: "Antiwarus programmasy", SettingsScanArgs: "Skaner parametrleri",
		SettingsSoundsOn: "Tamamlananda sesli duýduryş", SettingsSkipSites: "Aýrylan saýtlar", SettingsSkipSitesHint: "Domen goşmak üçin Enter basyň",
		SettingsPlanFreeOn: "Gijeki mugt tarif sagatlaryny aç", SettingsPlanStart: "Başlangyç (SS:DD)", SettingsPlanEnd: "Soňy (SS:DD)",
		SettingsPlanMetered: "Çäkli torda iri ýüklemeleri duruz", SettingsQuotaLimitMB: "Trafik çägi MB (0 = öçük)",
		SettingsMultiNetMode: "Birnäçe tory birleşdir", SettingsKeyBypass: "Geçip gitme düwmesi",
		ExtGuideStepTitle1: "Giňeltmeler", ExtGuideStepTitle2: "Paket ýükle", ExtGuideStepTitle3: "Bagla",
	})

	apply("tt", fullPackExtra{
		CtxRedownload: "Яңадан йөкләү", CtxToggleDetails: "Тәфсиллекләрне күрсәтү", CtxDeleteFile: "Файлы белән бетерү",
		CtxClearCompleted: "Тәмамланганнарны чистарту", CtxClearHistory: "Бөтен тарихны чистарту...",
		ClearHistoryTitle: "Бөтен тарих чистартылсынмы?", ClearHistoryDesc: "Йөкләмәләр исемлегендәге барлык язмалар бетереләчәк.",
		ClearHistoryWithFile: "Дисктагы файлларны да бетерү", ClearHistoryConfirm: "Чистарту",
		UpdateModalTitle: "VivaZipline яңартуы", UpdateHide: "Яшерү", UpdateVerifying: "SHA-256 имзасын тикшерү...", UpdRetry: "Кабатлау",
		SettingsAutoGroup: "Файлларны папкаларга авто-төркемләү", SettingsAutoGroupHint: "Архивлар, Программалар, Видео, Музыка, Документлар папкаларына бүлү.",
		SettingsGroupFolders: "Категория папкалары һәм киңәйтмәләр", SettingsResetGroups: "Ташлау", SettingsTabGrp: "Төркемләү",
		AboutChangelogHeader: "Версияләр тарихы", AboutLinksHeader: "Сылтамалар", TabTorPeersShort: "Пирлар",
		AddPickTorrent: ".torrent сайлау", AddPickTorrentDlg: ".torrent файлын сайлагыз",
		TorMetaTitle: "Торрент турында", TorPiecesFmt: "%d кисәк (%s)", TorTrackersFmt: "%d трекер", TorPrivate: "Хосусый",
		TorFilesSummaryFmt: "Сайланды: %d / %d (%s)", TorSelectAll: "Барысы", TorSelectNone: "Чистарту",
		TorSequential: "Эзлекле йөкләү (видео өчен)", TorFirstLast: "Башта беренче һәм соңгы кисәкләр", TorNeedMetaWait: "Magnet — файллар исемлеге пирлардан алына.",
		TorExistsFmt: "Исемлектә бар: %s", TorPrioLow: "Түбән", TorPrioNormal: "Гадәти", TorPrioHigh: "Югары", TorSkip: "Калдыру",
		TabTorOverview: "Күзәтү", TabTorFiles: "Файллар", TabTorPeers: "Пирлар һәм трекерлар",
		TorSeeding: "Тарату", TorCheckingFmt: "Тикшерү %d%%", TorFetchingMetaFmt: "Мета-мәгълүмат %d%%",
		TorUploadLabel: "Бирү", TorUploadedLabel: "Бирелде", TorRatioLabel: "Рейтинг",
		TorPeersSeedsFmt: "Пирлар: %d (сидлар: %d, билгеле: %d)", TorHashLabel: "Инфо-хеш", TorRecheck: "Бөтенлекне тикшерү",
		TorCopyMagnet: "Magnet күчерү", TorCopiedMagnet: "Magnet сылтамасы күчерелде", TorPeersHeader: "Тоташкан пирлар", TorTrackersHeader: "Трекерлар",
		TorNoPeers: "Тоташкан пирлар юк", TorNoTrackers: "Трекерлар юк (DHT эшли)", SettingsTabTorrents: "Торрентлар",
		SettingsTorPort: "Керү порты (0 = авто)", SettingsTorMaxPeers: "Торрентка макс. пир", SettingsTorUpLimit: "Бирү чиге (КБ/с, 0 = чиксез)",
		SettingsTorSeedRat: "Тарату рейтингы (0 = туктату)", SettingsTorSeedMin: "Макс. тарату вакыты (мин)", SettingsTorDHT: "Трекерларсыз эзләү (DHT)",
		SettingsTorPortMap: "Роутер портын авто-ачу (UPnP)", SettingsTorChkDone: "Тәмамлангач хешны тикшерү", SettingsTorEnc: "Протокол шифрлау",
		SettingsTorEncPref: "Өстенлек", SettingsTorEncReq: "Таләп итү", SettingsTorEncPlain: "Сүндерелгән", SettingsTorAssoc: ".torrent һәм magnet бәйләү",
		CtxUpdateLink: "Сылтаманы яңарту...", RefreshLinkTitle: "Йөкләү сылтамасын яңарту", RefreshLinkDesc: "Вакыты чыккан сылтама урынына яңасын куегыз.",
		RefreshLinkCurrent: "Хәзерге сылтама", RefreshLinkNew: "Яңа сылтама (http/https)", RefreshLinkPaste: "Кую", RefreshLinkBrowser: "Браузердан табу",
		RefreshLinkApply: "Дәвам итү", RefreshLinkSuccess: "Сылтама яңартылды — йөкләү дәвам итә", RefreshLinkBrowserM: "Бит ачылды — сылтамага кабат басыгыз",
		ChangelogLoading: "GitHub’тан версияләр тарихы йөкләнә...", ChangelogRefresh: "Яңарту", CtxShowQR: "QR-кодны күрсәтү...",
		QRModalTitle: "QR-код", QRModalDesc: "Телефонга күчерү өчен VivaZipline белән сканерлагыз",
		CmdPaletteTitle: "Боерыклар палитрасы", CmdPaletteHint: "Боерык, профиль яки йөкләмә эзләү...", CmdPaletteEmpty: "Туры килгән боерыклар табылмады",
		CmdGroupActions: "Гамәлләр", CmdGroupProfiles: "Трафик профильләре", CmdGroupDownloads: "Йөкләмәләр",
		AddCloudHeaderFmt: "%s болыт папкасы • %d файл", AddCloudMoreNote: "Өлешчә исемлек күрсәтелә", AddErrInvalidURL: "Дөрес HTTP/HTTPS/FTP яки magnet URL языгыз",
		GrabSiteTitle: "Сайт грабберы", GrabSiteDesc: "Сайтны сканерлагыз яки биттәге файлларны сайлап йөкләгез.", GrabLinksTitle: "Бит сылтамалары",
		GrabScopeSite: "Шул сайт", GrabScopeDomain: "Домен", GrabScopeFolder: "Папка", GrabDepthLabel: "Тирәнлек", GrabMaxPagesLabel: "Макс. бит", GrabExtsLabel: "Киңәйтмәләр",
		GrabKeepDirs: "Сайт папка структурасын саклау", GrabRobots: "robots.txt үтәү", GrabSitemap: "sitemap.xml уку",
		GrabStartScan: "Сканерлауны башлау", GrabStopScan: "Туктату", GrabResumeScan: "Дәвам итү", GrabStatsFmt: "Битләр: %d • Табылды: %d • Чиратта: %d",
		GrabFilterSearch: "Файлларны фильтрлау...", GrabDownloadSelFmt: "Йөкләү (%d)", GrabSaveProject: "Проектны саклау",
		GrabProjectsHeader: "Сакланган граббер проектлары", GrabRunProject: "Җибәрү", GrabErrNoSelection: "Ким дигәндә бер файл сайлагыз",
		GrabCatAll: "Барысы", GrabCatMusic: "Музыка", GrabCatImages: "Рәсемнәр", GrabCatDocs: "Документлар", GrabCatProgs: "Программалар", GrabArc: "Архивлар",
		GrabIntroTitle: "Сайт грабберы ничек эшли", GrabStepGuide: "1. Бит сылтамасын кертегез  •  2. «Сканерлау» басыгыз  •  3. Файлларны сайлап йөкләгез.",
		GrabAdvancedOpts: "Тикшерү көйләүләре", GrabNoFilesFound: "Сайланган фильтр буенча бу биттә файл табылмады.",
		CtxUnpackNow: "Архивны хәзер ачу", CtxScanNow: "Антивирус белән тикшерү", CtxMoveFolder: "Папкага күчерү...",
		CtxMoveQueue: "Чиратка күчерү", CtxMoveUp: "Югарыга", CtxMoveDown: "Аска", CtxImport: "Сылтамаларны импортлау...",
		CtxExportJSON: "Экспорт (JSON)...", CtxExportLn: "Сылтамаларны экспорт (.txt)...", ImportSuccessFmt: "%d сылтама импортланды (%s)",
		ExportSuccessFmt: "Экспорт сакланды: %s", UnpackStartedToast: "Архивлар фонда ачыла", ScanStartedToast: "Антивирус тикшерүе башланды",
		MoveFolderTitle: "Яңа папка сайлагыз", MoveOk: "Файллар күчерелде", PopconfirmDeleteTitle: "Сайланган йөкләмә бетерелсенме?",
		PopconfirmDeleteDesc: "Бирем йөкләмәләр исемлегеннән алына.", PopconfirmConfirm: "Бетерү", ProfileHeader: "Трафик профиле", ProfileAuto: "Авто",
		QuotaHeader: "Трафик квотасы", QuotaCarryOn: "Чиктән тыш дәвам итү", PlanFreeHoursActive: "Төнге бушлай сәгатьләр актив", PlanMeteredLabel: "Чикләнгән челтәр",
		QueueNewTitle: "Яңа чират", QueueNewPlaceholder: "Чират исеме (мәс. Төн)", QueueCreateBtn: "Ясау", QStartAll: "Барысын башлау",
		DetailConnsLabel: "Агымнар", DetailSpeedLimitLabel: "Тизлек чиге (КБ/с)", TorStopSharing: "Таратуны туктату", TorShareAgain: "Кабат тарату",
		TorCustomLimits: "Торрент бирү һәм тарату чикләре", TorTrackersEdit: "Трекерларны үзгәртү", TorTrackersSave: "Трекерларны саклау",
		TorTrackersPlaceholder: "Һәр юлга бер трекер URL", TorTrackersSaved: "Трекерлар яңартылды", TorShareToggled: "Тарату халәте үзгәртелде",
		BridgeHoverDesc: "Браузер күпере Native Messaging һәм localhost аша сылтамаларны кабул итә.", SettingsTabQueues: "Автоматлаштыру",
		SettingsStartPaused: "Яңа йөкләмәләрне паузада өстәү", SettingsEarlyStart: "Тотканда алдан йөкләүне башлау", SettingsChecksums: "Тикшерү суммаларын авто-тикшерү",
		SettingsAutoRefresh: "Искергән сылтамаларны авто-яңарту", SettingsUnpackOn: "Тәмамланган архивларны авто-ачу", SettingsUnpackDelete: "Ачкач архивны бетерү",
		SettingsScanOn: "Әзер файлларны антивируста тикшерү", SettingsScanProgram: "Антивирус программасы", SettingsScanArgs: "Сканер аргументлары",
		SettingsSoundsOn: "Тәмамлангач тавышлы белдерү", SettingsSkipSites: "Чыгарылган сайтлар", SettingsSkipSitesHint: "Домен өстәү өчен Enter басыгыз",
		SettingsPlanFreeOn: "Төнге бушлай тариф сәгатьләрен кабызу", SettingsPlanStart: "Башлану (СС:ММ)", SettingsPlanEnd: "Тәмамлану (СС:ММ)",
		SettingsPlanMetered: "Чикләнгән челтәрдә зур йөкләмәләрне туктату", SettingsQuotaLimitMB: "Трафик чиге МБ (0 = сүндерелгән)",
		SettingsMultiNetMode: "Берничә челтәрне берләштерү", SettingsKeyBypass: "Кире кагу төймәсе",
		ExtGuideStepTitle1: "Киңәйтмәләр", ExtGuideStepTitle2: "Пакет йөкләү", ExtGuideStepTitle3: "Тоташтыру",
	})

	apply("kk", fullPackExtra{
		CtxRedownload: "Қайта жүктеу", CtxToggleDetails: "Мәліметтерді көрсету/жасыру", CtxDeleteFile: "Файлымен бірге жою",
		CtxClearCompleted: "Аяқталғандарды тазалау", CtxClearHistory: "Барлық тарихты тазалау...",
		ClearHistoryTitle: "Барлық тарих тазалансын ба?", ClearHistoryDesc: "Жүктеу тізіміндегі барлық жазбалар жойылады.",
		ClearHistoryWithFile: "Дискідегі файлдарды да жою", ClearHistoryConfirm: "Тазалау",
		UpdateModalTitle: "VivaZipline жаңартуы", UpdateHide: "Жасыру", UpdateVerifying: "SHA-256 тексерілуде...", UpdRetry: "Қайталау",
		SettingsAutoGroup: "Файлдарды санат қапшықтарына авто-топтау", SettingsAutoGroupHint: "Мұрағаттар, Бағдарламалар, Бейне, Музыка, Құжаттар қапшықтарына бөледі.",
		SettingsGroupFolders: "Санат қапшықтары мен кеңейтімдер", SettingsResetGroups: "Қалпына келтіру", SettingsTabGrp: "Топтау",
		AboutChangelogHeader: "Нұсқалар тарихы", AboutLinksHeader: "Сілтемелер", TabTorPeersShort: "Пирлер",
		AddPickTorrent: ".torrent таңдау", AddPickTorrentDlg: ".torrent файлын таңдаңыз",
		TorMetaTitle: "Торрент ақпараты", TorPiecesFmt: "%d бөлік (%s)", TorTrackersFmt: "%d трекер", TorPrivate: "Жеке",
		TorFilesSummaryFmt: "Таңдалды: %d / %d (%s)", TorSelectAll: "Барлығы", TorSelectNone: "Босату",
		TorSequential: "Ретімен жүктеу (бейне үшін)", TorFirstLast: "Алдымен бірінші және соңғы бөліктер", TorNeedMetaWait: "Magnet — файлдар тізімі пирлерден алынуда.",
		TorExistsFmt: "Тізімде бар: %s", TorPrioLow: "Төмен", TorPrioNormal: "Қалыпты", TorPrioHigh: "Жоғары", TorSkip: "Өткізу",
		TabTorOverview: "Шолу", TabTorFiles: "Файлдар", TabTorPeers: "Пирлер және трекерлер",
		TorSeeding: "Тарату", TorCheckingFmt: "Тексеру %d%%", TorFetchingMetaFmt: "Метадерек %d%%",
		TorUploadLabel: "Тарату", TorUploadedLabel: "Таратылды", TorRatioLabel: "Рейтинг",
		TorPeersSeedsFmt: "Пирлер: %d (сидтер: %d, белгілі: %d)", TorHashLabel: "Инфо-хеш", TorRecheck: "Тұтастығын тексеру",
		TorCopyMagnet: "Magnet көшіру", TorCopiedMagnet: "Magnet сілтемесі көшірілді", TorPeersHeader: "Қосылған пирлер", TorTrackersHeader: "Трекерлер",
		TorNoPeers: "Қосылған пирлер жоқ", TorNoTrackers: "Трекерлер жоқ (DHT қосулы)", SettingsTabTorrents: "Торренттер",
		SettingsTorPort: "Кіріс порты (0 = авто)", SettingsTorMaxPeers: "Торрентке макс. пир", SettingsTorUpLimit: "Тарату шегі (KB/s, 0 = шексіз)",
		SettingsTorSeedRat: "Тарату рейтингі (0 = тоқтату)", SettingsTorSeedMin: "Макс. тарату уақыты (мин)", SettingsTorDHT: "Трекерсіз іздеу (DHT)",
		SettingsTorPortMap: "Роутер портын авто-ашу (UPnP)", SettingsTorChkDone: "Аяқталғанда хешті тексеру", SettingsTorEnc: "Протокол шифрлау",
		SettingsTorEncPref: "Қалаулы", SettingsTorEncReq: "Міндетті", SettingsTorEncPlain: "Өшірулі", SettingsTorAssoc: ".torrent және magnet сілтемелерін байланыстыру",
		CtxUpdateLink: "Сілтемені жаңарту...", RefreshLinkTitle: "Жүктеу сілтемесін жаңарту", RefreshLinkDesc: "Мерзімі өткен сілтеменің орнына жаңасын қойыңыз.",
		RefreshLinkCurrent: "Ағымдағы сілтеме", RefreshLinkNew: "Жаңа сілтеме (http/https)", RefreshLinkPaste: "Қою", RefreshLinkBrowser: "Браузерден табу",
		RefreshLinkApply: "Жалғастыру", RefreshLinkSuccess: "Сілтеме жаңартылды — жүктеу жалғасуда", RefreshLinkBrowserM: "Бет ашылды — сілтемені қайта басыңыз",
		ChangelogLoading: "GitHub-тан нұсқалар тарихы жүктелуде...", ChangelogRefresh: "Жаңарту", CtxShowQR: "QR-код көрсету...",
		QRModalTitle: "QR-код", QRModalDesc: "Телефонға жіберу үшін VivaZipline арқылы сканерлеңіз",
		CmdPaletteTitle: "Пәрмендер палитрасы", CmdPaletteHint: "Пәрмен, профиль немесе жүктеу іздеу...", CmdPaletteEmpty: "Сәйкес пәрмендер табылмады",
		CmdGroupActions: "Әрекеттер", CmdGroupProfiles: "Трафик профильдері", CmdGroupDownloads: "Жүктеулер",
		AddCloudHeaderFmt: "%s бұлт қапшығы • %d файл", AddCloudMoreNote: "Тізімнің бір бөлігі көрсетілуде", AddErrInvalidURL: "Жарамды HTTP/HTTPS/FTP немесе magnet URL енгізіңіз",
		GrabSiteTitle: "Сайт граббері", GrabSiteDesc: "Сайтты сканерлеңіз немесе беттегі файлдарды таңдап жүктеңіз.", GrabLinksTitle: "Бет сілтемелері",
		GrabScopeSite: "Осы сайт", GrabScopeDomain: "Домен", GrabScopeFolder: "Қапшық", GrabDepthLabel: "Тереңдік", GrabMaxPagesLabel: "Макс. бет", GrabExtsLabel: "Кеңейтімдер",
		GrabKeepDirs: "Сайт қапшық құрылымын сақтау", GrabRobots: "robots.txt ескеру", GrabSitemap: "sitemap.xml оқу",
		GrabStartScan: "Сканерлеуді бастау", GrabStopScan: "Тоқтату", GrabResumeScan: "Жалғастыру", GrabStatsFmt: "Беттер: %d • Табылды: %d • Кезекте: %d",
		GrabFilterSearch: "Файлдарды сүзу...", GrabDownloadSelFmt: "Жүктеу (%d)", GrabSaveProject: "Жобаны сақтау",
		GrabProjectsHeader: "Сақталған граббер жобалары", GrabRunProject: "Іске қосу", GrabErrNoSelection: "Кемінде бір файл таңдаңыз",
		GrabCatAll: "Барлығы", GrabCatMusic: "Музыка", GrabCatImages: "Суреттер", GrabCatDocs: "Құжаттар", GrabCatProgs: "Бағдарламалар", GrabArc: "Мұрағаттар",
		GrabIntroTitle: "Сайт граббері қалай жұмыс істейді", GrabStepGuide: "1. Бет сілтемесін енгізіңіз  •  2. Сканерлеуді басыңыз  •  3. Файлдарды таңдап жүктеңіз.",
		GrabAdvancedOpts: "Қосымша параметрлер", GrabNoFilesFound: "Берілген сүзгі бойынша осы беттен файл табылмады.",
		CtxUnpackNow: "Мұрағатты қазір ашу", CtxScanNow: "Антивируспен тексеру", CtxMoveFolder: "Қапшыққа жылжыту...",
		CtxMoveQueue: "Кезекке ауыстыру", CtxMoveUp: "Жоғары", CtxMoveDown: "Төмен", CtxImport: "Сілтемелерді импорттау...",
		CtxExportJSON: "Экспорт (JSON)...", CtxExportLn: "Сілтемелерді экспорт (.txt)...", ImportSuccessFmt: "%d сілтеме импортталды (%s)",
		ExportSuccessFmt: "Экспорт сақталды: %s", UnpackStartedToast: "Мұрағаттар фонда ашылуда", ScanStartedToast: "Антивирус тексерісі басталды",
		MoveFolderTitle: "Жаңа қапшықты таңдаңыз", MoveOk: "Файлдар жылжытылды", PopconfirmDeleteTitle: "Таңдалған жүктеу жойылсын ба?",
		PopconfirmDeleteDesc: "Тапсырма жүктеу тізімінен өшіріледі.", PopconfirmConfirm: "Жою", ProfileHeader: "Трафик профилі", ProfileAuto: "Авто",
		QuotaHeader: "Трафик квотасы", QuotaCarryOn: "Шектен тыс жалғастыру", PlanFreeHoursActive: "Түнгі тегін сағаттар белсенді", PlanMeteredLabel: "Шектеулі желі",
		QueueNewTitle: "Жаңа кезек", QueueNewPlaceholder: "Кезек атауы (мыс. Түн)", QueueCreateBtn: "Құру", QStartAll: "Барлығын бастау",
		DetailConnsLabel: "Ағындар", DetailSpeedLimitLabel: "Жылдамдық шегі (KB/s)", TorStopSharing: "Таратуды тоқтату", TorShareAgain: "Қайта тарату",
		TorCustomLimits: "Торрент тарату шектеулері", TorTrackersEdit: "Трекерлерді өңдеу", TorTrackersSave: "Трекерлерді сақтау",
		TorTrackersPlaceholder: "Әр жолда бір трекер URL", TorTrackersSaved: "Трекерлер жаңартылды", TorShareToggled: "Тарату күйі өзгертілді",
		BridgeHoverDesc: "Браузер көпірі Native Messaging және localhost арқылы сілтемелерді қабылдайды.", SettingsTabQueues: "Автоматтандыру",
		SettingsStartPaused: "Жаңа жүктеулерді кідіріспен қосу", SettingsEarlyStart: "Ұсталғанда алдын ала жүктеу", SettingsChecksums: "Бақылау сомаларын авто-тексеру",
		SettingsAutoRefresh: "Мерзімі өткен сілтемелерді авто-жаңарту", SettingsUnpackOn: "Дайын мұрағаттарды авто-ашу", SettingsUnpackDelete: "Ашқаннан кейін мұрағатты жою",
		SettingsScanOn: "Дайын файлдарды антивируспен тексеру", SettingsScanProgram: "Антивирус бағдарламасы", SettingsScanArgs: "Сканер аргументтері",
		SettingsSoundsOn: "Аяқталғанда дыбыстық хабарлама", SettingsSkipSites: "Ерекше сайттар", SettingsSkipSitesHint: "Домен қосу үшін Enter басыңыз",
		SettingsPlanFreeOn: "Түнгі тегін тариф сағаттарын қосу", SettingsPlanStart: "Басталуы (СС:ММ)", SettingsPlanEnd: "Аяқталуы (СС:ММ)",
		SettingsPlanMetered: "Шектеулі желіде ірі жүктеулерді кідірту", SettingsQuotaLimitMB: "Трафик шегі МБ (0 = өшірулі)",
		SettingsMultiNetMode: "Бірнеше желіні біріктіру", SettingsKeyBypass: "Өткізіп жіберу пернесі",
		ExtGuideStepTitle1: "Кеңейтімдер", ExtGuideStepTitle2: "Пакетті жүктеу", ExtGuideStepTitle3: "Жұптау",
	})

	apply("ky", fullPackExtra{
		CtxRedownload: "Кайра жүктөө", CtxToggleDetails: "Маалыматты көрсөтүү", CtxDeleteFile: "Файлы менен өчүрүү",
		CtxClearCompleted: "Аяктагандарды тазалоо", CtxClearHistory: "Баардык тарыхты тазалоо...",
		ClearHistoryTitle: "Тарых толук тазалансынбы?", ClearHistoryDesc: "Жүктөөлөр тизмесиндеги баардык жазуулар өчүрүлөт.",
		ClearHistoryWithFile: "Дисктеги файлдарды да өчүрүү", ClearHistoryConfirm: "Тазалоо",
		UpdateModalTitle: "VivaZipline жаңыртуу", UpdateHide: "Жашыруу", UpdateVerifying: "SHA-256 текшерилүүдө...", UpdRetry: "Кайталоо",
		SettingsAutoGroup: "Файлдарды папкаларга авто-топтоо", SettingsAutoGroupHint: "Архивдер, Программалар, Видео, Музыка, Документтер папкаларына бөлөт.",
		SettingsGroupFolders: "Категория папкалары жана кеңейтүүлөр", SettingsResetGroups: "Таштоо", SettingsTabGrp: "Топтоо",
		AboutChangelogHeader: "Версиялар тарыхы", AboutLinksHeader: "Шилтемелер", TabTorPeersShort: "Пирлер",
		AddPickTorrent: ".torrent тандоо", AddPickTorrentDlg: ".torrent файлын тандаңыз",
		TorMetaTitle: "Торрент маалыматы", TorPiecesFmt: "%d бөлүк (%s)", TorTrackersFmt: "%d трекер", TorPrivate: "Жеке",
		TorFilesSummaryFmt: "Тандалды: %d / %d (%s)", TorSelectAll: "Баары", TorSelectNone: "Тазалоо",
		TorSequential: "Удаалаш жүктөө (видео үчүн)", TorFirstLast: "Алгач биринчи жана акыркы бөлүктөр", TorNeedMetaWait: "Magnet — файлдар тизмеси пирлерден алынууда.",
		TorExistsFmt: "Тизмеде бар: %s", TorPrioLow: "Төмөн", TorPrioNormal: "Кадимки", TorPrioHigh: "Жогорку", TorSkip: "Өткөрүү",
		TabTorOverview: "Сереп", TabTorFiles: "Файлдар", TabTorPeers: "Пирлер жана трекерлер",
		TorSeeding: "Таратуу", TorCheckingFmt: "Текшерүү %d%%", TorFetchingMetaFmt: "Метамаалымат %d%%",
		TorUploadLabel: "Берүү", TorUploadedLabel: "Берилди", TorRatioLabel: "Рейтинг",
		TorPeersSeedsFmt: "Пирлер: %d (сиддер: %d, белгилүү: %d)", TorHashLabel: "Инфо-хеш", TorRecheck: "Бүтүндүгүн текшерүү",
		TorCopyMagnet: "Magnet көчүрүү", TorCopiedMagnet: "Magnet шилтемеси көчүрүлдү", TorPeersHeader: "Туташкан пирлер", TorTrackersHeader: "Трекерлер",
		TorNoPeers: "Туташкан пирлер жок", TorNoTrackers: "Трекерлер жок (DHT иштеп жатат)", SettingsTabTorrents: "Торренттер",
		SettingsTorPort: "Кирүү порту (0 = авто)", SettingsTorMaxPeers: "Торрентке макс. пир", SettingsTorUpLimit: "Берүү чеги (КБ/с, 0 = чексиз)",
		SettingsTorSeedRat: "Таратуу рейтинги (0 = токтотуу)", SettingsTorSeedMin: "Макс. таратуу убактысы (мүн)", SettingsTorDHT: "Трекерсиз издөө (DHT)",
		SettingsTorPortMap: "Роутер портун авто-ачуу (UPnP)", SettingsTorChkDone: "Аяктаганда хешти текшерүү", SettingsTorEnc: "Протокол шифрлөө",
		SettingsTorEncPref: "Кааланган", SettingsTorEncReq: "Талап кылуу", SettingsTorEncPlain: "Өчүрүлгөн", SettingsTorAssoc: ".torrent жана magnet шилтемелерин байлоо",
		CtxUpdateLink: "Шилтемени жаңыртуу...", RefreshLinkTitle: "Жүктөө шилтемесин жаңыртуу", RefreshLinkDesc: "Мөөнөтү бүткөн шилтеменин ордуна жаңысын коюңуз.",
		RefreshLinkCurrent: "Учурдагы шилтеме", RefreshLinkNew: "Жаңы шилтеме (http/https)", RefreshLinkPaste: "Коюу", RefreshLinkBrowser: "Браузерден табуу",
		RefreshLinkApply: "Улантуу", RefreshLinkSuccess: "Шилтеме жаңыртылды — жүктөө уланууда", RefreshLinkBrowserM: "Бет ачылды — шилтемени кайра басыңыз",
		ChangelogLoading: "GitHub'дан версия тарыхы жүктөлүүдө...", ChangelogRefresh: "Жаңыртуу", CtxShowQR: "QR-кодду көрсөтүү...",
		QRModalTitle: "QR-код", QRModalDesc: "Телефонго жөнөтүү үчүн VivaZipline аркылуу сканерлеңиз",
		CmdPaletteTitle: "Буйруктар палитрасы", CmdPaletteHint: "Буйрук, профиль же жүктөө издөө...", CmdPaletteEmpty: "Шайкеш буйрук табылган жок",
		CmdGroupActions: "Аракеттер", CmdGroupProfiles: "Трафик профилдери", CmdGroupDownloads: "Жүктөөлөр",
		AddCloudHeaderFmt: "%s булут папкасы • %d файл", AddCloudMoreNote: "Тизменин бир бөлүгү көрсөтүлдү", AddErrInvalidURL: "Туура HTTP/HTTPS/FTP же magnet URL киргизиңиз",
		GrabSiteTitle: "Сайт граббери", GrabSiteDesc: "Сайтты сканерлеңиз же беттеги файлдарды тандап жүктөңүз.", GrabLinksTitle: "Бет шилтемелери",
		GrabScopeSite: "Ушул сайт", GrabScopeDomain: "Домен", GrabScopeFolder: "Папка", GrabDepthLabel: "Тереңдик", GrabMaxPagesLabel: "Макс. бет", GrabExtsLabel: "Кеңейтүүлөр",
		GrabKeepDirs: "Сайт папка түзүмүн сактоо", GrabRobots: "robots.txt сактоо", GrabSitemap: "sitemap.xml окуу",
		GrabStartScan: "Сканерлөөнү баштоо", GrabStopScan: "Токтотуу", GrabResumeScan: "Улантуу", GrabStatsFmt: "Беттер: %d • Табылды: %d • Кезекте: %d",
		GrabFilterSearch: "Файлдарды чыпкалоо...", GrabDownloadSelFmt: "Жүктөө (%d)", GrabSaveProject: "Долбоорду сактоо",
		GrabProjectsHeader: "Сакталган граббер долбоорлору", GrabRunProject: "Иштетүү", GrabErrNoSelection: "Кеминде бир файл тандаңыз",
		GrabCatAll: "Баары", GrabCatMusic: "Музыка", GrabCatImages: "Сүрөттөр", GrabCatDocs: "Документтер", GrabCatProgs: "Программалар", GrabArc: "Архивдер",
		GrabIntroTitle: "Сайт граббери кантип иштейт", GrabStepGuide: "1. Барактын дарегин киргизиңиз  •  2. Скандоону басыңыз  •  3. Файлдарды тандап жүктөңүз.",
		GrabAdvancedOpts: "Кошумча жөндөөлөр", GrabNoFilesFound: "Тандалган чыпка боюнча бул баракта файл табылган жок.",
		CtxUnpackNow: "Архивди азыр ачуу", CtxScanNow: "Антивирус менен текшерүү", CtxMoveFolder: "Папкага жылдыруу...",
		CtxMoveQueue: "Кезекке жылдыруу", CtxMoveUp: "Жогору", CtxMoveDown: "Төмөн", CtxImport: "Шилтемелерди импорттоо...",
		CtxExportJSON: "Экспорт (JSON)...", CtxExportLn: "Шилтемелерди экспорт (.txt)...", ImportSuccessFmt: "%d шилтеме импорттолду (%s)",
		ExportSuccessFmt: "Экспорт сакталды: %s", UnpackStartedToast: "Архивдер фондо ачылууда", ScanStartedToast: "Антивирус текшерүүсү башталды",
		MoveFolderTitle: "Жаңы папка тандаңыз", MoveOk: "Файлдар жылдырылды", PopconfirmDeleteTitle: "Тандалган жүктөө өчүрүлсүнбү?",
		PopconfirmDeleteDesc: "Тапшырма тизмеден өчүрүлөт.", PopconfirmConfirm: "Өчүрүү", ProfileHeader: "Трафик профили", ProfileAuto: "Авто",
		QuotaHeader: "Трафик квотасы", QuotaCarryOn: "Чектен тышкары улантуу", PlanFreeHoursActive: "Түнкү акысыз сааттар иштеп жатат", PlanMeteredLabel: "Чектелген тармак",
		QueueNewTitle: "Жаңы кезек", QueueNewPlaceholder: "Кезек аты (мис. Түн)", QueueCreateBtn: "Түзүү", QStartAll: "Баарын баштоо",
		DetailConnsLabel: "Агымдар", DetailSpeedLimitLabel: "Ылдамдык чеги (КБ/с)", TorStopSharing: "Таратууну токтотуу", TorShareAgain: "Кайра таратуу",
		TorCustomLimits: "Торрент таратуу чектөөлөрү", TorTrackersEdit: "Трекерлерди оңдоо", TorTrackersSave: "Трекерлерди сактоо",
		TorTrackersPlaceholder: "Ар бир сапта бир трекер URL", TorTrackersSaved: "Трекерлер жаңыртылды", TorShareToggled: "Таратуу абалы өзгөртүлдү",
		BridgeHoverDesc: "Браузер көпүрөсү Native Messaging жана localhost аркылуу шилтемелерди кабыл алат.", SettingsTabQueues: "Автоматташтыруу",
		SettingsStartPaused: "Жаңы жүктөөлөрдү тыныгууда кошуу", SettingsEarlyStart: "Кармаганда алдын ала жүктөө", SettingsChecksums: "Текшерүү суммаларын авто-текшерүү",
		SettingsAutoRefresh: "Мөөнөтү өткөн шилтемелерди авто-жаңыртуу", SettingsUnpackOn: "Бүткөн архивдерди авто-ачуу", SettingsUnpackDelete: "Ачкандан кийин архивди өчүрүү",
		SettingsScanOn: "Даяр файлдарды антивирус менен текшерүү", SettingsScanProgram: "Антивирус программасы", SettingsScanArgs: "Сканер параметрлери",
		SettingsSoundsOn: "Бүткөндө үн билдирүүсү", SettingsSkipSites: "Чыгарылган сайттар", SettingsSkipSitesHint: "Домен кошуу үчүн Enter басыңыз",
		SettingsPlanFreeOn: "Түнкү акысыз сааттарды иштетүү", SettingsPlanStart: "Башталышы (СС:ММ)", SettingsPlanEnd: "Аягы (СС:ММ)",
		SettingsPlanMetered: "Чектелген тармакта чоң жүктөөлөрдү токтотуу", SettingsQuotaLimitMB: "Трафик чеги МБ (0 = өчүк)",
		SettingsMultiNetMode: "Бир нече тармакты бириктирүү", SettingsKeyBypass: "Өткөрүп жиберүү баскычы",
		ExtGuideStepTitle1: "Кеңейтүүлөр", ExtGuideStepTitle2: "Пакет жүктөө", ExtGuideStepTitle3: "Байлоо",
	})

	apply("az", fullPackExtra{
		CtxRedownload: "Yenidən yüklə", CtxToggleDetails: "Təfərrüatları göstər", CtxDeleteFile: "Faylla birlikdə sil",
		CtxClearCompleted: "Tamamlananları təmizlə", CtxClearHistory: "Bütün tarixçəni təmizlə...",
		ClearHistoryTitle: "Bütün tarixçə silinsin?", ClearHistoryDesc: "Yükləmə siyahısındakı bütün qeydlər silinəcək.",
		ClearHistoryWithFile: "Diskdəki faylları da sil", ClearHistoryConfirm: "Təmizlə",
		UpdateModalTitle: "VivaZipline yeniləməsi", UpdateHide: "Gizlət", UpdateVerifying: "SHA-256 yoxlanılır...", UpdRetry: "Yenidən yoxla",
		SettingsAutoGroup: "Faylları kateqoriya qovluqlarına avtomatik böl", SettingsAutoGroupHint: "Arxivlər, Proqramlar, Video, Musiqi, Sənədlər qovluqlarına ayırır.",
		SettingsGroupFolders: "Kateqoriya qovluqları və uzantılar", SettingsResetGroups: "Sıfırla", SettingsTabGrp: "Qruplaşdırma",
		AboutChangelogHeader: "Versiya tarixçəsi", AboutLinksHeader: "Keçidlər", TabTorPeersShort: "Pirlər",
		AddPickTorrent: ".torrent seç", AddPickTorrentDlg: ".torrent faylı seçin",
		TorMetaTitle: "Torrent məlumatı", TorPiecesFmt: "%d hissə (%s)", TorTrackersFmt: "%d treker", TorPrivate: "Şəxsi",
		TorFilesSummaryFmt: "Seçildi: %d / %d (%s)", TorSelectAll: "Hamısı", TorSelectNone: "Heç biri",
		TorSequential: "Ardıcıl yükləmə (video üçün)", TorFirstLast: "Əvvəlcə ilk və son hissələr", TorNeedMetaWait: "Magnet — fayl siyahısı pirlərdən alınır.",
		TorExistsFmt: "Artıq siyahıdadır: %s", TorPrioLow: "Aşağı", TorPrioNormal: "Normal", TorPrioHigh: "Yüksək", TorSkip: "Keç",
		TabTorOverview: "İcmal", TabTorFiles: "Fayllar", TabTorPeers: "Pirlər və trekerlər",
		TorSeeding: "Paylaşılır", TorCheckingFmt: "Yoxlanılır %d%%", TorFetchingMetaFmt: "Metaməlumat %d%%",
		TorUploadLabel: "Göndərmə", TorUploadedLabel: "Göndərildi", TorRatioLabel: "Nisbət",
		TorPeersSeedsFmt: "Pirlər: %d (sidlər: %d, məlum: %d)", TorHashLabel: "İnfo-heş", TorRecheck: "Bütövlüyü yoxla",
		TorCopyMagnet: "Magnet köçür", TorCopiedMagnet: "Magnet keçidi köçürüldü", TorPeersHeader: "Qoşulmuş pirlər", TorTrackersHeader: "Trekerlər",
		TorNoPeers: "Qoşulmuş pir yoxdur", TorNoTrackers: "Treker təyin olunmayıb (DHT aktivdir)", SettingsTabTorrents: "Torrentlər",
		SettingsTorPort: "Giriş portu (0 = avtomatik)", SettingsTorMaxPeers: "Torrent başına maks. pir", SettingsTorUpLimit: "Göndərmə limiti (KB/s, 0 = limitsiz)",
		SettingsTorSeedRat: "Paylaşma nisbəti (0 = dayandır)", SettingsTorSeedMin: "Maks. paylaşma müddəti (dəq)", SettingsTorDHT: "Treker olmadan pir axtarışı (DHT)",
		SettingsTorPortMap: "Router portunu avtomatik aç (UPnP)", SettingsTorChkDone: "Bitdikdə heşi yoxla", SettingsTorEnc: "Protokol şifrələməsi",
		SettingsTorEncPref: "Üstünlük ver", SettingsTorEncReq: "Tələb et", SettingsTorEncPlain: "Söndür", SettingsTorAssoc: ".torrent və magnet keçidlərini əlaqələndir",
		CtxUpdateLink: "Keçidi yenilə...", RefreshLinkTitle: "Yükləmə keçidini yenilə", RefreshLinkDesc: "Müddəti bitmiş keçidin əvəzinə yenisini daxil edin.",
		RefreshLinkCurrent: "Cari keçid", RefreshLinkNew: "Yeni keçid (http/https)", RefreshLinkPaste: "Yapışdır", RefreshLinkBrowser: "Brauzerdə tap",
		RefreshLinkApply: "Davam et", RefreshLinkSuccess: "Keçid yeniləndi — yükləmə davam edir", RefreshLinkBrowserM: "Səhifə açıldı — keçidi yenidən klikləyin",
		ChangelogLoading: "GitHub-dan versiya tarixçəsi yüklənir...", ChangelogRefresh: "Yenilə", CtxShowQR: "QR kod göstər...",
		QRModalTitle: "QR Kod", QRModalDesc: "Telefona ötürmək üçün VivaZipline ilə skan edin",
		CmdPaletteTitle: "Əmrlər palitrası", CmdPaletteHint: "Əmr, profil və ya yükləmə axtar...", CmdPaletteEmpty: "Uyğun nəticə tapılmadı",
		CmdGroupActions: "Əməliyyatlar", CmdGroupProfiles: "Trafik profilləri", CmdGroupDownloads: "Yükləmələr",
		AddCloudHeaderFmt: "%s bulud qovluğu • %d fayl", AddCloudMoreNote: "Qismən siyahı göstərilir", AddErrInvalidURL: "Etibarlı HTTP/HTTPS/FTP və ya magnet URL daxil edin",
		GrabSiteTitle: "Sayt grabberi", GrabSiteDesc: "Saytı skan edin və ya səhifədəki faylları seçib yükləyin.", GrabLinksTitle: "Səhifə keçidləri",
		GrabScopeSite: "Eyni sayt", GrabScopeDomain: "Domen", GrabScopeFolder: "Qovluq", GrabDepthLabel: "Dərinlik", GrabMaxPagesLabel: "Maks. səhifə", GrabExtsLabel: "Uzantılar",
		GrabKeepDirs: "Sayt qovluq strukturunu saxla", GrabRobots: "robots.txt qaydalarına əməl et", GrabSitemap: "sitemap.xml oxu",
		GrabStartScan: "Skan et", GrabStopScan: "Dayandır", GrabResumeScan: "Davam et", GrabStatsFmt: "Səhifələr: %d • Tapıldı: %d • Növbədə: %d",
		GrabFilterSearch: "Faylları süz...", GrabDownloadSelFmt: "Yüklə (%d)", GrabSaveProject: "Layihəni saxla",
		GrabProjectsHeader: "Saxlanılmış grabber layihələri", GrabRunProject: "İşə sal", GrabErrNoSelection: "Ən azı bir fayl seçin",
		GrabCatAll: "Hamısı", GrabCatMusic: "Musiqi", GrabCatImages: "Şəkillər", GrabCatDocs: "Sənədlər", GrabCatProgs: "Proqramlar", GrabArc: "Arxivlər",
		GrabIntroTitle: "Sayt grabberi necə işləyir", GrabStepGuide: "1. Səhifə keçidini daxil edin  •  2. Skan et düyməsini basın  •  3. İstədiyiniz faylları seçib yükləyin.",
		GrabAdvancedOpts: "Əlavə parametrlər", GrabNoFilesFound: "Seçilmiş filtr üzrə bu səhifədə fayl tapılmadı.",
		CtxUnpackNow: "Arxivi indi aç", CtxScanNow: "Antivirusla yoxla", CtxMoveFolder: "Qovluğa köçür...",
		CtxMoveQueue: "Növbəyə köçür", CtxMoveUp: "Yuxarı", CtxMoveDown: "Aşağı", CtxImport: "Keçidləri idxal et...",
		CtxExportJSON: "İxrac et (JSON)...", CtxExportLn: "Keçidləri ixrac et (.txt)...", ImportSuccessFmt: "%d keçid idxal olundu (%s)",
		ExportSuccessFmt: "İxrac saxlanıldı: %s", UnpackStartedToast: "Arxivlər arxa planda açılır", ScanStartedToast: "Antivirus yoxlaması başladı",
		MoveFolderTitle: "Yeni qovluq seçin", MoveOk: "Fayllar köçürüldü", PopconfirmDeleteTitle: "Seçilmiş yükləmə silinsin?",
		PopconfirmDeleteDesc: "Tapşırıq yükləmə siyahısından çıxarılacaq.", PopconfirmConfirm: "Sil", ProfileHeader: "Trafik profili", ProfileAuto: "Avto",
		QuotaHeader: "Trafik kvotası", QuotaCarryOn: "Limitdən kənar davam et", PlanFreeHoursActive: "Gecə pulsuz saatlar aktivdir", PlanMeteredLabel: "Limitli şəbəkə",
		QueueNewTitle: "Yeni növbə", QueueNewPlaceholder: "Növbə adı (məs. Gecə)", QueueCreateBtn: "Yarat", QStartAll: "Hamısını başlat",
		DetailConnsLabel: "Axınlar", DetailSpeedLimitLabel: "Sürət limiti (KB/s)", TorStopSharing: "Paylaşmanı dayandır", TorShareAgain: "Yenidən paylaş",
		TorCustomLimits: "Torrent göndərmə limitləri", TorTrackersEdit: "Trekerləri redaktə et", TorTrackersSave: "Trekerləri saxla",
		TorTrackersPlaceholder: "Hər sətirdə bir treker URL", TorTrackersSaved: "Trekerlər yeniləndi", TorShareToggled: "Paylaşma vəziyyəti yeniləndi",
		BridgeHoverDesc: "Brauzer körpüsü Native Messaging və localhost üzərindən keçidləri qəbul edir.", SettingsTabQueues: "Avtomatlaşdırma",
		SettingsStartPaused: "Yeni yükləmələri fasilədə əlavə et", SettingsEarlyStart: "Tutulduqda əvvəlcədən yükləməyə başla", SettingsChecksums: "Yoxlama cəmlərini avtomatik yoxla",
		SettingsAutoRefresh: "Müddəti bitmiş keçidləri avtomatik yenilə", SettingsUnpackOn: "Bitmiş arxivləri avtomatik aç", SettingsUnpackDelete: "Açdıqdan sonra arxivi sil",
		SettingsScanOn: "Hazır faylları antivirusla yoxla", SettingsScanProgram: "Antivirus proqramı", SettingsScanArgs: "Skaner parametrləri",
		SettingsSoundsOn: "Bitdikdə səsli bildirişlər", SettingsSkipSites: "İstisna saytlar", SettingsSkipSitesHint: "Domen əlavə etmək üçün Enter sıxın",
		SettingsPlanFreeOn: "Gecə pulsuz tarif cədvəlini aktiv et", SettingsPlanStart: "Başlanğıc (SS:DD)", SettingsPlanEnd: "Son (SS:DD)",
		SettingsPlanMetered: "Limitli şəbəkədə böyük yükləmələri dayandır", SettingsQuotaLimitMB: "Trafik limiti MB (0 = bağlı)",
		SettingsMultiNetMode: "Çoxlu şəbəkə rejimi", SettingsKeyBypass: "Ötürmə düyməsi",
		ExtGuideStepTitle1: "Genişlənmələr", ExtGuideStepTitle2: "Paketi yüklə", ExtGuideStepTitle3: "Qoşulma",
	})

	apply("tr", fullPackExtra{
		CtxRedownload: "Yeniden indir", CtxToggleDetails: "Ayrıntıları göster/gizle", CtxDeleteFile: "Dosyayla birlikte sil",
		CtxClearCompleted: "Tamamlananları temizle", CtxClearHistory: "Tüm geçmişi temizle...",
		ClearHistoryTitle: "Tüm geçmiş temizlensin mi?", ClearHistoryDesc: "İndirme listesindeki tüm kayıtlar kaldırılacak.",
		ClearHistoryWithFile: "İndirilen dosyaları diskten de sil", ClearHistoryConfirm: "Temizle",
		UpdateModalTitle: "VivaZipline Güncellemesi", UpdateHide: "Gizle", UpdateVerifying: "SHA-256 doğrulanıyor...", UpdRetry: "Yeniden dene",
		SettingsAutoGroup: "İndirilen dosyaları klasörlere otomatik grupla", SettingsAutoGroupHint: "Arşivler, Programlar, Video, Müzik, Belgeler ve Görseller klasörlerine ayırır.",
		SettingsGroupFolders: "Kategori klasörleri ve uzantılar", SettingsResetGroups: "Sıfırla", SettingsTabGrp: "Gruplama",
		AboutChangelogHeader: "Sürüm Geçmişi", AboutLinksHeader: "Bağlantılar", TabTorPeersShort: "Eşler",
		AddPickTorrent: ".torrent seç", AddPickTorrentDlg: ".torrent dosyası seçin",
		TorMetaTitle: "Torrent Özeti", TorPiecesFmt: "%d parça (%s)", TorTrackersFmt: "%d izleyici", TorPrivate: "Özel",
		TorFilesSummaryFmt: "Seçili: %d / %d (%s)", TorSelectAll: "Tümü", TorSelectNone: "Hiçbiri",
		TorSequential: "Sıralı indirme (video için)", TorFirstLast: "Önce ilk ve son parçalar", TorNeedMetaWait: "Magnet — dosya listesi eşlerden alınıyor.",
		TorExistsFmt: "Listede mevcut: %s", TorPrioLow: "Düşük", TorPrioNormal: "Normal", TorPrioHigh: "Yüksek", TorSkip: "Atla",
		TabTorOverview: "Genel Bakış", TabTorFiles: "Dosyalar", TabTorPeers: "Eşler ve İzleyiciler",
		TorSeeding: "Gönderiliyor", TorCheckingFmt: "Doğrulanıyor %d%%", TorFetchingMetaFmt: "Meta veri %d%%",
		TorUploadLabel: "Gönderme", TorUploadedLabel: "Gönderilen", TorRatioLabel: "Oran",
		TorPeersSeedsFmt: "Eşler: %d (kaynak: %d, bilinen: %d)", TorHashLabel: "Bilgi Hash", TorRecheck: "Bütünlüğü doğrulama",
		TorCopyMagnet: "Magnet Kopyala", TorCopiedMagnet: "Magnet bağlantısı kopyalandı", TorPeersHeader: "Bağlı Eşler", TorTrackersHeader: "İzleyiciler",
		TorNoPeers: "Bağlı eş yok", TorNoTrackers: "İzleyici yok (DHT etkin)", SettingsTabTorrents: "Torrentler",
		SettingsTorPort: "Gelen bağlantı portu (0 = oto)", SettingsTorMaxPeers: "Torrent başına maks. eş", SettingsTorUpLimit: "Gönderme sınırı (KB/sn, 0 = sınırsız)",
		SettingsTorSeedRat: "Paylaşım oranı sınırı (0 = durdur)", SettingsTorSeedMin: "Maks. paylaşım süresi (dk)", SettingsTorDHT: "İzleyicisiz eş bulma (DHT)",
		SettingsTorPortMap: "Yönlendirici port açma (UPnP)", SettingsTorChkDone: "Tamamlandığında hash doğrula", SettingsTorEnc: "Protokol şifreleme",
		SettingsTorEncPref: "Tercih et", SettingsTorEncReq: "Zorunlu tut", SettingsTorEncPlain: "Kapalı", SettingsTorAssoc: ".torrent ve magnet bağlantılarını ilişkilendir",
		CtxUpdateLink: "Bağlantıyı güncelle...", RefreshLinkTitle: "İndirme bağlantısını güncelle", RefreshLinkDesc: "Süresi dolan bağlantı yerine yenisini yapıştırarak devam edin.",
		RefreshLinkCurrent: "Mevcut bağlantı", RefreshLinkNew: "Yeni bağlantı (http/https)", RefreshLinkPaste: "Yapıştır", RefreshLinkBrowser: "Tarayıcıda bul",
		RefreshLinkApply: "İndirmeyi sürdür", RefreshLinkSuccess: "Bağlantı güncellendi — sürdürülüyor", RefreshLinkBrowserM: "Sayfa açıldı — indirme bağlantısına tekrar tıklayın",
		ChangelogLoading: "GitHub'dan sürüm geçmişi yükleniyor...", ChangelogRefresh: "Yenile", CtxShowQR: "QR Kodu Göster...",
		QRModalTitle: "QR Kodu", QRModalDesc: "Telefona aktarmak için VivaZipline ile tarayın",
		CmdPaletteTitle: "Komut Paleti", CmdPaletteHint: "Komut, profil veya indirme ara...", CmdPaletteEmpty: "Eşleşen sonuç bulunamadı",
		CmdGroupActions: "İşlemler", CmdGroupProfiles: "Trafik Profilleri", CmdGroupDownloads: "İndirmeler",
		AddCloudHeaderFmt: "%s bulut klasörü • %d dosya", AddCloudMoreNote: "Kısmi liste gösteriliyor", AddErrInvalidURL: "Geçerli bir HTTP/HTTPS/FTP veya magnet URL girin",
		GrabSiteTitle: "Site Yakalayıcı", GrabSiteDesc: "Web sitesini tarayın veya sayfadaki dosyaları seçerek indirin.", GrabLinksTitle: "Sayfa Bağlantıları",
		GrabScopeSite: "Aynı site", GrabScopeDomain: "Alan adı", GrabScopeFolder: "Klasör", GrabDepthLabel: "Derinlik", GrabMaxPagesLabel: "Maks. sayfa", GrabExtsLabel: "Uzantılar",
		GrabKeepDirs: "Site klasör yapısını koru", GrabRobots: "robots.txt kurallarına uy", GrabSitemap: "sitemap.xml tara",
		GrabStartScan: "Taramayı başlat", GrabStopScan: "Durdur", GrabResumeScan: "Sürdür", GrabStatsFmt: "Sayfalar: %d • Bulunan: %d • Kuyrukta: %d",
		GrabFilterSearch: "Bulunan dosyaları filtrele...", GrabDownloadSelFmt: "İndir (%d)", GrabSaveProject: "Projeyi kaydet",
		GrabProjectsHeader: "Kayıtlı yakalayıcı projeleri", GrabRunProject: "Çalıştır", GrabErrNoSelection: "En az bir dosya seçin",
		GrabCatAll: "Tümü", GrabCatMusic: "Müzik", GrabCatImages: "Görseller", GrabCatDocs: "Belgeler", GrabCatProgs: "Programlar", GrabArc: "Arşivler",
		GrabIntroTitle: "Site Toplayıcı Nasıl Çalışır", GrabStepGuide: "1. Sayfa adresini yapıştırın  •  2. Taramayı başlatın  •  3. İstediğiniz dosyaları seçip indirin.",
		GrabAdvancedOpts: "Tarama seçenekleri", GrabNoFilesFound: "Bu sayfada seçilen filtreyle eşleşen indirilebilir dosya bulunamadı.",
		CtxUnpackNow: "Arşivi şimdi çıkar", CtxScanNow: "Antivirüs ile tara", CtxMoveFolder: "Klasöre taşı...",
		CtxMoveQueue: "Kuyruğa taşı", CtxMoveUp: "Yukarı taşı", CtxMoveDown: "Aşağı taşı", CtxImport: "Listeyi içe aktar...",
		CtxExportJSON: "Dışa aktar (JSON)...", CtxExportLn: "Bağlantıları dışa aktar (.txt)...", ImportSuccessFmt: "%d bağlantı içe aktarıldı (%s)",
		ExportSuccessFmt: "Dışa aktarıldı: %s", UnpackStartedToast: "Arşivler arka planda çıkarılıyor", ScanStartedToast: "Antivirüs taraması başlatıldı",
		MoveFolderTitle: "Hedef klasör seçin", MoveOk: "Dosyalar taşındı", PopconfirmDeleteTitle: "Seçili öğe silinsin mi?",
		PopconfirmDeleteDesc: "Görev indirme listesinden kaldırılır.", PopconfirmConfirm: "Sil", ProfileHeader: "Trafik profili", ProfileAuto: "Otomatik",
		QuotaHeader: "Veri kotası", QuotaCarryOn: "Yine de devam et", PlanFreeHoursActive: "Ücretsiz gece saatleri etkin", PlanMeteredLabel: "Ölçülü bağlantı",
		QueueNewTitle: "Yeni kuyruk", QueueNewPlaceholder: "Kuyruk adı (ör. Gece)", QueueCreateBtn: "Oluştur", QStartAll: "Tümünü başlat",
		DetailConnsLabel: "Bağlantılar", DetailSpeedLimitLabel: "Hız sınırı (KB/sn)", TorStopSharing: "Göndermeyi durdur", TorShareAgain: "Yeniden gönder",
		TorCustomLimits: "Torrent gönderme ve oran sınırları", TorTrackersEdit: "İzleyicileri düzenle", TorTrackersSave: "İzleyicileri kaydet",
		TorTrackersPlaceholder: "Her satıra bir izleyici URL'si", TorTrackersSaved: "İzleyiciler güncellendi", TorShareToggled: "Gönderim durumu güncellendi",
		BridgeHoverDesc: "Tarayıcı köprüsü Native Messaging ve localhost üzerinden bağlantıları ve çerezleri alır.", SettingsTabQueues: "Otomasyon",
		SettingsStartPaused: "Yeni indirmeleri duraklatılmış ekle", SettingsEarlyStart: "Yakalandığında ön indirmeyi başlat", SettingsChecksums: "Sağlama toplamlarını otomatik doğrula",
		SettingsAutoRefresh: "Süresi dolan bağlantıları otomatik yenile", SettingsUnpackOn: "Biten arşivleri otomatik çıkar", SettingsUnpackDelete: "Çıkardıktan sonra arşivi sil",
		SettingsScanOn: "Tamamlanan dosyaları antivirüsle tara", SettingsScanProgram: "Antivirüs yürütülebilir dosyası", SettingsScanArgs: "Tarayıcı argümanları",
		SettingsSoundsOn: "Tamamlandığında sesli bildirim çal", SettingsSkipSites: "Yok sayılan siteler", SettingsSkipSitesHint: "Alan adı eklemek için Enter'a basın",
		SettingsPlanFreeOn: "Ücretsiz gece tarifesi saatlerini etkinleştir", SettingsPlanStart: "Başlangıç (SS:DD)", SettingsPlanEnd: "Bitiş (SS:DD)",
		SettingsPlanMetered: "Ölçülü ağlarda büyük indirmeleri duraklat", SettingsQuotaLimitMB: "Veri kotası MB (0 = kapalı)",
		SettingsMultiNetMode: "Çoklu ağ birleştirme modu", SettingsKeyBypass: "Yakalama atlama tuşu",
		ExtGuideStepTitle1: "Uzantılar", ExtGuideStepTitle2: "Paketi yükle", ExtGuideStepTitle3: "Eşleştir",
	})

	apply("uk", fullPackExtra{
		CtxRedownload: "Завантажити знову", CtxToggleDetails: "Показати / сховати деталі", CtxDeleteFile: "Видалити разом із файлом",
		CtxClearCompleted: "Очистити завершені", CtxClearHistory: "Очистити всю історію...",
		ClearHistoryTitle: "Очистити всю історію?", ClearHistoryDesc: "Видалити всі записи зі списку завантажень?",
		ClearHistoryWithFile: "Також видалити завантажені файли з диска", ClearHistoryConfirm: "Очистити",
		UpdateModalTitle: "Оновлення VivaZipline", UpdateHide: "Сховати", UpdateVerifying: "Перевірка SHA-256...", UpdRetry: "Повторити",
		SettingsAutoGroup: "Автогрупування файлів у теки категорій", SettingsAutoGroupHint: "Архіви, Програми, Відео, Музика, Документи, Зображення, Торренти.",
		SettingsGroupFolders: "Теки категорій та розширення", SettingsResetGroups: "Скинути", SettingsTabGrp: "Групування",
		AboutChangelogHeader: "Історія версій", AboutLinksHeader: "Посилання", TabTorPeersShort: "Піри",
		AddPickTorrent: "Обрати .torrent", AddPickTorrentDlg: "Оберіть файл .torrent",
		TorMetaTitle: "Зведення торрента", TorPiecesFmt: "%d частин по %s", TorTrackersFmt: "%d трекерів", TorPrivate: "Приватний",
		TorFilesSummaryFmt: "Обрано: %d з %d (%s)", TorSelectAll: "Усі", TorSelectNone: "Зняти",
		TorSequential: "Послідовне завантаження (для відео)", TorFirstLast: "Спочатку перші й останні частини", TorNeedMetaWait: "Magnet — список файлів завантажується від пірів.",
		TorExistsFmt: "Вже у списку: %s", TorPrioLow: "Низький", TorPrioNormal: "Звичайний", TorPrioHigh: "Високий", TorSkip: "Пропуск",
		TabTorOverview: "Огляд і частини", TabTorFiles: "Файли", TabTorPeers: "Піри та трекери",
		TorSeeding: "Роздача", TorCheckingFmt: "Перевірка %d%%", TorFetchingMetaFmt: "Метадані %d%%",
		TorUploadLabel: "Віддача", TorUploadedLabel: "Віддано", TorRatioLabel: "Рейтинг",
		TorPeersSeedsFmt: "Піри: %d (сідів: %d, відомо: %d)", TorHashLabel: "Інфо-хеш", TorRecheck: "Перевірити цілісність",
		TorCopyMagnet: "Копіювати Magnet", TorCopiedMagnet: "Magnet-посилання скопійовано", TorPeersHeader: "Підключені піри", TorTrackersHeader: "Трекер-сервери",
		TorNoPeers: "Немає підключених пірів", TorNoTrackers: "Трекери не задані (працює DHT / PEX)", SettingsTabTorrents: "Торренти",
		SettingsTorPort: "Порт вхідних з'єднань (0 = авто)", SettingsTorMaxPeers: "Макс. пірів на торрент", SettingsTorUpLimit: "Ліміт віддачі (КБ/с, 0 = без ліміту)",
		SettingsTorSeedRat: "Роздавати до рейтингу (0 = стоп)", SettingsTorSeedMin: "Макс. час роздачі (хв)", SettingsTorDHT: "Пошук пірів без трекера (DHT)",
		SettingsTorPortMap: "Автопрокидання порту (UPnP / NAT-PMP)", SettingsTorChkDone: "Перевіряти хеш після завершення", SettingsTorEnc: "Шифрування протоколу",
		SettingsTorEncPref: "Надавати перевагу", SettingsTorEncReq: "Вимагати", SettingsTorEncPlain: "Вимк.", SettingsTorAssoc: "Асоціювати .torrent та magnet-посилання",
		CtxUpdateLink: "Оновити посилання...", RefreshLinkTitle: "Оновити посилання завантаження", RefreshLinkDesc: "Вставте нове посилання, якщо термін дії попереднього минув.",
		RefreshLinkCurrent: "Поточне посилання", RefreshLinkNew: "Нове посилання (http/https)", RefreshLinkPaste: "Вставити", RefreshLinkBrowser: "Знайти в браузері",
		RefreshLinkApply: "Продовжити", RefreshLinkSuccess: "Посилання оновлено — продовжуємо", RefreshLinkBrowserM: "Сторінку відкрито — натисніть посилання ще раз",
		ChangelogLoading: "Завантаження історії версій з GitHub...", ChangelogRefresh: "Оновити", CtxShowQR: "Показати QR-код...",
		QRModalTitle: "QR-код", QRModalDesc: "Відскануйте у VivaZipline на телефоні для передачі посилання",
		CmdPaletteTitle: "Палітра команд", CmdPaletteHint: "Пошук команд, профілів або завантажень...", CmdPaletteEmpty: "Відповідних команд не знайдено",
		CmdGroupActions: "Дії", CmdGroupProfiles: "Профілі трафіку", CmdGroupDownloads: "Завантаження",
		AddCloudHeaderFmt: "Хмарна тека (%s) • %d файлів", AddCloudMoreNote: "Показано частину файлів", AddErrInvalidURL: "Введіть коректне посилання HTTP/HTTPS/FTP або magnet",
		GrabSiteTitle: "Грабер сайтів", GrabSiteDesc: "Проскануйте сайт або оберіть посилання зі сторінки браузера.", GrabLinksTitle: "Посилання сторінки",
		GrabScopeSite: "Цей сайт", GrabScopeDomain: "Домен", GrabScopeFolder: "Тека", GrabDepthLabel: "Глибина", GrabMaxPagesLabel: "Макс. сторінок", GrabExtsLabel: "Розширення",
		GrabKeepDirs: "Зберігати структуру тек сайту", GrabRobots: "Враховувати robots.txt", GrabSitemap: "Читати sitemap.xml",
		GrabStartScan: "Почати скан", GrabStopScan: "Зупинити", GrabResumeScan: "Продовжити", GrabStatsFmt: "Сторінок: %d • Знайдено: %d • В черзі: %d",
		GrabFilterSearch: "Фільтр знайдених файлів...", GrabDownloadSelFmt: "Завантажити (%d)", GrabSaveProject: "Зберегти проєкт",
		GrabProjectsHeader: "Збережені проєкти грабера", GrabRunProject: "Запуск", GrabErrNoSelection: "Оберіть хоча б один файл",
		GrabCatAll: "Усі", GrabCatMusic: "Музика", GrabCatImages: "Зображення", GrabCatDocs: "Документи", GrabCatProgs: "Програми", GrabArc: "Архіви",
		GrabIntroTitle: "Як працює грабер сайтів", GrabStepGuide: "1. Вставте URL сторінки або каталогу  •  2. Натисніть «Сканувати»  •  3. Позначте потрібні файли й завантажте.",
		GrabAdvancedOpts: "Параметри обходу", GrabNoFilesFound: "За вибраним фільтром на сторінці не знайдено файлів для завантаження.",
		CtxUnpackNow: "Розпакувати архів зараз", CtxScanNow: "Перевірити антивірусом", CtxMoveFolder: "Перемістити до теки...",
		CtxMoveQueue: "Перенести в чергу", CtxMoveUp: "Вгору", CtxMoveDown: "Вниз", CtxImport: "Імпорт посилань / списку...",
		CtxExportJSON: "Експорт списку (JSON)...", CtxExportLn: "Експорт посилань (.txt)...", ImportSuccessFmt: "Імпортовано посилань: %d (%s)",
		ExportSuccessFmt: "Список збережено: %s", UnpackStartedToast: "Розпакування архівів у фоні", ScanStartedToast: "Запущено перевірку антивірусом",
		MoveFolderTitle: "Оберіть нову теку", MoveOk: "Файли переміщено", PopconfirmDeleteTitle: "Видалити вибране завантаження?",
		PopconfirmDeleteDesc: "Завдання буде прибрано зі списку.", PopconfirmConfirm: "Видалити", ProfileHeader: "Профіль трафіку", ProfileAuto: "Авто",
		QuotaHeader: "Ліміт трафіку", QuotaCarryOn: "Продовжити понад ліміт", PlanFreeHoursActive: "Нічні безкоштовні години активні", PlanMeteredLabel: "Лімітне підключення",
		QueueNewTitle: "Нова черга", QueueNewPlaceholder: "Назва черги (напр. Ніч)", QueueCreateBtn: "Створити", QStartAll: "Запустити все",
		DetailConnsLabel: "Потоки", DetailSpeedLimitLabel: "Ліміт швидкості (КБ/с)", TorStopSharing: "Зупинити роздачу", TorShareAgain: "Відновити роздачу",
		TorCustomLimits: "Обмеження віддачі та роздачі", TorTrackersEdit: "Редагувати трекери", TorTrackersSave: "Зберегти трекери",
		TorTrackersPlaceholder: "Один URL трекера на рядок", TorTrackersSaved: "Трекери оновлено", TorShareToggled: "Стан роздачі змінено",
		BridgeHoverDesc: "Міст браузера приймає перехоплені завантаження та cookie через Native Messaging і localhost.", SettingsTabQueues: "Автоматизація",
		SettingsStartPaused: "Додавати нові завантаження на паузі", SettingsEarlyStart: "Починати передзавантаження при перехопленні", SettingsChecksums: "Автоперевірка контрольних сум",
		SettingsAutoRefresh: "Автоматично оновлювати застарілі посилання", SettingsUnpackOn: "Автоматично розпаковувати архіви", SettingsUnpackDelete: "Видаляти архів після розпакування",
		SettingsScanOn: "Перевіряти готові файли антивірусом", SettingsScanProgram: "Виконуваний файл антивірусу", SettingsScanArgs: "Аргументи сканера",
		SettingsSoundsOn: "Звукові сповіщення про завершення", SettingsSkipSites: "Виключені сайти", SettingsSkipSitesHint: "Натисніть Enter для додавання домену",
		SettingsPlanFreeOn: "Увімкнути нічні / пільгові години", SettingsPlanStart: "Початок (ГГ:ХХ)", SettingsPlanEnd: "Кінець (ГГ:ХХ)",
		SettingsPlanMetered: "Призупиняти великі файли в лімітній мережі", SettingsQuotaLimitMB: "Ліміт трафіку в МБ (0 = вимк.)",
		SettingsMultiNetMode: "Режим кількох мереж", SettingsKeyBypass: "Клавіша обходу перехоплення",
		ExtGuideStepTitle1: "Розширення", ExtGuideStepTitle2: "Завантаження", ExtGuideStepTitle3: "Підтвердження",
	})

	apply("be", fullPackExtra{
		CtxRedownload: "Спампаваць зноў", CtxToggleDetails: "Паказаць / схаваць дэталі", CtxDeleteFile: "Выдаліць разам з файлам",
		CtxClearCompleted: "Ачысціць завершаныя", CtxClearHistory: "Ачысціць усю гісторыю...",
		ClearHistoryTitle: "Ачысціць усю гісторыю?", ClearHistoryDesc: "Выдаліць усе запісы са спісу спамповак?",
		ClearHistoryWithFile: "Таксама выдаліць файлы з дыска", ClearHistoryConfirm: "Ачысціць",
		UpdateModalTitle: "Абнаўленне VivaZipline", UpdateHide: "Схаваць", UpdateVerifying: "Праверка SHA-256...", UpdRetry: "Паўтарыць",
		SettingsAutoGroup: "Аўтаматычная групоўка па папках катэгорый", SettingsAutoGroupHint: "Архівы, Праграмы, Відэа, Музыка, Дакументы, Выявы і Торэнты.",
		SettingsGroupFolders: "Папкі катэгорый і пашырэнні", SettingsResetGroups: "Скінуць", SettingsTabGrp: "Групоўка",
		AboutChangelogHeader: "Гісторыя версій", AboutLinksHeader: "Спасылкі", TabTorPeersShort: "Піры",
		AddPickTorrent: "Выбраць .torrent", AddPickTorrentDlg: "Выберыце файл .torrent",
		TorMetaTitle: "Зводка торэнта", TorPiecesFmt: "%d частак па %s", TorTrackersFmt: "%d трэкераў", TorPrivate: "Прыватны",
		TorFilesSummaryFmt: "Выбрана: %d з %d (%s)", TorSelectAll: "Усе", TorSelectNone: "Зняць",
		TorSequential: "Паслядоўная спампоўка (для відэа)", TorFirstLast: "Спачатку першыя і апошнія часткі", TorNeedMetaWait: "Magnet — спіс файлаў загружаецца ад піраў.",
		TorExistsFmt: "Ужо ў спісе: %s", TorPrioLow: "Нізкі", TorPrioNormal: "Звычайны", TorPrioHigh: "Высокі", TorSkip: "Пропуск",
		TabTorOverview: "Агляд і часткі", TabTorFiles: "Файлы", TabTorPeers: "Піры і трэкеры",
		TorSeeding: "Раздача", TorCheckingFmt: "Праверка %d%%", TorFetchingMetaFmt: "Метаданыя %d%%",
		TorUploadLabel: "Аддача", TorUploadedLabel: "Аддадзена", TorRatioLabel: "Рэйтынг",
		TorPeersSeedsFmt: "Піры: %d (сідаў: %d, вядома: %d)", TorHashLabel: "Інфа-хэш", TorRecheck: "Праверыць цэласнасць",
		TorCopyMagnet: "Капіраваць Magnet", TorCopiedMagnet: "Magnet-спасылка скапіравана", TorPeersHeader: "Падлучаныя піры", TorTrackersHeader: "Трэкеры",
		TorNoPeers: "Няма падлучаных піраў", TorNoTrackers: "Трэкеры не зададзены (працуе DHT)", SettingsTabTorrents: "Торэнты",
		SettingsTorPort: "Порт уваходных злучэнняў (0 = аўта)", SettingsTorMaxPeers: "Макс. піраў на торэнт", SettingsTorUpLimit: "Ліміт аддачы (КБ/с, 0 = без ліміту)",
		SettingsTorSeedRat: "Раздаваць да рэйтынгу (0 = стоп)", SettingsTorSeedMin: "Макс. час раздачы (хв)", SettingsTorDHT: "Пошук піраў без трэкера (DHT)",
		SettingsTorPortMap: "Аўтапракідванне порта (UPnP)", SettingsTorChkDone: "Правяраць хэшы пасля завяршэння", SettingsTorEnc: "Шыфраванне пратакола",
		SettingsTorEncPref: "Пераважна", SettingsTorEncReq: "Патрабаваць", SettingsTorEncPlain: "Выкл.", SettingsTorAssoc: "Асацыяваць .torrent і magnet-спасылкі",
		CtxUpdateLink: "Абнавіць спасылку...", RefreshLinkTitle: "Абнавіць спасылку спампоўкі", RefreshLinkDesc: "Устаўце новую спасылку, калі тэрмін старой скончыўся.",
		RefreshLinkCurrent: "Бягучая спасылка", RefreshLinkNew: "Новая спасылка (http/https)", RefreshLinkPaste: "Уставіць", RefreshLinkBrowser: "Знайсці ў браўзеры",
		RefreshLinkApply: "Працягнуць", RefreshLinkSuccess: "Спасылка абноўлена — працягваем", RefreshLinkBrowserM: "Старонка адкрыта — націсніце спасылку зноў",
		ChangelogLoading: "Загрузка гісторыі версій з GitHub...", ChangelogRefresh: "Абнавіць", CtxShowQR: "Паказаць QR-код...",
		QRModalTitle: "QR-код", QRModalDesc: "Адсканіруйце ў VivaZipline на тэлефоне для перадачы спасылкі",
		CmdPaletteTitle: "Палітра каманд", CmdPaletteHint: "Пошук каманд, профіляў або спамповак...", CmdPaletteEmpty: "Падыходных каманд не знойдзена",
		CmdGroupActions: "Дзеянні", CmdGroupProfiles: "Профілі трафіку", CmdGroupDownloads: "Спампоўкі",
		AddCloudHeaderFmt: "Воблачная папка (%s) • %d файлаў", AddCloudMoreNote: "Паказана частка файлаў", AddErrInvalidURL: "Увядзіце карэктную спасылку HTTP/HTTPS/FTP або magnet",
		GrabSiteTitle: "Грабер сайтаў", GrabSiteDesc: "Праскануйце сайт або абярыце спасылкі са старонкі браўзера.", GrabLinksTitle: "Спасылкі са старонкі",
		GrabScopeSite: "Гэты сайт", GrabScopeDomain: "Дамен", GrabScopeFolder: "Папка", GrabDepthLabel: "Глыбіня", GrabMaxPagesLabel: "Макс. старонак", GrabExtsLabel: "Пашырэнні",
		GrabKeepDirs: "Захоўваць структуру папак сайта", GrabRobots: "Улічваць robots.txt", GrabSitemap: "Чытаць sitemap.xml",
		GrabStartScan: "Пачаць скан", GrabStopScan: "Спыніць", GrabResumeScan: "Працягнуць", GrabStatsFmt: "Старонак: %d • Знойдзена: %d • У чарзе: %d",
		GrabFilterSearch: "Фільтр знойдзеных файлаў...", GrabDownloadSelFmt: "Спампаваць (%d)", GrabSaveProject: "Захаваць праект",
		GrabProjectsHeader: "Захаваныя праекты грабера", GrabRunProject: "Запуск", GrabErrNoSelection: "Выберыце хаця б адзін файл",
		GrabCatAll: "Усе", GrabCatMusic: "Музыка", GrabCatImages: "Выявы", GrabCatDocs: "Дакументы", GrabCatProgs: "Праграмы", GrabArc: "Архівы",
		GrabIntroTitle: "Як працуе грабер сайтаў", GrabStepGuide: "1. Устаўце адрас старонкі  •  2. Націсніце «Сканаваць»  •  3. Адзначце патрэбныя файлы і спампуйце.",
		GrabAdvancedOpts: "Параметры абходу", GrabNoFilesFound: "Па абраным фільтры на старонцы не знойдзена файлаў для спампоўкі.",
		CtxUnpackNow: "Распакаваць архіў зараз", CtxScanNow: "Праверыць антывірусам", CtxMoveFolder: "Перамясціць у папку...",
		CtxMoveQueue: "Перанесці ў чаргу", CtxMoveUp: "Вышэй", CtxMoveDown: "Ніжэй", CtxImport: "Імпарт спасылак / спісу...",
		CtxExportJSON: "Экспарт спісу (JSON)...", CtxExportLn: "Экспарт спасылак (.txt)...", ImportSuccessFmt: "Імпартавана спасылак: %d (%s)",
		ExportSuccessFmt: "Спіс захаваны: %s", UnpackStartedToast: "Распакоўка архіваў запушчана", ScanStartedToast: "Запушчана праверка антывірусам",
		MoveFolderTitle: "Выберыце новую папку", MoveOk: "Файлы перамешчаны", PopconfirmDeleteTitle: "Выдаліць абраную спампоўку?",
		PopconfirmDeleteDesc: "Задача будзе прыбрана са спісу.", PopconfirmConfirm: "Выдаліць", ProfileHeader: "Профіль трафіку", ProfileAuto: "Аўта",
		QuotaHeader: "Ліміт трафіку", QuotaCarryOn: "Працягнуць звыш ліміту", PlanFreeHoursActive: "Начныя бясплатныя гадзіны актыўныя", PlanMeteredLabel: "Лімітная сетка",
		QueueNewTitle: "Новая чарга", QueueNewPlaceholder: "Назва чаргі (напр. Ноч)", QueueCreateBtn: "Стварыць", QStartAll: "Запусціць усё",
		DetailConnsLabel: "Патокі", DetailSpeedLimitLabel: "Ліміт хуткасці (КБ/с)", TorStopSharing: "Спыніць раздачу", TorShareAgain: "Аднавіць раздачу",
		TorCustomLimits: "Абмежаванні аддачы і раздачы", TorTrackersEdit: "Рэдагаваць трэкеры", TorTrackersSave: "Захаваць трэкеры",
		TorTrackersPlaceholder: "Адзін URL трэкера на радок", TorTrackersSaved: "Трэкеры абноўлены", TorShareToggled: "Стан раздачы зменены",
		BridgeHoverDesc: "Мост браўзера прымае перахопленыя спасылкі і cookie праз Native Messaging і localhost.", SettingsTabQueues: "Аўтаматызацыя",
		SettingsStartPaused: "Дадаваць новыя спампоўкі на паўзе", SettingsEarlyStart: "Пачынаць перадзагрузку адразу", SettingsChecksums: "Аўтаправерка кантрольных сум",
		SettingsAutoRefresh: "Аўтаматычна абнаўляць пратэрмінаваныя спасылкі", SettingsUnpackOn: "Аўтаматычна распакоўваць архівы", SettingsUnpackDelete: "Выдаляць архіў пасля распакоўкі",
		SettingsScanOn: "Правяраць гатовыя файлы антывірусам", SettingsScanProgram: "Праграма антывіруса", SettingsScanArgs: "Аргументы сканера",
		SettingsSoundsOn: "Гукавыя апавяшчэнні па завяршэнні", SettingsSkipSites: "Выключаныя сайты", SettingsSkipSitesHint: "Націсніце Enter для дадання дамена",
		SettingsPlanFreeOn: "Уключыць начныя бясплатныя гадзіны", SettingsPlanStart: "Пачатак (ГГ:ХХ)", SettingsPlanEnd: "Канец (ГГ:ХХ)",
		SettingsPlanMetered: "Спыняць буйныя спампоўкі ў лімітнай сетцы", SettingsQuotaLimitMB: "Ліміт трафіку ў МБ (0 = выкл.)",
		SettingsMultiNetMode: "Рэжым некалькіх сетак", SettingsKeyBypass: "Клавіша абыходу перахопу",
		ExtGuideStepTitle1: "Пашырэнні", ExtGuideStepTitle2: "Загрузка пакета", ExtGuideStepTitle3: "Пацвярджэнне",
	})

	apply("de", fullPackExtra{
		CtxRedownload: "Erneut laden", CtxToggleDetails: "Details ein-/ausblenden", CtxDeleteFile: "Mit Datei löschen",
		CtxClearCompleted: "Abgeschlossene leeren", CtxClearHistory: "Gesamten Verlauf leeren...",
		ClearHistoryTitle: "Gesamten Verlauf leeren?", ClearHistoryDesc: "Alle Einträge aus der Download-Liste entfernen?",
		ClearHistoryWithFile: "Heruntergeladene Dateien auch von der Festplatte löschen", ClearHistoryConfirm: "Alles leeren",
		UpdateModalTitle: "VivaZipline Update", UpdateHide: "Ausblenden", UpdateVerifying: "SHA-256 wird geprüft...", UpdRetry: "Wiederholen",
		SettingsAutoGroup: "Dateien automatisch in Kategorieordner sortieren", SettingsAutoGroupHint: "Archive, Programme, Video, Musik, Dokumente, Bilder und Torrents.",
		SettingsGroupFolders: "Kategorieordner & Dateiendungen", SettingsResetGroups: "Zurücksetzen", SettingsTabGrp: "Gruppierung",
		AboutChangelogHeader: "Versionsverlauf", AboutLinksHeader: "Links", TabTorPeersShort: "Peers",
		AddPickTorrent: ".torrent wählen", AddPickTorrentDlg: ".torrent-Datei auswählen",
		TorMetaTitle: "Torrent-Übersicht", TorPiecesFmt: "%d Teile (%s)", TorTrackersFmt: "%d Tracker", TorPrivate: "Privat",
		TorFilesSummaryFmt: "Ausgewählt: %d / %d (%s)", TorSelectAll: "Alle", TorSelectNone: "Keine",
		TorSequential: "Sequenzieller Download (für Videos)", TorFirstLast: "Erste und letzte Teile zuerst", TorNeedMetaWait: "Magnet — Dateiliste wird von Peers geladen.",
		TorExistsFmt: "Bereits in Liste: %s", TorPrioLow: "Niedrig", TorPrioNormal: "Normal", TorPrioHigh: "Hoch", TorSkip: "Überspr.",
		TabTorOverview: "Übersicht", TabTorFiles: "Dateien", TabTorPeers: "Peers & Tracker",
		TorSeeding: "Seeding", TorCheckingFmt: "Prüfung %d%%", TorFetchingMetaFmt: "Metadaten %d%%",
		TorUploadLabel: "Upload", TorUploadedLabel: "Hochgeladen", TorRatioLabel: "Ratio",
		TorPeersSeedsFmt: "Peers: %d (Seeds: %d, bekannt: %d)", TorHashLabel: "Info-Hash", TorRecheck: "Integrität prüfen",
		TorCopyMagnet: "Magnet kopieren", TorCopiedMagnet: "Magnet-Link kopiert", TorPeersHeader: "Verbundene Peers", TorTrackersHeader: "Tracker",
		TorNoPeers: "Keine verbundenen Peers", TorNoTrackers: "Keine Tracker (DHT aktiv)", SettingsTabTorrents: "Torrents",
		SettingsTorPort: "Eingangsport (0 = Auto)", SettingsTorMaxPeers: "Max. Peers pro Torrent", SettingsTorUpLimit: "Upload-Limit (KB/s, 0 = unbegrenzt)",
		SettingsTorSeedRat: "Seeden bis Ratio (0 = stoppen)", SettingsTorSeedMin: "Max. Seed-Dauer (Minuten)", SettingsTorDHT: "Dezentrale Peersuche (DHT)",
		SettingsTorPortMap: "Automatische Portfreigabe (UPnP)", SettingsTorChkDone: "Hashes nach Abschluss prüfen", SettingsTorEnc: "Protokollverschlüsselung",
		SettingsTorEncPref: "Bevorzugt", SettingsTorEncReq: "Erforderlich", SettingsTorEncPlain: "Aus", SettingsTorAssoc: ".torrent-Dateien und Magnet-Links verknüpfen",
		CtxUpdateLink: "Link aktualisieren...", RefreshLinkTitle: "Download-Link aktualisieren", RefreshLinkDesc: "Abgelaufenen Link ersetzen, um den Download fortzusetzen.",
		RefreshLinkCurrent: "Aktueller Link", RefreshLinkNew: "Neuer Link (http/https)", RefreshLinkPaste: "Einfügen", RefreshLinkBrowser: "Im Browser suchen",
		RefreshLinkApply: "Fortsetzen", RefreshLinkSuccess: "Link aktualisiert — Download läuft weiter", RefreshLinkBrowserM: "Quellseite geöffnet — Link erneut anklicken",
		ChangelogLoading: "Versionsverlauf wird von GitHub geladen...", ChangelogRefresh: "Aktualisieren", CtxShowQR: "QR-Code anzeigen...",
		QRModalTitle: "QR-Code", QRModalDesc: "Mit VivaZipline auf Android scannen",
		CmdPaletteTitle: "Befehlspalette", CmdPaletteHint: "Befehle, Profile oder Downloads suchen...", CmdPaletteEmpty: "Keine passenden Einträge gefunden",
		CmdGroupActions: "Aktionen", CmdGroupProfiles: "Traffic-Profile", CmdGroupDownloads: "Downloads",
		AddCloudHeaderFmt: "%s Cloud-Ordner • %d Dateien", AddCloudMoreNote: "Teilweise Liste angezeigt", AddErrInvalidURL: "Gültige HTTP/HTTPS/FTP- oder Magnet-URL eingeben",
		GrabSiteTitle: "Site-Grabber", GrabSiteDesc: "Website durchsuchen oder Seitenlinks gezielt herunterladen.", GrabLinksTitle: "Seitenlinks",
		GrabScopeSite: "Diese Site", GrabScopeDomain: "Domain", GrabScopeFolder: "Ordner", GrabDepthLabel: "Tiefe", GrabMaxPagesLabel: "Max. Seiten", GrabExtsLabel: "Dateiendungen",
		GrabKeepDirs: "Ordnerstruktur beibehalten", GrabRobots: "robots.txt beachten", GrabSitemap: "sitemap.xml lesen",
		GrabStartScan: "Scan starten", GrabStopScan: "Stopp", GrabResumeScan: "Fortsetzen", GrabStatsFmt: "Seiten: %d • Gefunden: %d • Warteschlange: %d",
		GrabFilterSearch: "Gefundene Dateien filtern...", GrabDownloadSelFmt: "Laden (%d)", GrabSaveProject: "Projekt speichern",
		GrabProjectsHeader: "Gespeicherte Grabber-Projekte", GrabRunProject: "Starten", GrabErrNoSelection: "Mindestens eine Datei auswählen",
		GrabCatAll: "Alle", GrabCatMusic: "Musik", GrabCatImages: "Bilder", GrabCatDocs: "Dokumente", GrabCatProgs: "Programme", GrabArc: "Archive",
		GrabIntroTitle: "So funktioniert der Site Grabber", GrabStepGuide: "1. Seiten-URL einfügen  •  2. Scan starten (optional Dateityp wählen)  •  3. Gewünschte Dateien auswählen und laden.",
		GrabAdvancedOpts: "Crawler-Optionen", GrabNoFilesFound: "Keine passenden herunterladbaren Dateien auf dieser Seite gefunden.",
		CtxUnpackNow: "Archiv jetzt entpacken", CtxScanNow: "Mit Antivirus prüfen", CtxMoveFolder: "In Ordner verschieben...",
		CtxMoveQueue: "In Warteschlange verschieben", CtxMoveUp: "Nach oben", CtxMoveDown: "Nach unten", CtxImport: "Links importieren...",
		CtxExportJSON: "Liste exportieren (JSON)...", CtxExportLn: "Links exportieren (.txt)...", ImportSuccessFmt: "%d Links importiert (%s)",
		ExportSuccessFmt: "Export gespeichert: %s", UnpackStartedToast: "Archive werden entpackt", ScanStartedToast: "Virenprüfung gestartet",
		MoveFolderTitle: "Zielordner wählen", MoveOk: "Dateien verschoben", PopconfirmDeleteTitle: "Ausgewählten Download löschen?",
		PopconfirmDeleteDesc: "Der Eintrag wird aus der Liste entfernt.", PopconfirmConfirm: "Löschen", ProfileHeader: "Traffic-Profil", ProfileAuto: "Auto",
		QuotaHeader: "Datenkontingent", QuotaCarryOn: "Trotz Limit fortfahren", PlanFreeHoursActive: "Kostenlose Nachtstunden aktiv", PlanMeteredLabel: "Getaktete Verbindung",
		QueueNewTitle: "Neue Warteschlange", QueueNewPlaceholder: "Name (z. B. Nacht)", QueueCreateBtn: "Erstellen", QStartAll: "Alle starten",
		DetailConnsLabel: "Verbindungen", DetailSpeedLimitLabel: "Geschwindigkeitslimit (KB/s)", TorStopSharing: "Seeden stoppen", TorShareAgain: "Erneut seeden",
		TorCustomLimits: "Torrent Upload- & Seed-Limits", TorTrackersEdit: "Tracker bearbeiten", TorTrackersSave: "Tracker speichern",
		TorTrackersPlaceholder: "Eine Tracker-URL pro Zeile", TorTrackersSaved: "Tracker aktualisiert", TorShareToggled: "Seeding-Status aktualisiert",
		BridgeHoverDesc: "Die Browser-Brücke empfängt Links, Cookies und Seitenscans per Native Messaging und localhost.", SettingsTabQueues: "Automatisierung",
		SettingsStartPaused: "Neue Downloads pausiert hinzufügen", SettingsEarlyStart: "Vorab-Download beim Abfangen starten", SettingsChecksums: "Prüfsummen automatisch prüfen",
		SettingsAutoRefresh: "Abgelaufene Links automatisch erneuern", SettingsUnpackOn: "Fertige Archive automatisch entpacken", SettingsUnpackDelete: "Archiv nach Entpacken löschen",
		SettingsScanOn: "Fertige Dateien mit Antivirus prüfen", SettingsScanProgram: "Antivirus-Programm", SettingsScanArgs: "Scanner-Parameter",
		SettingsSoundsOn: "Signalton nach Abschluss abspielen", SettingsSkipSites: "Ignorierte Hosts", SettingsSkipSitesHint: "Enter drücken zum Hinzufügen",
		SettingsPlanFreeOn: "Kostenlose Nachtstunden aktivieren", SettingsPlanStart: "Beginn (HH:MM)", SettingsPlanEnd: "Ende (HH:MM)",
		SettingsPlanMetered: "Große Downloads in getakteten Netzen pausieren", SettingsQuotaLimitMB: "Datenvolumen MB (0 = aus)",
		SettingsMultiNetMode: "Multi-Netzwerk-Modus", SettingsKeyBypass: "Taste zum Umgehen",
		ExtGuideStepTitle1: "Erweiterungen", ExtGuideStepTitle2: "Paket laden", ExtGuideStepTitle3: "Koppeln",
	})
}
