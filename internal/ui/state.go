package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/alert"
	"github.com/vivaui/viva/ui/chart"
	"github.com/vivaui/viva/ui/descriptions"
	"github.com/vivaui/viva/ui/inputnumber"
	"github.com/vivaui/viva/ui/inputtag"
	"github.com/vivaui/viva/ui/markdown"
	"github.com/vivaui/viva/ui/metriccard"
	"github.com/vivaui/viva/ui/popconfirm"
	"github.com/vivaui/viva/ui/skeleton"
	"github.com/vivaui/viva/ui/statistic"
	"github.com/vivaui/viva/ui/togglegroup"
	"github.com/vivaui/viva/ui/validate"

	"vivazipline/internal/bridge"
	"vivazipline/internal/engine"
)

// NavCategory selects the active sidebar filter.
type NavCategory uint8

const (
	CatAll NavCategory = iota
	CatActive
	CatCompleted
	CatQueues
	CatTorrents
	CatVideo
)

const postLimit = 256

// RowVM caches formatted strings for one download row so painting stays allocation-light.
type RowVM struct {
	View       engine.DLView
	IconTag    string
	Progress   float32
	Indet      bool
	PctText    string
	SizeText   string
	SpeedText  string
	ETAText    string
	ThreadText string
	StatusText string
}

// AddDialogState holds state for the "+ Add Link" modal.
type AddDialogState struct {
	Open         bool
	Probing      bool
	ProbeErr     string
	StatusNote   string
	Kind         string
	Mime         string
	Size         int64
	Variants     []engine.ProbeVariant
	VarLabels    []string
	VarIndices   []int
	QualityIdx   int
	QueueIdx     int
	QueueIDs     []string
	QueueNames   []string
	QueueIndices []int
	Conns        vivaui.SliderState
	URL          string
	Dir          string
	Name         string
	Torrent      *engine.TorrentProbeInfo
	TorSkip      []bool
	TorPrio      []int8
	TorSeq       bool
	TorEnds      bool
	Cloud        *engine.CloudFolderProbe
	CloudSel     []bool
	URLField     vivaui.FormFieldState
	Alert        *alert.Alert
	Skel1        *skeleton.State
	Skel2        *skeleton.State
}

// CategoryRuleVM represents one editable category folder rule in Settings.
type CategoryRuleVM struct {
	Name string
	Exts string
}

// SettingsDialogState holds state for the Settings modal.
type SettingsDialogState struct {
	Open            bool
	Tab             int
	Error           string
	Dir             string
	MaxActive       string
	SpeedKB         string
	ProxyURL        string
	ProxyUser       string
	ProxyPass       string
	ExtMinKB        string
	Conns           vivaui.SliderState
	CategoryFolders bool
	CatRows         []CategoryRuleVM
	KeepAwake       bool
	ClipMonitor     bool
	Tray            bool
	Autostart       bool
	SpeedOn         bool
	ProxyMode       int // 0=system, 1=direct, 2=manual
	ExtTakeover     bool
	ExtEnabled      bool
	ExtAutoStart    bool
	AutoUpdate      bool
	LangIdx         int
	LangOpen        bool
	ThemeIdx        int
	IconIdx         int
	FontIdx         int
	TorPort         string
	TorMaxPeers     string
	TorUpKB         string
	TorSeedRatio    string
	TorSeedMins     string
	TorEncIdx       int
	TorDHT          bool
	TorPortMap      bool
	TorCheckDone    bool
	TorAssoc        bool
	TorAssocSupport bool
	StartPaused     bool
	EarlyStart      bool
	Checksums       bool
	AutoRefresh     bool
	UnpackOn        bool
	UnpackDelete    bool
	ScanOn          bool
	ScanProgram     string
	ScanArgs        string
	SoundsOn        bool
	SkipSites       []string
	SkipSitesInput  *inputtag.InputTag
	PlanFreeOn      bool
	PlanStart       string
	PlanEnd         string
	PlanMetered     bool
	QuotaLimitMB    string
	MultiNetIdx     int
	KeyBypass       string
	ProfileIdx      int
	ProfileIDs      []string
	ProfileNames    []string
	ProfileIndices  []int
	Queues          []engine.Queue
	NewQueueName    string
}

// PaletteEntry represents one entry shown inside the Command Palette (Ctrl+K).
type PaletteEntry struct {
	Group    string
	Label    string
	Shortcut string
	Icon     gfx.Icon
	Action   func()
}

// PaletteState holds Command Palette state across paints.
type PaletteState struct {
	Open      bool
	Query     string
	lastQuery string
	Selected  int
	Entries   []PaletteEntry
}

// GrabDialogState holds state for the Site Grabber & Browser Page Links modal.
type GrabDialogState struct {
	Open         bool
	FromPage     bool
	ShowAdvanced bool
	Title        string
	URL          string
	Dir          string
	Exts         string
	Search       string
	ScopeIdx     int
	ScopeGroup   *togglegroup.Group
	Depth        float64
	DepthInput   *inputnumber.InputNumber
	MaxPages     float64
	MaxPgInput   *inputnumber.InputNumber
	KeepDirs     bool
	Robots       bool
	Sitemap      bool
	QueueIdx     int
	CatFilter    int
	SessionID    string
	JobID        string
	Job          *engine.GrabJobView
	Selected     map[string]bool
	Error        string
	Alert        *alert.Alert
	Skel1        *skeleton.State
	Skel2        *skeleton.State
	Projects     []*engine.GrabProject
	LastPoll     time.Time
}

// Model owns all Viva UI state, read strictly on the window thread during page paint.
type Model struct {
	Manager *engine.Manager
	Bridge  *bridge.Server

	App             *app.Application
	MainWindow      *app.Window
	TrayItem        *app.StatusItem
	Invalidator     *app.Invalidator
	InspectorWindow *app.Window
	InspInvalidator *app.Invalidator

	// Theme & Page state
	ThemeVal    vivaui.Theme
	SidebarSpt  vivaui.SplitterState
	DetailSpt   vivaui.SplitterState
	List        vivaui.ListState
	Drop        vivaui.FileDropState
	Toaster     vivaui.Toaster
	InspToaster vivaui.Toaster

	// Appearance & Language
	Dark    bool
	ThemeID string
	IconID  string
	FontID  string
	Lang    string
	LangIdx int

	// Navigation, Search & Selection
	Category         NavCategory
	SearchQuery      string
	FocusSearch      bool
	SelectedID       string
	DetailOpen       bool
	AboutOpen        bool
	UpdateModalOpen  bool
	ClearConfirmOpen bool
	ClearWithFiles   bool
	ExtGuideOpen     bool
	ExtGuideTab      int
	DetailTab        int // 0=Segments, 1=Speed Chart, 2=Logs
	InspTab          int

	// Charts & rich torrent detail (owned cleanly by Model across paints)
	ChartView       chart.AreaChartView
	InspChartView   chart.AreaChartView
	ChartSamples    []float32
	ChartVersion    uint32
	ChartLabels     []string
	DetailTorrent   *engine.TorrentView
	DetailDescItems []descriptions.Item

	// Cached snapshot & filtered rows
	Snap          engine.Snapshot
	AllRows       []RowVM
	FilteredRows  []RowVM
	Counts        [6]int
	TotalSpeedStr string
	BridgeStatus  string
	lastQuery     string
	lastTrayTip   string
	SpeedStat     *statistic.Statistic
	MetricsCard   metriccard.Metric
	DeletePop     *popconfirm.Popconfirm

	// Detail inline controls & Torrent editors
	DetailConnsInput *inputnumber.InputNumber
	DetailConnsID    string
	DetailConnsVal   float64
	TorLimitsOpen    bool
	TorLimitsID      string
	TorLimitUpKB     string
	TorLimitRatio    string
	TorLimitMins     string
	TorTrackersOpen  bool
	TorTrackersID    string
	TorTrackersText  string

	// Sleep assertion via app.PreventSleep while active downloads run
	sleepMu      sync.Mutex
	sleepRelease func()

	// Modals & update banner state
	Add             AddDialogState
	Settings        SettingsDialogState
	Pair            PairDialogState
	RefreshLink     RefreshLinkDialogState
	QR              QRDialogState
	Grab            GrabDialogState
	Palette         PaletteState
	ChangelogMD     markdown.State
	ChangelogSkel1  *skeleton.State
	ChangelogSkel2  *skeleton.State
	URLRules        []validate.Rule
	RemoteReleases  []engine.ReleaseNoteEntry
	ReleasesLoading bool
	ReleasesLoaded  bool
	ReleasesErr     string
	announcedUpdVer string
	updateToastID   vivaui.ToastID

	// Thread-safe wakeup & Post queue
	postMu     sync.Mutex
	pending    []func()
	wakeQueued bool
	lastWake   time.Time
	wakeTimer  *time.Timer
}

// NewModel initializes the UI model bound to an engine Manager and optional bridge Server.
func NewModel(m *engine.Manager, br *bridge.Server) *Model {
	engine.SetAppVersion(AppVersion)
	_ = RegisterBundledFonts()
	lang := DetectDefaultLang(app.PreferredLanguages())
	langIdx := LangIndex(lang)
	// Querying Cocoa dark appearance invokes dispatch_sync on the macOS main queue,
	// which deadlocks in `go test` where testing.tRunner owns the main thread.
	dark := false
	if !testing.Testing() && os.Getenv("VIVA_HEADLESS") == "" {
		dark = app.SystemAppearance() == app.AppearanceDark
	}

	themeID := "light"
	if dark {
		themeID = "dark"
	}

	mod := &Model{
		Manager:         m,
		Bridge:          br,
		Invalidator:     &app.Invalidator{},
		InspInvalidator: &app.Invalidator{},
		SidebarSpt:      vivaui.SplitterState{Pos: sidebarDefaultW},
		DetailSpt:       vivaui.SplitterState{Ratio: 0.52},
		Dark:            dark,
		ThemeID:         themeID,
		IconID:          "auto",
		FontID:          "system",
		Lang:            SupportedLanguages[langIdx].Code,
		LangIdx:         langIdx,
		ChartLabels:     []string{"speed"},
		Toaster: vivaui.Toaster{
			Position: vivaui.ToastBottomRight,
			Timeout:  7 * time.Second,
			Limit:    3,
		},
	}
	mod.syncTheme()
	mod.List.Label = mod.rowAccessibleLabel
	mod.List.Name = mod.rowAccessibleName
	mod.List.Key = mod.rowStableKey

	mod.initChart(&mod.ChartView)
	mod.initChart(&mod.InspChartView)
	mod.initExtraControls()
	if br != nil {
		mod.BridgeStatus = br.LinkStatus()
	}

	if m != nil {
		st := m.SettingsSnapshot()
		if norm := NormalizeThemeID(st.Theme); norm != "" {
			mod.ThemeID = norm
			mod.Dark = ThemeIsDark(norm)
		}
		if st.Icon != "" {
			mod.IconID = NormalizeAppIconID(st.Icon)
			mod.Settings.IconIdx = AppIconIndex(mod.IconID)
		}
		if st.Font != "" {
			mod.FontID = NormalizeFontID(st.Font)
			mod.Settings.FontIdx = FontIndex(mod.FontID)
			app.SetInterfaceFontFamily(FontFamilyForID(mod.FontID))
		}
		mod.Settings.Autostart = st.Autostart
		if !testing.Testing() && st.Autostart {
			tray := st.Tray
			go func() {
				_ = syncAutostart(true, tray)
			}()
		}
		mod.syncTheme()
		if st.Lang != "" {
			idx := LangIndex(st.Lang)
			mod.Lang = SupportedLanguages[idx].Code
			mod.LangIdx = idx
		}
		mod.Add.Conns = vivaui.SliderState{Value: float32(max(st.Conns, 1))}
		mod.Add.Dir = st.DownloadDir
		mod.RefreshFromSnapshot(m.Snapshot(map[string]bool{"*": true}))
	} else {
		mod.Add.Conns = vivaui.SliderState{Value: 16}
	}
	return mod
}

func (m *Model) initChart(v *chart.AreaChartView) {
	unit := m.T().UnitMBps
	v.Chart = components.AreaChart{
		Series: []components.ChartSeries{
			{Key: "speed", Label: unit, Color: m.ThemeVal.Chart[0]},
		},
		Fill:   chart.FillGradient,
		Grid:   components.ChartGridHorizontal,
		Legend: chart.LegendTop,
		XAxis:  chart.Axis{},
		YAxis: chart.Axis{
			Format: func(dst []byte, val float32) []byte {
				return strconv.AppendFloat(dst, float64(val), 'f', 1, 32)
			},
		},
		ValueFormat: func(dst []byte, val float32) []byte {
			dst = strconv.AppendFloat(dst, float64(val), 'f', 2, 32)
			dst = append(dst, ' ')
			return append(dst, m.T().UnitMBps...)
		},
	}
}

func (m *Model) syncTheme() {
	if NormalizeThemeID(m.ThemeID) == "" {
		if m.Dark {
			m.ThemeID = "dark"
		} else {
			m.ThemeID = "light"
		}
	}
	m.Dark = ThemeIsDark(m.ThemeID)
	m.ThemeVal = BuildTheme(m.ThemeID)
	if len(m.ChartView.Chart.Series) > 0 {
		m.ChartView.Chart.Series[0].Color = m.ThemeVal.Chart[0]
	}
	if len(m.InspChartView.Chart.Series) > 0 {
		m.InspChartView.Chart.Series[0].Color = m.ThemeVal.Chart[0]
	}
}

// EffectiveAppIconID resolves "auto" into "light" or "dark" matching the current theme.
func (m *Model) EffectiveAppIconID() string {
	id := NormalizeAppIconID(m.IconID)
	if id == "auto" {
		if m.Dark {
			return "dark"
		}
		return "light"
	}
	return id
}

// AppIconBitmap returns the active GPU bitmap for the selected app icon preset.
func (m *Model) AppIconBitmap() gfx.Bitmap {
	return AppIconBitmapForPreset(m.IconID, m.Dark)
}

// AppWindowIcon returns the active OS window/taskbar icon for the selected app icon preset.
func (m *Model) AppWindowIcon() app.WindowIcon {
	return WindowIconForPreset(m.IconID, m.Dark)
}

// ApplyAppIcon activates one of SupportedAppIcons, updates window/tray icons, and persists it.
func (m *Model) ApplyAppIcon(id string) {
	norm := NormalizeAppIconID(id)
	m.IconID = norm
	m.Settings.IconIdx = AppIconIndex(norm)
	m.syncSystemIcons()
	if m.Manager != nil {
		go m.Manager.SetIconPref(norm)
	}
}

// syncSystemIcons updates the native window, inspector window, and tray icons
// to match the active theme and app icon preset.
func (m *Model) syncSystemIcons() {
	winIcon := m.AppWindowIcon()
	if m.MainWindow != nil && !m.MainWindow.Closed() {
		_ = m.MainWindow.SetIcon(winIcon)
	}
	if m.InspectorWindow != nil && !m.InspectorWindow.Closed() {
		_ = m.InspectorWindow.SetIcon(winIcon)
	}
	if m.TrayItem != nil {
		_ = m.TrayItem.SetIcon(makeTrayIconForPreset(m.IconID, m.Dark))
	}
}

// Theme returns the active Viva theme (gfx.DarkThemeBlue or gfx.LightThemeBlue).
func (m *Model) Theme() vivaui.Theme {
	return m.ThemeVal
}

// T returns the active localized string pack for the current UI language.
func (m *Model) T() *Strings {
	return LangPack(m.Lang)
}

// SetLanguage switches the active UI language, refreshes formatted rows, and persists preference.
func (m *Model) SetLanguage(code string) {
	idx := LangIndex(code)
	code = SupportedLanguages[idx].Code
	m.LangIdx = idx
	m.Settings.LangIdx = idx
	if m.Lang == code {
		return
	}
	m.Lang = code
	m.ChartView.Chart.Series[0].Label = m.T().UnitMBps
	m.InspChartView.Chart.Series[0].Label = m.T().UnitMBps
	m.RefreshFromSnapshot(m.Snap)
	m.syncTrayState(true)
	if m.Manager != nil {
		go m.Manager.SetLangPref(code)
	}
}

// trayTooltipText returns a non-empty status tooltip for the system tray icon.
func (m *Model) trayTooltipText() string {
	active := m.Counts[CatActive]
	if active > 0 {
		t := m.T()
		return fmt.Sprintf("VivaZipline — %s: %d • %s", t.CatActive, active, m.TotalSpeedStr)
	}
	return "VivaZipline Download Manager"
}

func (m *Model) syncTrayState(forceMenu bool) {
	if m.TrayItem == nil {
		return
	}
	tip := m.trayTooltipText()
	if tip != m.lastTrayTip {
		m.lastTrayTip = tip
		m.TrayItem.SetTooltip(tip)
	}
	if forceMenu {
		m.TrayItem.RefreshMenu()
	}
}

// ApplyTheme activates one of the named UI themes, updates system/tray icons, and persists it.
func (m *Model) ApplyTheme(id string) {
	norm := NormalizeThemeID(id)
	if norm == "" {
		return
	}
	m.ThemeID = norm
	m.Dark = ThemeIsDark(norm)
	m.Settings.ThemeIdx = ThemeIndex(norm)
	m.syncTheme()
	m.syncSystemIcons()
	if m.Manager != nil {
		go m.Manager.SetThemePref(norm)
	}
}

// ToggleTheme switches between Light and Dark modes, syncs theme tokens and system/tray icons, and saves preference.
func (m *Model) ToggleTheme() {
	if m.Dark {
		m.ApplyTheme("light")
	} else {
		m.ApplyTheme("dark")
	}
}

// ApplyFont switches the proportional UI interface font, triggers re-layout, and persists the preference.
func (m *Model) ApplyFont(id string) {
	_ = RegisterBundledFonts()
	norm := NormalizeFontID(id)
	m.FontID = norm
	m.Settings.FontIdx = FontIndex(norm)
	app.SetInterfaceFontFamily(FontFamilyForID(norm))
	if m.Invalidator != nil {
		m.Invalidator.Invalidate()
	}
	if m.InspInvalidator != nil {
		m.InspInvalidator.Invalidate()
	}
	if m.Manager != nil {
		go m.Manager.SetFontPref(norm)
	}
}

// ToggleSelectedStartPause starts or pauses the currently selected download.
func (m *Model) ToggleSelectedStartPause() {
	if m.Manager == nil || m.SelectedID == "" {
		return
	}
	sel, ok := m.SelectedRow()
	if !ok {
		return
	}
	id := sel.View.ID
	switch sel.View.Status {
	case engine.StDownloading, engine.StConnecting, engine.StQueued:
		go m.Manager.Pause([]string{id})
	case engine.StCompleted:
		// Already finished.
	default:
		go m.Manager.Start([]string{id})
	}
}

// DeleteSelected removes the currently selected download from the list.
func (m *Model) DeleteSelected() {
	if m.SelectedID == "" {
		return
	}
	id := m.SelectedID
	m.SelectedID = ""
	m.DetailOpen = false
	m.List.Select(-1)
	if m.Manager != nil {
		go m.Manager.Remove([]string{id}, false)
	}
}

func (m *Model) rowStableKey(i int) int {
	if i < 0 || i >= len(m.FilteredRows) {
		return 0
	}
	var h uint32 = 2166136261
	for _, b := range []byte(m.FilteredRows[i].View.ID) {
		h ^= uint32(b)
		h *= 16777619
	}
	return int(h & 0x7fffffff)
}

func (m *Model) rowAccessibleLabel(i int) string {
	if i < 0 || i >= len(m.FilteredRows) {
		return ""
	}
	r := &m.FilteredRows[i]
	if r.View.Name != "" {
		return r.View.Name
	}
	return r.View.URL
}

func (m *Model) rowAccessibleName(i int) string {
	if i < 0 || i >= len(m.FilteredRows) {
		return ""
	}
	r := &m.FilteredRows[i]
	name := r.View.Name
	if name == "" {
		name = r.View.URL
	}
	return fmt.Sprintf("%s, %s, %s", name, r.StatusText, r.SizeText)
}

// Post schedules fn to run on the main window's UI thread before the next paint.
func (m *Model) Post(fn func()) {
	if m == nil || fn == nil {
		return
	}
	m.postMu.Lock()
	if len(m.pending) < postLimit {
		m.pending = append(m.pending, fn)
	}
	m.postMu.Unlock()
	if m.Invalidator != nil {
		m.Invalidator.Invalidate()
	}
}

// NotifyEngineChange throttles engine wakeups (~140ms) so UI updates smoothly without flooding.
func (m *Model) NotifyEngineChange() {
	if m == nil || m.Invalidator == nil {
		return
	}
	m.postMu.Lock()
	now := time.Now()
	if now.Sub(m.lastWake) >= 140*time.Millisecond {
		m.lastWake = now
		m.wakeQueued = false
		m.postMu.Unlock()
		m.Invalidator.Invalidate()
		if m.InspInvalidator != nil && m.InspectorWindow != nil && !m.InspectorWindow.Closed() {
			m.InspInvalidator.Invalidate()
		}
		return
	}
	if !m.wakeQueued {
		m.wakeQueued = true
		wait := 140*time.Millisecond - now.Sub(m.lastWake)
		m.wakeTimer = time.AfterFunc(wait, func() {
			m.postMu.Lock()
			m.lastWake = time.Now()
			m.wakeQueued = false
			m.postMu.Unlock()
			m.Invalidator.Invalidate()
			if m.InspInvalidator != nil && m.InspectorWindow != nil && !m.InspectorWindow.Closed() {
				m.InspInvalidator.Invalidate()
			}
		})
	}
	m.postMu.Unlock()
}

// OnWake runs on the window thread before Paint: drains Post queue and pulls fresh engine Snapshot.
func (m *Model) OnWake() {
	m.postMu.Lock()
	fns := m.pending
	m.pending = nil
	m.postMu.Unlock()
	for _, fn := range fns {
		fn()
	}
	if m.Manager != nil {
		segs := map[string]bool{}
		if m.SelectedID != "" && (m.DetailOpen || (m.InspectorWindow != nil && !m.InspectorWindow.Closed())) {
			segs[m.SelectedID] = true
		}
		m.RefreshFromSnapshot(m.Manager.Snapshot(segs))
		if prompts := m.Manager.TakePrompts(); len(prompts) > 0 {
			showWin := false
			for _, p := range prompts {
				switch {
				case p.Kind == "pair":
					showWin = true
					m.OpenPairModal(p.JobID, p.Title, p.Name, p.URL)
				case p.Kind == "ui:add" || (p.URL != "" && p.Kind == ""):
					showWin = true
					m.OpenAddModal(p.URL, p.Name, p.Dir)
				case p.Kind == "ui:browser":
					showWin = true
					m.OpenSettingsModal(2)
				case p.Kind == "links":
					showWin = true
					m.OpenGrabFromJob(p.JobID, p.URL, p.Title, true)
				case p.Kind == "scan":
					showWin = true
					m.OpenGrabFromSession(p.URL, p.Title, p.JobID)
				}
			}
			if showWin && m.MainWindow != nil && !m.MainWindow.Closed() && m.MainWindow.Hidden() {
				m.MainWindow.Show()
			}
		}
	}
	if m.Bridge != nil {
		m.BridgeStatus = m.Bridge.LinkStatus()
	}
	if m.InspInvalidator != nil && m.InspectorWindow != nil && !m.InspectorWindow.Closed() {
		m.InspInvalidator.Invalidate()
	}
}

// syncSleepGuard acquires or releases app.PreventSleep when KeepAwake is enabled and downloads are active.
func (m *Model) syncSleepGuard(activeCount int) {
	want := false
	if activeCount > 0 && m.Manager != nil && m.Manager.SettingsSnapshot().KeepAwake {
		want = true
	}
	m.sleepMu.Lock()
	defer m.sleepMu.Unlock()
	if want && m.sleepRelease == nil {
		if rel, err := app.PreventSleep("VivaZipline is downloading"); err == nil {
			m.sleepRelease = rel
		}
	} else if !want && m.sleepRelease != nil {
		rel := m.sleepRelease
		m.sleepRelease = nil
		rel()
	}
}

// releaseSleepGuard frees any held PreventSleep assertion cleanly on shutdown.
func (m *Model) releaseSleepGuard() {
	m.sleepMu.Lock()
	rel := m.sleepRelease
	m.sleepRelease = nil
	m.sleepMu.Unlock()
	if rel != nil {
		rel()
	}
}

// RefreshFromSnapshot rebuilds cached RowVMs, category counts, chart data, and power guard.
func (m *Model) RefreshFromSnapshot(snap engine.Snapshot) {
	t := m.T()
	m.Snap = snap
	m.TotalSpeedStr = formatSpeed(snap.TotalSpeed, t)
	m.AllRows = make([]RowVM, len(snap.Downloads))
	m.Counts = [6]int{}
	m.Counts[CatAll] = len(snap.Downloads)

	selectedExists := false
	for i := range snap.Downloads {
		dl := snap.Downloads[i]
		if m.SelectedID != "" && dl.ID == m.SelectedID {
			selectedExists = true
		}
		vm := buildRowVM(dl, m.Lang, t)
		m.AllRows[i] = vm
		if dl.Status == engine.StDownloading || dl.Status == engine.StConnecting {
			m.Counts[CatActive]++
		}
		if dl.Status == engine.StCompleted {
			m.Counts[CatCompleted]++
		}
		if dl.InQueue || dl.Queue != "" {
			m.Counts[CatQueues]++
		}
		if dl.Kind == "torrent" || dl.Torrent != nil {
			m.Counts[CatTorrents]++
		}
		if dl.Kind == "hls" || dl.Category == "Video" {
			m.Counts[CatVideo]++
		}
	}
	if m.SelectedID != "" && !selectedExists {
		m.SelectedID = ""
		m.DetailOpen = false
		m.DetailTorrent = nil
		if m.InspectorWindow != nil && !m.InspectorWindow.Closed() {
			m.InspectorWindow.Close()
		}
	}
	m.ApplyFilter()
	m.syncSleepGuard(m.Counts[CatActive])
	m.syncTrayState(false)

	if snap.Update != nil && snap.Update.Version != "" && m.announcedUpdVer != snap.Update.Version {
		m.announcedUpdVer = snap.Update.Version
		title := fmt.Sprintf(t.UpdateAvailableFmt, snap.Update.Version)
		m.updateToastID = m.Toaster.ShowAction(title, "", vivaui.ToastInfo, t.UpdateNow)
		if !testing.Testing() {
			sendUpdateNotification(m.App, m, title, snap.Update.Asset)
		}
	}

	// Refresh chart data and live torrent details for selected download.
	samples := engine.SpeedHistory(m.SelectedID)
	m.ChartSamples = make([]float32, max(len(samples), 2))
	for i, s := range samples {
		m.ChartSamples[i] = s / (1024 * 1024) // MB/s
	}
	m.ChartVersion++
	m.refreshDetailTorrent()
}

func (m *Model) refreshDetailTorrent() {
	if m.Manager == nil || m.SelectedID == "" || (!m.DetailOpen && (m.InspectorWindow == nil || m.InspectorWindow.Closed())) {
		if m.SelectedID == "" {
			m.DetailTorrent = nil
		}
		return
	}
	if tv, err := m.Manager.TorrentDetail(m.SelectedID); err == nil {
		m.DetailTorrent = tv
	} else {
		m.DetailTorrent = nil
	}
}

// ApplyFilter updates FilteredRows from Category and SearchQuery and preserves row selection.
func (m *Model) ApplyFilter() {
	q := strings.ToLower(strings.TrimSpace(m.SearchQuery))
	m.lastQuery = m.SearchQuery
	m.FilteredRows = m.FilteredRows[:0]
	selectedRowIdx := -1
	for i := range m.AllRows {
		r := &m.AllRows[i]
		if !matchesCategory(r.View, m.Category) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(r.View.Name), q) && !strings.Contains(strings.ToLower(r.View.URL), q) {
			continue
		}
		if m.SelectedID != "" && r.View.ID == m.SelectedID {
			selectedRowIdx = len(m.FilteredRows)
		}
		m.FilteredRows = append(m.FilteredRows, *r)
	}
	if selectedRowIdx >= 0 {
		m.List.Select(selectedRowIdx)
	} else if len(m.FilteredRows) == 0 || m.SelectedID == "" {
		m.List.Select(-1)
	}
}

func matchesCategory(dl engine.DLView, cat NavCategory) bool {
	switch cat {
	case CatActive:
		return dl.Status == engine.StDownloading || dl.Status == engine.StConnecting
	case CatCompleted:
		return dl.Status == engine.StCompleted
	case CatQueues:
		return dl.InQueue || dl.Queue != ""
	case CatTorrents:
		return dl.Kind == "torrent" || dl.Torrent != nil
	case CatVideo:
		return dl.Kind == "hls" || dl.Category == "Video"
	default:
		return true
	}
}

func formatPeersCount(n int, lang string, t *Strings) string {
	if lang == "ru" {
		mod10, mod100 := n%10, n%100
		word := "пиров"
		switch {
		case mod10 == 1 && mod100 != 11:
			word = "пир"
		case mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20):
			word = "пира"
		}
		return fmt.Sprintf("%d %s", n, word)
	}
	return fmt.Sprintf(t.PeersFmt, n)
}

func buildRowVM(dl engine.DLView, lang string, t *Strings) RowVM {
	var frac float32
	var indet bool
	switch {
	case dl.Torrent != nil && dl.Torrent.Checking:
		frac = float32(min(max(dl.Torrent.CheckPct, 0), 100)) / 100
	case dl.Status == engine.StCompleted:
		frac = 1
	case dl.Kind == "hls" && dl.Prog > 0:
		frac = float32(min(max(dl.Prog, 0), 1))
	case dl.Size > 0:
		frac = float32(min(max(float64(dl.Done)/float64(dl.Size), 0), 1))
	case dl.Status == engine.StDownloading || dl.Status == engine.StConnecting:
		indet = true
	}

	pctText := fmt.Sprintf("%.0f%%", frac*100)
	if indet {
		pctText = "..."
	}

	sizeStr := formatBytes(dl.Done, t)
	if dl.Size > 0 {
		sizeStr = formatBytes(dl.Done, t) + " / " + formatBytes(dl.Size, t)
	} else if dl.Est > 0 {
		sizeStr = formatBytes(dl.Done, t) + " / ~" + formatBytes(dl.Est, t)
	}

	spdStr := "—"
	if dl.Speed > 0 {
		spdStr = formatSpeed(dl.Speed, t)
	}

	etaStr := "—"
	if dl.Status == engine.StDownloading && dl.Speed > 64 && dl.Size > dl.Done {
		secs := float64(dl.Size-dl.Done) / dl.Speed
		etaStr = formatETA(secs)
	} else if dl.Status == engine.StCompleted {
		etaStr = t.ETADone
	}

	threads := int(dl.Workers)
	if threads == 0 && (dl.Status == engine.StDownloading || dl.Status == engine.StConnecting) {
		threads = dl.Conns
	}
	threadStr := fmt.Sprintf("%d %s", dl.Conns, t.ThreadsWord)
	if dl.Torrent != nil {
		threadStr = formatPeersCount(dl.Torrent.Peers, lang, t)
	} else if dl.Status == engine.StDownloading || dl.Status == engine.StConnecting {
		threadStr = fmt.Sprintf(t.ThreadsShortFmt, threads, max(dl.Conns, 1))
	}

	statusTxt := statusLabel(dl.Status, t)
	if dl.Torrent != nil {
		switch {
		case dl.Torrent.Checking:
			statusTxt = fmt.Sprintf(t.TorCheckingFmt, dl.Torrent.CheckPct)
		case dl.Torrent.NeedMeta && (dl.Status == engine.StDownloading || dl.Status == engine.StConnecting):
			statusTxt = fmt.Sprintf(t.TorFetchingMetaFmt, dl.Torrent.MetaPct)
		case dl.Torrent.Seeding && dl.Status == engine.StCompleted:
			statusTxt = t.TorSeeding
		}
	}

	return RowVM{
		View:       dl,
		IconTag:    iconTagFor(dl),
		Progress:   frac,
		Indet:      indet,
		PctText:    pctText,
		SizeText:   sizeStr,
		SpeedText:  spdStr,
		ETAText:    etaStr,
		ThreadText: threadStr,
		StatusText: statusTxt,
	}
}

func iconTagFor(dl engine.DLView) string {
	if dl.Kind == "torrent" || dl.Torrent != nil {
		return "TOR"
	}
	if dl.Kind == "hls" || dl.Category == "Video" {
		return "VID"
	}
	ext := strings.ToLower(filepath.Ext(dl.Name))
	switch ext {
	case ".zip", ".rar", ".7z", ".tar", ".gz", ".xz", ".zst":
		return "ARC"
	case ".mp3", ".flac", ".wav", ".aac", ".ogg", ".m4a", ".opus":
		return "AUD"
	case ".pdf", ".doc", ".docx", ".txt", ".md", ".epub", ".csv":
		return "DOC"
	case ".exe", ".msi", ".dmg", ".pkg", ".deb", ".rpm", ".iso", ".apk":
		return "APP"
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".svg":
		return "IMG"
	default:
		switch dl.Category {
		case "Compressed":
			return "ARC"
		case "Music":
			return "AUD"
		case "Documents":
			return "DOC"
		case "Programs":
			return "APP"
		case "Images":
			return "IMG"
		}
		return "FILE"
	}
}

func statusLabel(st string, t *Strings) string {
	switch st {
	case engine.StQueued:
		return t.StatusQueued
	case engine.StConnecting:
		return t.StatusConnecting
	case engine.StDownloading:
		return t.StatusDownloading
	case engine.StPaused:
		return t.StatusPaused
	case engine.StCompleted:
		return t.StatusCompleted
	case engine.StError:
		return t.StatusError
	default:
		return st
	}
}

func formatBytes(b int64, t *Strings) string {
	if b < 0 {
		return "—"
	}
	uB, uKB, uMB, uGB := "B", "KB", "MB", "GB"
	if t != nil {
		if t.UnitB != "" {
			uB = t.UnitB
		}
		if t.UnitKB != "" {
			uKB = t.UnitKB
		}
		if t.UnitMB != "" {
			uMB = t.UnitMB
		}
		if t.UnitGB != "" {
			uGB = t.UnitGB
		}
	}
	const unit = 1024.0
	f := float64(b)
	switch {
	case f < unit:
		return fmt.Sprintf("%d %s", b, uB)
	case f < unit*unit:
		return fmt.Sprintf("%.1f %s", f/unit, uKB)
	case f < unit*unit*unit:
		return fmt.Sprintf("%.1f %s", f/(unit*unit), uMB)
	default:
		return fmt.Sprintf("%.2f %s", f/(unit*unit*unit), uGB)
	}
}

func formatSpeed(bps float64, t *Strings) string {
	mbUnit := "MB/s"
	kbUnit := "KB/s"
	if t != nil {
		if t.UnitMBps != "" {
			mbUnit = t.UnitMBps
		}
		if t.UnitKBps != "" {
			kbUnit = t.UnitKBps
		}
	}
	if bps <= 0 {
		return "0 " + mbUnit
	}
	mb := bps / (1024 * 1024)
	if mb >= 0.1 {
		return fmt.Sprintf("%.2f %s", mb, mbUnit)
	}
	return fmt.Sprintf("%.0f %s", bps/1024, kbUnit)
}

func (m *Model) localizedQueueName(id, rawName string) string {
	if id == "main" && (rawName == "" || strings.EqualFold(strings.TrimSpace(rawName), "Main queue")) {
		return m.T().MainQueue
	}
	return rawName
}

const (
	bridgeStateDisconnected uint8 = 0
	bridgeStateWarning      uint8 = 1
	bridgeStateConnected    uint8 = 2
)

func (m *Model) bridgeIndicatorState() (string, uint8) {
	t := m.T()
	switch m.BridgeStatus {
	case "Connected (native host)":
		return t.ExtStatusNative, bridgeStateConnected
	case "Connected (HTTP paired)":
		return t.ExtStatusHTTP, bridgeStateConnected
	case "Outdated extension":
		return t.ExtStatusOutdated, bridgeStateWarning
	case "Not paired":
		return t.ExtStatusNotPaired, bridgeStateWarning
	case "", "Not connected":
		return t.ExtStatusDisconnected, bridgeStateDisconnected
	default:
		return m.BridgeStatus, bridgeStateDisconnected
	}
}

func formatETA(secs float64) string {
	if secs < 0 || secs > 86400*30 {
		return "—"
	}
	s := int(secs)
	h := s / 3600
	m := (s % 3600) / 60
	sec := s % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, sec)
	}
	return fmt.Sprintf("%02d:%02d", m, sec)
}

// SelectedRow returns the currently selected RowVM, if present.
func (m *Model) SelectedRow() (RowVM, bool) {
	if m.SelectedID == "" {
		return RowVM{}, false
	}
	for i := range m.AllRows {
		if m.AllRows[i].View.ID == m.SelectedID {
			return m.AllRows[i], true
		}
	}
	return RowVM{}, false
}

// ShowToast shows a short animated toast notification via vivaui.Toaster.
func (m *Model) ShowToast(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	m.Toaster.Show(msg, "", vivaui.ToastInfo)
}

// ShowSuccessToast shows a success toast notification.
func (m *Model) ShowSuccessToast(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	m.Toaster.Show(msg, "", vivaui.ToastSuccess)
}

// ShowErrorToast shows an error toast notification.
func (m *Model) ShowErrorToast(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	m.Toaster.Show(msg, "", vivaui.ToastError)
}

// TriggerUpdateCheck starts a background check for newer VivaZipline releases.
func (m *Model) TriggerUpdateCheck() {
	if m.Manager == nil {
		return
	}
	m.Manager.CheckUpdateAsync()
	m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
}

// BeginUpdateInModal opens the dedicated update progress modal and starts downloading/installing
// immediately when an installable update is ready.
func (m *Model) BeginUpdateInModal() {
	m.AboutOpen = false
	m.UpdateModalOpen = true
	if m.Manager == nil {
		return
	}
	upd := m.Manager.UpdateStateSnapshot()
	if upd == nil {
		upd = m.Snap.Update
	}
	if upd == nil {
		m.TriggerUpdateCheck()
		return
	}
	if upd.State == "downloading" || upd.State == "verifying" || upd.State == "installing" {
		return
	}
	if upd.Install {
		m.TriggerUpdateInstall()
		return
	}
	if upd.URL != "" {
		m.TriggerUpdateDownload()
	}
}

// TriggerUpdateInstall downloads, verifies SHA-256, installs, and restarts VivaZipline.
func (m *Model) TriggerUpdateInstall() {
	if m.Manager == nil {
		return
	}
	m.UpdateModalOpen = true
	if err := m.Manager.InstallUpdate(); err != nil {
		m.ShowErrorToast(err.Error())
		return
	}
	m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
}

// TriggerUpdateDownload adds the release package URL to the download manager list.
func (m *Model) TriggerUpdateDownload() {
	if m.Manager == nil {
		return
	}
	if err := m.Manager.DownloadUpdateAsset(); err != nil {
		m.ShowErrorToast(err.Error())
		return
	}
	m.ShowSuccessToast(m.T().DownloadNow)
	m.AboutOpen = false
}

// openExternalURL opens a verified http/https URL safely off the paint frame.
func (m *Model) openExternalURL(rawURL string) {
	if rawURL == "" {
		return
	}
	if testing.Testing() {
		if err := openURLSafe(rawURL); err != nil {
			m.ShowErrorToast(err.Error())
		}
		return
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				m.Post(func() {
					m.ShowErrorToast(fmt.Sprintf("%v", r))
				})
			}
		}()
		if err := openURLSafe(rawURL); err != nil {
			m.Post(func() {
				m.ShowErrorToast(err.Error())
			})
		}
	}()
}

// OpenUpdateReleasePage opens the GitHub release page in the default browser.
func (m *Model) OpenUpdateReleasePage() {
	if m.Snap.Update == nil || m.Snap.Update.Page == "" {
		return
	}
	m.openExternalURL(m.Snap.Update.Page)
}
