package uiapp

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
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/chart"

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
	Conns        ui.SliderState
	URL          string
	Dir          string
	Name         string
}

// SettingsDialogState holds state for the Settings modal.
type SettingsDialogState struct {
	Open        bool
	Tab         int
	Error       string
	Dir         string
	MaxActive   string
	SpeedKB     string
	ProxyURL    string
	ProxyUser   string
	ProxyPass   string
	ExtMinKB    string
	Conns       ui.SliderState
	KeepAwake   bool
	ClipMonitor bool
	Tray        bool
	SpeedOn     bool
	ProxyMode   int // 0=system, 1=direct, 2=manual
	ExtTakeover bool
	AutoUpdate  bool
	LangIdx     int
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
	ThemeVal   ui.Theme
	SidebarSpt ui.SplitterState
	DetailSpt  ui.SplitterState
	List       ui.ListState
	Drop       ui.FileDropState
	Toaster    ui.Toaster

	// Appearance & Language
	Dark    bool
	Lang    string
	LangIdx int

	// Navigation, Search & Selection
	Category    NavCategory
	SearchQuery string
	FocusSearch bool
	SelectedID  string
	DetailOpen  bool
	AboutOpen   bool
	DetailTab   int // 0=Segments, 1=Speed Chart, 2=Logs
	InspTab     int

	// Charts (owned cleanly by Model across paints)
	ChartView     chart.AreaChartView
	InspChartView chart.AreaChartView
	ChartSamples  []float32
	ChartVersion  uint32
	ChartLabels   []string

	// Cached snapshot & filtered rows
	Snap          engine.Snapshot
	AllRows       []RowVM
	FilteredRows  []RowVM
	Counts        [6]int
	TotalSpeedStr string
	BridgeStatus  string
	lastQuery     string
	lastTrayTip   string

	// Sleep assertion via app.PreventSleep while active downloads run
	sleepMu      sync.Mutex
	sleepRelease func()

	// Modals & update banner state
	Add             AddDialogState
	Settings        SettingsDialogState
	announcedUpdVer string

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
	lang := DetectDefaultLang(app.PreferredLanguages())
	langIdx := LangIndex(lang)
	// Querying Cocoa dark appearance invokes dispatch_sync on the macOS main queue,
	// which deadlocks in `go test` where testing.tRunner owns the main thread.
	dark := false
	if !testing.Testing() && os.Getenv("VIVA_HEADLESS") == "" {
		dark = app.SystemAppearance() == app.AppearanceDark
	}

	mod := &Model{
		Manager:         m,
		Bridge:          br,
		Invalidator:     &app.Invalidator{},
		InspInvalidator: &app.Invalidator{},
		SidebarSpt:      ui.SplitterState{Pos: sidebarDefaultW},
		DetailSpt:       ui.SplitterState{Ratio: 0.52},
		Dark:            dark,
		Lang:            SupportedLanguages[langIdx].Code,
		LangIdx:         langIdx,
		ChartLabels:     []string{"speed"},
		Toaster: ui.Toaster{
			Position: ui.ToastBottomRight,
			Timeout:  4 * time.Second,
			Limit:    3,
		},
	}
	mod.syncTheme()
	mod.List.Label = mod.rowAccessibleLabel
	mod.List.Name = mod.rowAccessibleName

	mod.initChart(&mod.ChartView)
	mod.initChart(&mod.InspChartView)
	if br != nil {
		mod.BridgeStatus = br.LinkStatus()
	}

	if m != nil {
		st := m.SettingsSnapshot()
		if st.Theme == "dark" {
			mod.Dark = true
		} else if st.Theme == "light" {
			mod.Dark = false
		}
		mod.syncTheme()
		if st.Lang != "" {
			idx := LangIndex(st.Lang)
			mod.Lang = SupportedLanguages[idx].Code
			mod.LangIdx = idx
		}
		mod.Add.Conns = ui.SliderState{Value: float32(max(st.Conns, 1))}
		mod.Add.Dir = st.DownloadDir
		mod.RefreshFromSnapshot(m.Snapshot(map[string]bool{"*": true}))
	} else {
		mod.Add.Conns = ui.SliderState{Value: 16}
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
	if m.Dark {
		m.ThemeVal = ui.DarkTheme()
	} else {
		m.ThemeVal = ui.LightTheme()
	}
}

// syncSystemIcons updates the native window, inspector window, and tray icons
// to match the active Light/Dark theme.
func (m *Model) syncSystemIcons() {
	winIcon := MainWindowIconForTheme(m.Dark)
	if m.MainWindow != nil && !m.MainWindow.Closed() {
		_ = m.MainWindow.SetIcon(winIcon)
	}
	if m.InspectorWindow != nil && !m.InspectorWindow.Closed() {
		_ = m.InspectorWindow.SetIcon(winIcon)
	}
	if m.TrayItem != nil {
		_ = m.TrayItem.SetIcon(makeTrayIcon(m.Dark))
	}
}

// Theme returns the active Viva theme (ui.DarkTheme or ui.LightTheme).
func (m *Model) Theme() ui.Theme {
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

// ToggleTheme switches Light/Dark mode, syncs theme tokens and system/tray icons, and saves preference.
func (m *Model) ToggleTheme() {
	m.Dark = !m.Dark
	m.syncTheme()
	m.syncSystemIcons()
	if m.Manager != nil {
		pref := "light"
		if m.Dark {
			pref = "dark"
		}
		go m.Manager.SetThemePref(pref)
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
			for _, p := range prompts {
				if p.Kind == "ui:add" || (p.URL != "" && p.Kind == "") {
					m.OpenAddModal(p.URL, p.Name, p.Dir)
				} else if p.Kind == "ui:browser" {
					m.OpenSettingsModal(2)
				}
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

	for i := range snap.Downloads {
		dl := snap.Downloads[i]
		vm := buildRowVM(dl, t)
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
	m.ApplyFilter()
	m.syncSleepGuard(m.Counts[CatActive])
	m.syncTrayState(false)

	if snap.Update != nil && snap.Update.Version != "" && m.announcedUpdVer != snap.Update.Version {
		m.announcedUpdVer = snap.Update.Version
		m.ShowToast(fmt.Sprintf(t.UpdateAvailableFmt, snap.Update.Version))
	}

	// Refresh chart data for selected download (or global speed if none).
	samples := engine.SpeedHistory(m.SelectedID)
	m.ChartSamples = make([]float32, max(len(samples), 2))
	for i, s := range samples {
		m.ChartSamples[i] = s / (1024 * 1024) // MB/s
	}
	m.ChartVersion++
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

func buildRowVM(dl engine.DLView, t *Strings) RowVM {
	var frac float32
	var indet bool
	switch {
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

	sizeStr := formatBytes(dl.Done)
	if dl.Size > 0 {
		sizeStr = formatBytes(dl.Done) + " / " + formatBytes(dl.Size)
	} else if dl.Est > 0 {
		sizeStr = formatBytes(dl.Done) + " / ~" + formatBytes(dl.Est)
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
		threadStr = fmt.Sprintf(t.PeersFmt, dl.Torrent.Peers)
	} else if dl.Status == engine.StDownloading || dl.Status == engine.StConnecting {
		threadStr = fmt.Sprintf(t.ThreadsShortFmt, threads, max(dl.Conns, 1))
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
		StatusText: statusLabel(dl.Status, t),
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

func formatBytes(b int64) string {
	if b < 0 {
		return "—"
	}
	const unit = 1024.0
	f := float64(b)
	switch {
	case f < unit:
		return fmt.Sprintf("%d B", b)
	case f < unit*unit:
		return fmt.Sprintf("%.1f KB", f/unit)
	case f < unit*unit*unit:
		return fmt.Sprintf("%.1f MB", f/(unit*unit))
	default:
		return fmt.Sprintf("%.2f GB", f/(unit*unit*unit))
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

// ShowToast shows a short animated toast notification via ui.Toaster.
func (m *Model) ShowToast(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	m.Toaster.Show(msg, "", ui.ToastInfo)
}

// ShowSuccessToast shows a success toast notification.
func (m *Model) ShowSuccessToast(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	m.Toaster.Show(msg, "", ui.ToastSuccess)
}

// ShowErrorToast shows an error toast notification.
func (m *Model) ShowErrorToast(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	m.Toaster.Show(msg, "", ui.ToastError)
}

// TriggerUpdateCheck starts a background check for newer VivaZipline releases.
func (m *Model) TriggerUpdateCheck() {
	if m.Manager == nil {
		return
	}
	m.Manager.CheckUpdateAsync()
	m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
}

// TriggerUpdateInstall downloads, verifies SHA-256, installs, and restarts VivaZipline.
func (m *Model) TriggerUpdateInstall() {
	if m.Manager == nil {
		return
	}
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

// OpenUpdateReleasePage opens the GitHub release page in the default browser.
func (m *Model) OpenUpdateReleasePage() {
	if m.Snap.Update == nil || m.Snap.Update.Page == "" {
		return
	}
	if err := app.OpenURL(m.Snap.Update.Page); err != nil {
		m.ShowErrorToast(err.Error())
	}
}
