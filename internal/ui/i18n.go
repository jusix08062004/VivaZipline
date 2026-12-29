package ui

import "strings"

// LangInfo describes a supported UI language.
type LangInfo struct {
	Code       string
	NativeName string
	ShortCode  string
	RTL        bool
}

// Strings holds every localized user-facing string in VivaZipline.
// Typed fields guarantee zero missing-key runtime lookups and zero per-frame map allocations.
type Strings struct {
	// Titlebar
	AddLink           string
	Start             string
	Pause             string
	Delete            string
	SearchLabel       string
	SearchPlaceholder string
	ThemeDark         string
	ThemeLight        string

	// Sidebar
	Categories    string
	CatAll        string
	CatActive     string
	CatCompleted  string
	CatQueues     string
	CatTorrents   string
	CatVideo      string
	QueuesHeader  string
	MainQueue     string
	QueueStart    string
	QueueStop     string
	BrowserPrefix string
	Settings      string

	// Download list & statuses
	DownloadsCountFmt string
	SpeedLabel        string
	LimitFmt          string
	Details           string
	EmptyTitle        string
	EmptySubtitle     string
	ThreadsWord       string
	ThreadsShortFmt   string
	PeersFmt          string
	ETADone           string
	StatusQueued      string
	StatusConnecting  string
	StatusDownloading string
	StatusPaused      string
	StatusCompleted   string
	StatusError       string

	// Context menu & history cleanup
	CtxCloseMenu          string
	CtxResume             string
	CtxPause              string
	CtxOpenFile           string
	CtxReveal             string
	CtxCopyURL            string
	CtxOpenWindow         string
	CtxDelete             string
	CtxRedownload         string
	CtxToggleDetails      string
	CtxDeleteFile         string
	CtxClearCompleted     string
	CtxClearHistory       string
	CtxPauseAll           string
	CtxResumeAll          string
	ClearHistoryTitle     string
	ClearHistoryDesc      string
	ClearHistoryWithFiles string
	ClearHistoryConfirm   string

	// Detail & inspector
	DetailSelectPrompt string
	DetailInWindow     string
	DetailHide         string
	InspectorTitle     string
	TabSegments        string
	TabSpeedChart      string
	TabConnLogs        string
	ThreadsPrefix      string
	SegDownloaded      string
	SegActive          string
	SegWaiting         string
	SegCountFmt        string
	SegTorrentFmt      string
	SegHLSFmt          string
	SegUnavailable     string
	SpeedChartTitle    string
	SpeedCurrent       string
	SpeedChartLabel    string
	LogsEmpty          string

	// Add Link modal
	AddTitle          string
	AddDesc           string
	AddURLLabel       string
	AddURLPlaceholder string
	AddProbe          string
	AddProbing        string
	AddAnalyzing      string
	AddClipboardNote  string
	AddNameLabel      string
	AddNameHolder     string
	AddDirLabel       string
	AddDirTitle       string
	AddBrowse         string
	AddQualityLabel   string
	AddQualityAuto    string
	AddQueueLabel     string
	AddQueueNone      string
	AddThreadsFmt     string
	AddThreadsLabel   string
	Cancel            string
	AddToQueue        string
	DownloadNow       string
	AddErrEmptyURL    string
	AddTorrentReady   string
	AddReady          string
	AddSizeFmt        string
	AddStreamFmt      string

	// Settings modal
	SettingsTitle         string
	SettingsDesc          string
	SettingsTabGeneral    string
	SettingsTabNetwork    string
	SettingsTabBrowser    string
	SettingsLanguage      string
	SettingsDefaultDir    string
	SettingsDefaultDirDlg string
	SettingsDefaultConns  string
	SettingsMaxActive     string
	SettingsKeepAwake     string
	SettingsTray          string
	SettingsAutostart     string
	SettingsClipMon       string
	SettingsSpeedLimitOn  string
	SettingsSpeedLimitKB  string
	SettingsProxyHeader   string
	ProxySystem           string
	ProxyDirect           string
	ProxyManual           string
	ProxyAddr             string
	ProxyUser             string
	ProxyPass             string
	BrowserBridgeStatus   string
	BrowserTakeover       string
	BrowserMinKB          string
	BrowserHint           string
	Save                  string
	SettingsSaved         string

	// Tray, Drop & Notifications
	TrayPauseAll    string
	TrayResumeAll   string
	TrayShow        string
	TrayQuit        string
	DropHit         string
	DropTitle       string
	DropSubtitle    string
	NotifyDoneTitle string

	// About dialog & Updates
	AboutTitle         string
	AboutDesc          string
	Close              string
	CheckUpdates       string
	CheckingUpdates    string
	UpdateAvailableFmt string
	UpToDate           string
	UpdateNow          string
	UpdateDownloadPkg  string
	UpdateOpenRelease  string
	UpdateDownloading  string
	UpdateInstalling   string
	UpdateAutoCheck    string
	UpdateBadgeFmt     string
	UpdateModalTitle   string
	UpdateHide         string
	UpdateVerifying    string
	UpdateRetry        string

	// Auto-grouping / category folders
	SettingsAutoGroup     string
	SettingsAutoGroupHint string
	SettingsGroupFolders  string
	SettingsResetGroups   string
	SettingsTabGroups     string

	// Localized units, themes, pairing, about links & browser bridge status
	UnitB                 string
	UnitKB                string
	UnitMB                string
	UnitGB                string
	UnitMBps              string
	UnitKBps              string
	ETALabel              string
	ThemeLabel            string
	ThemeOcean            string
	ThemeEmerald          string
	ThemeSunset           string
	ThemeNord             string
	PairTitle             string
	PairDescFmt           string
	PairAllow             string
	PairDeny              string
	AboutLinksHeader      string
	AboutChangelogHeader  string
	AboutRepo             string
	AboutAuthor           string
	AboutLicense          string
	AboutLibsHeader       string
	IconLabel             string
	IconAuto              string
	IconClassic           string
	FontLabel             string
	FontSystem            string
	ExtGuideTitle         string
	ExtGuideDesc          string
	ExtGuideStep1         string
	ExtGuideChromeStep2   string
	ExtGuideFirefoxStep2  string
	ExtGuideStep3         string
	ExtGuideCopy          string
	ExtGuideCopied        string
	ExtGuideOpenFolder    string
	ExtGuideOpenSettings  string
	ExtStatusNative       string
	ExtStatusHTTP         string
	ExtStatusOutdated     string
	ExtStatusNotPaired    string
	ExtStatusDisconnected string
	BrowserExtEnabled     string
	BrowserAutoStart      string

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

	// Link refresh & dynamic changelog
	TabTorPeersShort      string
	CtxUpdateLink         string
	RefreshLinkTitle      string
	RefreshLinkDesc       string
	RefreshLinkCurrent    string
	RefreshLinkNew        string
	RefreshLinkHolder     string
	RefreshLinkPaste      string
	RefreshLinkBrowser    string
	RefreshLinkApply      string
	RefreshLinkSuccess    string
	RefreshLinkBrowserMsg string
	ChangelogLoading      string
	ChangelogRefresh      string
	CtxShowQR             string
	QRModalTitle          string
	QRModalDesc           string

	// Command palette, cloud folders, site grabber, queues, profiles, quotas, unpack/scan & advanced settings
	CmdPaletteTitle        string
	CmdPaletteHint         string
	CmdPaletteEmpty        string
	CmdGroupActions        string
	CmdGroupProfiles       string
	CmdGroupDownloads      string
	AddCloudHeaderFmt      string
	AddCloudMoreNote       string
	AddErrInvalidURL       string
	GrabSiteTitle          string
	GrabSiteDesc           string
	GrabLinksTitle         string
	GrabURLPlaceholder     string
	GrabScopeSite          string
	GrabScopeDomain        string
	GrabScopeFolder        string
	GrabDepthLabel         string
	GrabMaxPagesLabel      string
	GrabExtsLabel          string
	GrabExtsHolder         string
	GrabKeepDirs           string
	GrabRobots             string
	GrabSitemap            string
	GrabStartScan          string
	GrabStopScan           string
	GrabResumeScan         string
	GrabStatsFmt           string
	GrabFilterSearch       string
	GrabDownloadSelFmt     string
	GrabSaveProject        string
	GrabProjectsHeader     string
	GrabRunProject         string
	GrabErrNoSelection     string
	GrabCatAll             string
	GrabCatMusic           string
	GrabCatImages          string
	GrabCatDocs            string
	GrabCatPrograms        string
	GrabCatArchives        string
	GrabIntroTitle         string
	GrabStepGuide          string
	GrabAdvancedOpts       string
	GrabNoFilesFound       string
	CtxUnpackNow           string
	CtxScanNow             string
	CtxMoveFolder          string
	CtxMoveQueue           string
	CtxMoveUp              string
	CtxMoveDown            string
	CtxImport              string
	CtxExportJSON          string
	CtxExportLinks         string
	ImportSuccessFmt       string
	ExportSuccessFmt       string
	UnpackStartedToast     string
	ScanStartedToast       string
	MoveFolderTitle        string
	MoveSuccessToast       string
	PopconfirmDeleteTitle  string
	PopconfirmDeleteDesc   string
	PopconfirmConfirm      string
	ProfileHeader          string
	ProfileAuto            string
	QuotaHeader            string
	QuotaCarryOn           string
	QuotaUsedFmt           string
	PlanFreeHoursActive    string
	PlanMeteredLabel       string
	QueueNewTitle          string
	QueueNewPlaceholder    string
	QueueCreateBtn         string
	QueueStartAll          string
	DetailConnsLabel       string
	DetailSpeedLimitLabel  string
	TorStopSharing         string
	TorShareAgain          string
	TorCustomLimits        string
	TorTrackersEdit        string
	TorTrackersSave        string
	TorTrackersPlaceholder string
	TorTrackersSaved       string
	TorShareToggled        string
	BridgeHoverDesc        string
	SettingsTabQueues      string
	SettingsStartPaused    string
	SettingsEarlyStart     string
	SettingsChecksums      string
	SettingsAutoRefresh    string
	SettingsUnpackOn       string
	SettingsUnpackDelete   string
	SettingsScanOn         string
	SettingsScanProgram    string
	SettingsScanArgs       string
	SettingsSoundsOn       string
	SettingsSkipSites      string
	SettingsSkipSitesHint  string
	SettingsPlanFreeOn     string
	SettingsPlanStart      string
	SettingsPlanEnd        string
	SettingsPlanMetered    string
	SettingsQuotaLimitMB   string
	SettingsMultiNetMode   string
	SettingsKeyBypass      string
	ExtGuideStepTitle1     string
	ExtGuideStepTitle2     string
	ExtGuideStepTitle3     string
}

// SupportedLanguages lists all 24 built-in UI languages.
var SupportedLanguages = []LangInfo{
	{Code: "ru", NativeName: "Русский", ShortCode: "RU"},
	{Code: "en", NativeName: "English", ShortCode: "EN"},
	{Code: "uz", NativeName: "Oʻzbekcha", ShortCode: "UZ"},
	{Code: "tk", NativeName: "Türkmençe", ShortCode: "TK"},
	{Code: "tt", NativeName: "Татарча", ShortCode: "TT"},
	{Code: "kk", NativeName: "Қазақша", ShortCode: "KK"},
	{Code: "ky", NativeName: "Кыргызча", ShortCode: "KY"},
	{Code: "az", NativeName: "Azərbaycanca", ShortCode: "AZ"},
	{Code: "tr", NativeName: "Türkçe", ShortCode: "TR"},
	{Code: "uk", NativeName: "Українська", ShortCode: "UK"},
	{Code: "be", NativeName: "Беларуская", ShortCode: "BE"},
	{Code: "de", NativeName: "Deutsch", ShortCode: "DE"},
	{Code: "fr", NativeName: "Français", ShortCode: "FR"},
	{Code: "es", NativeName: "Español", ShortCode: "ES"},
	{Code: "pt", NativeName: "Português", ShortCode: "PT"},
	{Code: "it", NativeName: "Italiano", ShortCode: "IT"},
	{Code: "pl", NativeName: "Polski", ShortCode: "PL"},
	{Code: "zh", NativeName: "中文", ShortCode: "ZH"},
	{Code: "ja", NativeName: "日本語", ShortCode: "JA"},
	{Code: "ko", NativeName: "한국어", ShortCode: "KO"},
	{Code: "ar", NativeName: "العربية", ShortCode: "AR", RTL: true},
	{Code: "hi", NativeName: "हिन्दी", ShortCode: "HI"},
	{Code: "fa", NativeName: "فارسی", ShortCode: "FA", RTL: true},
	{Code: "id", NativeName: "Bahasa Indonesia", ShortCode: "ID"},
}

var langDisplayNames = func() []string {
	out := make([]string, len(SupportedLanguages))
	for i, l := range SupportedLanguages {
		out[i] = l.NativeName
	}
	return out
}()

// LangIndex returns the index of code in SupportedLanguages, or 0 ("ru") if unknown.
func LangIndex(code string) int {
	code = normalizeLangCode(code)
	for i, l := range SupportedLanguages {
		if l.Code == code {
			return i
		}
	}
	return 0
}

// LangPack returns the Strings pack for code (defaulting to Russian).
func LangPack(code string) *Strings {
	code = normalizeLangCode(code)
	if p, ok := langPacks[code]; ok {
		return p
	}
	return langPacks["ru"]
}

// DetectDefaultLang picks the first matching supported language from OS preferences.
func DetectDefaultLang(preferred []string) string {
	for _, tag := range preferred {
		c := normalizeLangCode(tag)
		if _, ok := langPacks[c]; ok {
			return c
		}
	}
	return "ru"
}

func normalizeLangCode(tag string) string {
	tag = strings.ToLower(strings.TrimSpace(tag))
	if i := strings.IndexAny(tag, "-_"); i > 0 {
		tag = tag[:i]
	}
	return tag
}
