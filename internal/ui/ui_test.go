package ui

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"

	"vivazipline/internal/engine"
)

func TestMain(m *testing.M) {
	var cacheDir string
	if d, err := os.MkdirTemp("", "vivazipline-uiapp-cache-"); err == nil {
		cacheDir = d
		_ = os.Setenv("LOCALAPPDATA", cacheDir)
		_ = os.Setenv("XDG_CACHE_HOME", cacheDir)
	}
	code := m.Run()
	if cacheDir != "" {
		_ = os.RemoveAll(cacheDir)
	}
	os.Exit(code)
}

func clickLabel(t *testing.T, driver *app.Driver, name string) {
	t.Helper()
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == name && !hit.IsLabel {
			b := hit.Bounds
			if err := driver.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("control %q not found on screen", name)
}

func clickID(t *testing.T, driver *app.Driver, id vivaui.Identity) {
	t.Helper()
	for _, hit := range driver.Snapshot().Hits {
		if hit.ID == id {
			b := hit.Bounds
			if err := driver.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("control %v not found on screen", id)
}

func hasLabel(driver *app.Driver, substr string) bool {
	for _, l := range driver.Snapshot().Labels {
		if strings.Contains(l.Value, substr) {
			return true
		}
	}
	return false
}

func TestMainWindowIconDescriptor(t *testing.T) {
	m := NewModel(nil, nil)
	cfg := NewMainConfig(m)
	if cfg.Icon.Size < 128 || len(cfg.Icon.RGBA) != cfg.Icon.Size*cfg.Icon.Size*4 {
		t.Fatalf("expected valid MainWindowIcon in app.Config.Icon; got size=%d rgba=%d", cfg.Icon.Size, len(cfg.Icon.RGBA))
	}
	for _, dark := range []bool{false, true} {
		wi := MainWindowIconForTheme(dark)
		if wi.Size != 256 || len(wi.RGBA) != 256*256*4 {
			t.Fatalf("dark=%v MainWindowIconForTheme invalid: size=%d rgba=%d", dark, wi.Size, len(wi.RGBA))
		}
		tray := makeTrayIcon(dark)
		if tray.Size != 32 || len(tray.RGBA) != 32*32*4 {
			t.Fatalf("dark=%v tray icon invalid: size=%d rgba=%d", dark, tray.Size, len(tray.RGBA))
		}
		// Verify transparent corners (no solid white square background).
		for _, pt := range [][2]int{{0, 0}, {31, 0}, {0, 31}, {31, 31}} {
			off := (pt[1]*32 + pt[0]) * 4
			if tray.RGBA[off+3] != 0 {
				t.Fatalf("dark=%v tray corner (%d,%d) not transparent: rgba=%v", dark, pt[0], pt[1], tray.RGBA[off:off+4])
			}
		}
		// Verify scaled emblem spans most of the 32x32 useful area.
		minX, maxX, minY, maxY := 32, -1, 32, -1
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				if tray.RGBA[(y*32+x)*4+3] > 20 {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
					if y < minY {
						minY = y
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}
		if maxX-minX+1 < 24 || maxY-minY+1 < 24 {
			t.Fatalf("dark=%v tray emblem too small: bbox=(%d,%d)-(%d,%d)", dark, minX, minY, maxX, maxY)
		}
	}
	if tip := m.trayTooltipText(); tip == "" {
		t.Fatal("expected non-empty idle tray tooltip")
	}
	m.Counts[CatActive] = 2
	m.TotalSpeedStr = "8.50 MB/s"
	if tip := m.trayTooltipText(); !strings.Contains(tip, "VivaZipline") || !strings.Contains(tip, "8.50 MB/s") {
		t.Fatalf("unexpected active tray tooltip: %q", tip)
	}
	logo := UILogoBitmap()
	if logo.Width != 420 || logo.Height != 420 || len(logo.Pix) != 420*420*4 {
		t.Fatalf("expected 420x420 UILogoBitmap, got %dx%d (%d bytes)", logo.Width, logo.Height, len(logo.Pix))
	}
}

func TestHeadlessThemeCategoryDetailAndModals(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	d1 := mgr.AddWithConns(engine.AddReq{
		URL:  "https://example.com/archive.zip",
		Name: "archive.zip",
		Dir:  dir,
	}, 16)
	d2 := mgr.AddWithConns(engine.AddReq{
		URL:  "https://example.com/movie.mp4",
		Name: "movie.mp4",
		Dir:  dir,
	}, 8)
	engine.AppendConnLog(d1.ID, "info", "Connected 16 workers")

	m := NewModel(mgr, nil)
	m.SetLanguage("ru")
	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// 1. Toggle theme Light <-> Dark
	initialDark := m.Dark
	wantThemeBtn := m.T().ThemeDark
	if initialDark {
		wantThemeBtn = m.T().ThemeLight
	}
	clickLabel(t, driver, wantThemeBtn)
	if m.Dark == initialDark {
		t.Fatal("theme toggle did not switch Light/Dark")
	}

	// 2. Category filtering (Видео)
	clickLabel(t, driver, m.T().CatVideo)
	if m.Category != CatVideo {
		t.Fatalf("category = %v, want CatVideo", m.Category)
	}
	if !hasLabel(driver, "movie.mp4") || hasLabel(driver, "archive.zip") {
		t.Fatal("video category filter did not isolate movie.mp4")
	}

	// Back to All
	clickLabel(t, driver, m.T().CatAll)
	if !hasLabel(driver, "archive.zip") {
		t.Fatal("All category did not show archive.zip")
	}

	// 3. Select first row and verify Detail Panel + Tabs (Segments -> Speed Chart -> Logs)
	clickID(t, driver, m.List.RowID(0))
	if !m.DetailOpen || m.SelectedID == "" {
		t.Fatal("clicking download row did not open detail panel")
	}
	if !hasLabel(driver, "Сегментов:") {
		t.Fatal("detail panel segments view not shown")
	}

	clickLabel(t, driver, m.T().TabSpeedChart)
	if m.DetailTab != 1 || !hasLabel(driver, "Скорость загрузки") {
		t.Fatal("detail speed chart tab did not activate")
	}

	clickLabel(t, driver, m.T().TabConnLogs)
	if m.DetailTab != 2 {
		t.Fatal("detail log tab did not activate")
	}
	if m.SelectedID == d1.ID && !hasLabel(driver, "Connected 16 workers") {
		t.Fatal("connection log entry not visible in log tab")
	}

	// 4. Open Add modal, type URL, and add a new download
	clickLabel(t, driver, m.T().AddLink)
	if !m.Add.Open {
		t.Fatal("Add modal did not open")
	}
	m.Add.URL = "https://example.com/ubuntu.iso"
	m.Add.Name = "ubuntu.iso"
	clickLabel(t, driver, m.T().AddToQueue)
	if m.Add.Open {
		t.Fatal("Add modal did not close after submit")
	}
	m.RefreshFromSnapshot(mgr.Snapshot(nil))
	if len(m.AllRows) != 3 {
		t.Fatalf("expected 3 downloads after add, got %d", len(m.AllRows))
	}

	// 5. Open Settings modal, switch tabs, and close
	clickLabel(t, driver, m.T().Settings)
	if !m.Settings.Open {
		t.Fatal("Settings modal did not open")
	}
	clickLabel(t, driver, m.T().SettingsTabNetwork)
	if m.Settings.Tab != 1 {
		t.Fatal("Settings proxy tab did not switch")
	}
	clickLabel(t, driver, m.T().Save)
	if m.Settings.Open {
		t.Fatal("Settings modal did not close after Save")
	}
	_ = d2
}

func TestHeadlessVirtualizedListWithManyDownloads(t *testing.T) {
	m := NewModel(nil, nil)
	snap := engine.Snapshot{
		Downloads: make([]engine.DLView, 500),
	}
	for i := range snap.Downloads {
		snap.Downloads[i] = engine.DLView{
			ID:     fmt.Sprintf("dl-%04d", i),
			URL:    fmt.Sprintf("https://example.com/file-%04d.bin", i),
			Name:   fmt.Sprintf("file-%04d.bin", i),
			Size:   100 << 20,
			Done:   int64(i%100) << 20,
			Speed:  5 << 20,
			Status: engine.StDownloading,
			Conns:  16,
		}
	}
	m.RefreshFromSnapshot(snap)

	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// vivaui.List declares only visible rows + small overscan buffer (far fewer than 500)
	renderedRows := 0
	for _, lbl := range driver.Snapshot().Labels {
		if strings.HasPrefix(lbl.Value, "file-") && strings.HasSuffix(lbl.Value, ".bin") {
			renderedRows++
		}
	}
	if renderedRows == 0 || renderedRows > 30 {
		t.Fatalf("expected virtualized subset of rows (1..30), got %d", renderedRows)
	}

	// Verify responsive resize to minimum window bounds does not panic or lose content
	if err := driver.Resize(820, 500); err != nil {
		t.Fatal(err)
	}
	if !hasLabel(driver, "file-0000.bin") {
		t.Fatal("expected first download row still visible after resize to 820x500")
	}
}

func TestHeadlessFileDropAndThreadSafePost(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	m := NewModel(mgr, nil)
	m.SetLanguage("ru")
	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// Test Post + OnWake on background thread
	done := make(chan struct{})
	go func() {
		m.Post(func() {
			m.ShowToast("Фоновое обновление")
		})
		close(done)
	}()
	<-done
	select {
	case <-driver.Wakes():
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for driver wake after Post")
	}
	if err := driver.Pump(); err != nil {
		t.Fatal(err)
	}
	if !hasLabel(driver, "Фоновое обновление") {
		t.Fatal("Post/OnWake toast did not appear after Pump")
	}

	// Test OnFileDrop with a .txt links file
	linkFile := filepath.Join(dir, "links.txt")
	if err := os.WriteFile(linkFile, []byte("https://example.com/dropped.zip\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.handleDroppedFiles([]string{linkFile})
	if !m.Add.Open || !strings.Contains(m.Add.URL, "dropped.zip") {
		t.Fatalf("dropped links file did not open Add modal with URL, got open=%v url=%q", m.Add.Open, m.Add.URL)
	}
	m.Add.Open = false
	m.Invalidator.Invalidate()
	_ = driver.Pump()

	// Test real Viva driver.Drop with a .torrent file through vivaui.FileDropState (FileDropOver -> FileDropDrop)
	torrentFile := filepath.Join(dir, "sample.torrent")
	torrentData := []byte("d8:announce20:http://127.0.0.1/ann4:infod6:lengthi1024e4:name8:test.iso12:piece lengthi16384e6:pieces20:12345678901234567890ee")
	if err := os.WriteFile(torrentFile, torrentData, 0o600); err != nil {
		t.Fatal(err)
	}
	accepted, err := driver.Drop(gfx.FileDropEvent{Phase: gfx.FileDropOver, X: 300, Y: 300})
	if err != nil || !accepted {
		t.Fatalf("FileDropOver on window = (%v, %v), want (true, nil)", accepted, err)
	}
	accepted, err = driver.Drop(gfx.FileDropEvent{Phase: gfx.FileDropDrop, X: 300, Y: 300, Paths: []string{torrentFile}})
	if err != nil || !accepted {
		t.Fatalf("FileDropDrop on window = (%v, %v), want (true, nil)", accepted, err)
	}
	if err := driver.Pump(); err != nil {
		t.Fatal(err)
	}
	if !m.Add.Open || !strings.HasPrefix(m.Add.URL, "torrent:") || m.Add.Name != "test.iso" {
		t.Fatalf("dropped .torrent did not open Add modal via FileDropState: open=%v url=%q name=%q", m.Add.Open, m.Add.URL, m.Add.Name)
	}
	m.Add.Open = false
}

func TestMultilingual24LanguagesIncludingUzbekTurkmenTatar(t *testing.T) {
	if len(SupportedLanguages) < 20 {
		t.Fatalf("expected at least 20 languages, got %d", len(SupportedLanguages))
	}
	required := map[string]bool{"uz": false, "tk": false, "tt": false, "ru": false, "en": false}
	for _, l := range SupportedLanguages {
		if _, ok := required[l.Code]; ok {
			required[l.Code] = true
		}
		pack := LangPack(l.Code)
		if pack == nil {
			t.Fatalf("missing langPack for %q", l.Code)
		}
		val := reflect.ValueOf(*pack)
		typ := val.Type()
		for i := 0; i < val.NumField(); i++ {
			if strings.TrimSpace(val.Field(i).String()) == "" {
				t.Fatalf("language %q has empty translation for field %s", l.Code, typ.Field(i).Name)
			}
		}
	}
	for code, found := range required {
		if !found {
			t.Fatalf("required language %q missing from SupportedLanguages", code)
		}
	}

	m := NewModel(nil, nil)
	m.SetLanguage("ru")
	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	cases := []struct {
		code      string
		wantAdd   string
		wantEmpty string
	}{
		{"uz", "Havola qoʻshish", "Yuklamalar roʻyxati boʻsh"},
		{"tk", "Baglanyşyk goş", "Ýükleme sanawy boş"},
		{"tt", "Сылтама өстәү", "Йөкләмәләр исемлеге буш"},
		{"en", "Add Link", "No downloads yet"},
		{"ar", "إضافة رابط", "لا توجد تنزيلات"},
		{"ja", "リンク追加", "ダウンロードはありません"},
	}
	for _, tc := range cases {
		m.SetLanguage(tc.code)
		m.Invalidator.Invalidate()
		if err := driver.Pump(); err != nil {
			t.Fatal(err)
		}
		if !hasLabel(driver, tc.wantAdd) {
			t.Fatalf("lang=%s: expected Add button label %q", tc.code, tc.wantAdd)
		}
		if !hasLabel(driver, tc.wantEmpty) {
			t.Fatalf("lang=%s: expected empty state label %q", tc.code, tc.wantEmpty)
		}
	}
}

func assertLayoutClean(t *testing.T, driver *app.Driver, stage string) {
	t.Helper()
	snap := driver.Snapshot()
	if problems := headless.CheckLayout(snap); len(problems) > 0 {
		var details []string
		for i, p := range problems {
			if i == 8 {
				details = append(details, fmt.Sprintf("... (+%d more)", len(problems)-i))
				break
			}
			details = append(details, fmt.Sprintf("%s %q at (%.1f,%.1f %.1fx%.1f): %s",
				p.Kind, p.Text, p.Bounds.X, p.Bounds.Y, p.Bounds.Width, p.Bounds.Height, p.Detail))
		}
		t.Fatalf("%s layout has %d problems:\n  %s", stage, len(problems), strings.Join(details, "\n  "))
	}
	for _, hit := range snap.Hits {
		if hit.IsLabel || hit.Disabled {
			continue
		}
		if hit.Role == 0 || hit.Role == gfx.RoleMenu {
			continue
		}
		if strings.TrimSpace(hit.Label) == "" {
			t.Fatalf("%s has interactive control %v (role=%v bounds=%+v) with empty accessible name",
				stage, hit.ID, hit.Role, hit.Bounds)
		}
	}
}

func TestHeadlessLayoutCleanAcrossSizesAndLanguages(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	d1 := mgr.AddWithConns(engine.AddReq{
		URL:  "https://example.com/ubuntu-24.04.2-desktop-amd64.iso",
		Name: "ubuntu-24.04.2-desktop-amd64.iso",
		Dir:  dir,
	}, 16)
	mgr.AddWithConns(engine.AddReq{
		URL:  "https://example.com/intro-video.mp4",
		Name: "intro-video.mp4",
		Dir:  dir,
	}, 8)
	engine.AppendConnLog(d1.ID, "info", "Connected 16 streams to CDN")

	m := NewModel(mgr, nil)
	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// Check main layout across several languages & both wide and minimum sizes
	langs := []string{"ru", "en", "uz", "tk", "tt", "de", "ar"}
	for _, code := range langs {
		m.SetLanguage(code)
		m.Invalidator.Invalidate()
		if err := driver.Pump(); err != nil {
			t.Fatal(err)
		}
		if err := driver.Resize(1160, 740); err != nil {
			t.Fatal(err)
		}
		assertLayoutClean(t, driver, "main-wide-"+code)

		if err := driver.Resize(820, 500); err != nil {
			t.Fatal(err)
		}
		assertLayoutClean(t, driver, "main-min-"+code)
	}

	// Restore comfortable desktop size and verify Detail panel tabs + modals
	m.SetLanguage("ru")
	if err := driver.Resize(1160, 740); err != nil {
		t.Fatal(err)
	}
	clickID(t, driver, m.List.RowID(0))
	assertLayoutClean(t, driver, "detail-segments")

	clickLabel(t, driver, m.T().TabSpeedChart)
	assertLayoutClean(t, driver, "detail-chart")

	clickLabel(t, driver, m.T().TabConnLogs)
	assertLayoutClean(t, driver, "detail-logs")

	// Add Modal
	clickLabel(t, driver, m.T().AddLink)
	assertLayoutClean(t, driver, "modal-add")
	clickLabel(t, driver, m.T().Cancel)

	// Settings Modal (all 3 tabs)
	clickLabel(t, driver, m.T().Settings)
	assertLayoutClean(t, driver, "modal-settings-general")

	clickLabel(t, driver, m.T().SettingsTabNetwork)
	m.Settings.ProxyMode = 2
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	assertLayoutClean(t, driver, "modal-settings-network")

	clickLabel(t, driver, m.T().SettingsTabBrowser)
	assertLayoutClean(t, driver, "modal-settings-browser")
	clickLabel(t, driver, m.T().Cancel)

	// About Modal (opened via titlebar VivaZipline logo since About button was removed from left sidebar)
	clickLabel(t, driver, "VivaZipline")
	if !m.AboutOpen {
		t.Fatal("About modal did not open")
	}
	assertLayoutClean(t, driver, "modal-about")
	clickLabel(t, driver, m.T().Close)
	if m.AboutOpen {
		t.Fatal("About modal did not close")
	}
}

func TestHeadlessKeyboardShortcuts(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	d1 := mgr.AddWithConns(engine.AddReq{
		URL:  "https://example.com/shortcut-sample.zip",
		Name: "shortcut-sample.zip",
		Dir:  dir,
	}, 8)

	m := NewModel(mgr, nil)
	m.Dark = false
	m.syncTheme()
	m.SelectedID = d1.ID

	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// Alt+T and Ctrl/Cmd+Shift+T toggle theme (Primary+T no longer conflicts with browser tab shortcut)
	if err := driver.Chord(vivaui.Primary, "t"); err != app.ErrNoTerminal {
		t.Fatalf("expected Primary+T to be unhandled (ErrNoTerminal), got err=%v dark=%v", err, m.Dark)
	}
	if m.Dark {
		t.Fatal("Primary+T must no longer toggle theme")
	}
	if err := driver.Chord(vivaui.Alt, "t"); err != nil {
		t.Fatal(err)
	}
	if !m.Dark {
		t.Fatal("Alt+T did not toggle theme to dark")
	}
	if err := driver.Chord(vivaui.Primary|vivaui.Shift, "t"); err != nil {
		t.Fatal(err)
	}
	if m.Dark {
		t.Fatal("Primary+Shift+T did not toggle theme back to light")
	}

	// Cmd/Ctrl+I toggles detail inspector panel
	if err := driver.Chord(vivaui.Primary, "i"); err != nil {
		t.Fatal(err)
	}
	if !m.DetailOpen {
		t.Fatal("Primary+I did not open detail inspector")
	}
	if err := driver.Chord(vivaui.Primary, "i"); err != nil {
		t.Fatal(err)
	}
	if m.DetailOpen {
		t.Fatal("Primary+I did not close detail inspector")
	}

	// F1 opens About dialog
	if err := driver.Key(gfx.KeyF1, 0); err != nil {
		t.Fatal(err)
	}
	if !m.AboutOpen {
		t.Fatal("F1 did not open About modal")
	}
	clickLabel(t, driver, m.T().Close)
	if m.AboutOpen {
		t.Fatal("Close button did not dismiss About modal")
	}

	// Cmd/Ctrl+N opens Add Link modal
	if err := driver.Chord(vivaui.Primary, "n"); err != nil {
		t.Fatal(err)
	}
	if !m.Add.Open {
		t.Fatal("Primary+N did not open Add Link modal")
	}
	clickLabel(t, driver, m.T().Cancel)

	// Cmd/Ctrl+F focuses search bar
	if err := driver.Chord(vivaui.Primary, "f"); err != nil {
		t.Fatal(err)
	}
	if err := driver.Pump(); err != nil {
		t.Fatal(err)
	}
	if driver.Snapshot().Focused.IsZero() {
		t.Fatal("Primary+F did not move keyboard focus to search field")
	}
}

func TestHeadlessRightClickContextMenuAndEmptyAreas(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	d1 := mgr.AddWithConns(engine.AddReq{
		URL:  "https://example.com/context-test.zip",
		Name: "context-test.zip",
		Dir:  dir,
	}, 8)

	m := NewModel(mgr, nil)
	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// Find download row bounds and right-click it
	rowID := m.List.RowID(0)
	var rowBounds gfx.Rect
	for _, hit := range driver.Snapshot().Hits {
		if hit.ID == rowID {
			rowBounds = hit.Bounds
			break
		}
	}
	if rowBounds.Width == 0 {
		t.Fatal("download row hit not found")
	}
	if err := driver.ClickButton(rowBounds.X+40, rowBounds.Y+rowBounds.Height/2, gfx.PointerButtonSecondary); err != nil {
		t.Fatal(err)
	}
	if !hasLabel(driver, m.T().CtxCopyURL) || !hasLabel(driver, m.T().CtxClearCompleted) || !hasLabel(driver, m.T().CtxClearHistory) {
		t.Fatal("right-click context menu missing expected row/history commands")
	}
	assertLayoutClean(t, driver, "row-context-menu")
	// Dismiss context menu with Escape and test row "..." button menu as well
	if err := driver.Key(gfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	if hasLabel(driver, m.T().CtxCopyURL) {
		t.Fatal("context menu did not close on Escape")
	}
	clickLabel(t, driver, m.T().Details)
	if !hasLabel(driver, m.T().CtxCopyURL) {
		t.Fatal("row action menu did not open")
	}
	if err := driver.Key(gfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	// Right-click empty window space, sidebar, and search field
	if err := driver.ClickButton(10, 100, gfx.PointerButtonSecondary); err != nil {
		t.Fatal(err)
	}
	if err := driver.ClickButton(500, 500, gfx.PointerButtonSecondary); err != nil {
		t.Fatal(err)
	}
	if err := driver.Key(gfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	// Open empty state and right-click empty workspace to verify workspace context menu opens.
	mgr.Remove([]string{d1.ID}, false)
	m.RefreshFromSnapshot(mgr.Snapshot(nil))
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if err := driver.ClickButton(600, 350, gfx.PointerButtonSecondary); err != nil {
		t.Fatal(err)
	}
	if !hasLabel(driver, m.T().CtxClearHistory) {
		t.Fatal("expected workspace context menu to show Clear all history command")
	}
}

func TestTitlebarNoOverlapWithWindowControls(t *testing.T) {
	m := NewModel(nil, nil)
	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	widths := []int{820, 900, 1020, 1130, 1160, 1440}
	for _, lang := range []string{"ru", "en", "de"} {
		m.SetLanguage(lang)
		for _, w := range widths {
			if err := driver.Resize(w, 700); err != nil {
				t.Fatal(err)
			}
			snap := driver.Snapshot()
			var minHit, maxHit, closeHit *gfx.Hit
			for i := range snap.Hits {
				h := &snap.Hits[i]
				if h.IsLabel {
					continue
				}
				switch h.Label {
				case "Minimize":
					minHit = h
				case "Maximize", "Restore":
					maxHit = h
				case "Close":
					closeHit = h
				}
			}
			if minHit == nil || maxHit == nil || closeHit == nil {
				continue // macOS/web driver where trailing insets == 0
			}
			// Verify equal 46px width & strict horizontal alignment across all 3 window controls.
			for _, h := range []*gfx.Hit{minHit, maxHit, closeHit} {
				if h.Bounds.Width != app.WindowControlWidth || h.Bounds.Y != 0 || h.Bounds.Height != titlebarHeight {
					t.Fatalf("lang=%s w=%d control %q misaligned: bounds=%+v", lang, w, h.Label, h.Bounds)
				}
			}
			if maxHit.Bounds.X != minHit.Bounds.X+app.WindowControlWidth || closeHit.Bounds.X != maxHit.Bounds.X+app.WindowControlWidth {
				t.Fatalf("lang=%s w=%d controls not contiguous: min=%v max=%v close=%v",
					lang, w, minHit.Bounds.X, maxHit.Bounds.X, closeHit.Bounds.X)
			}

			// Verify NO interactive titlebar app control (including theme toggle + hover zone) overlaps Minimize.
			for _, h := range snap.Hits {
				if h.IsLabel || h.Role == 0 || h.Bounds.Y >= titlebarHeight {
					continue
				}
				if h.Label == "Minimize" || h.Label == "Maximize" || h.Label == "Restore" || h.Label == "Close" {
					continue
				}
				rightEdge := h.Bounds.X + h.Bounds.Width
				if rightEdge > minHit.Bounds.X-12 {
					t.Fatalf("lang=%s w=%d titlebar hit %q (right=%.1f) encroaches on Minimize (x=%.1f)",
						lang, w, h.Label, rightEdge, minHit.Bounds.X)
				}
			}
		}
	}
}

func TestToastIconsAndXMLGeneration(t *testing.T) {
	pngBytes := toastDoneIconPNG()
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("decode toastDoneIconPNG: %v", err)
	}
	if img.Bounds().Dx() != 128 || img.Bounds().Dy() != 128 {
		t.Fatalf("expected 128x128 done icon, got %v", img.Bounds())
	}
	// Verify bottom-right completion badge contains bright green checkmark disc.
	r, g, b, a := img.At(96, 86).RGBA()
	if a == 0 || g <= r || g <= b {
		t.Fatalf("expected green badge pixel around (96,86), got rgba=(%d,%d,%d,%d)", r>>8, g>>8, b>>8, a>>8)
	}

	if len(toastAppIconPNG()) == 0 {
		t.Fatal("toastAppIconPNG is empty")
	}

	xmlOut := buildToastXML("Загрузка завершена", "archive & <1>.zip", `C:\Users\ZN\toast\done_icon_v3.png`, "Открыть файл", "Показать в папке", true)
	for _, want := range []string{
		`<image placement="appLogoOverride"`,
		`done_icon_v3.png`,
		`archive &amp; &lt;1&gt;.zip`,
		`arguments="open"`,
		`arguments="reveal"`,
	} {
		if !strings.Contains(xmlOut, want) {
			t.Fatalf("buildToastXML missing %q in:\n%s", want, xmlOut)
		}
	}
}

func TestAppVersionMatchesManifest(t *testing.T) {
	if !strings.HasPrefix(AppVersion, "0.") {
		t.Fatalf("expected Zero-based SemVer (0.Y.Z), got %q", AppVersion)
	}
	parts := strings.Split(AppVersion, ".")
	if len(parts) != 3 {
		t.Fatalf("expected 0.Y.Z format, got %q", AppVersion)
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "viva.toml"))
	if err != nil {
		t.Fatalf("read viva.toml: %v", err)
	}
	wantLine := fmt.Sprintf(`version = "%s"`, AppVersion)
	if !strings.Contains(string(raw), wantLine) {
		t.Fatalf("viva.toml missing %q", wantLine)
	}
}

func TestSettingsScrollLayoutRussianLocalizationAndDisabledStates(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	m := NewModel(mgr, nil)
	m.SetLanguage("ru")
	m.BridgeStatus = "Not connected"
	m.RefreshFromSnapshot(mgr.Snapshot(nil))

	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// 1. Empty list: Start, Pause, Delete toolbar controls are hidden completely.
	snap := driver.Snapshot()
	for _, lbl := range []string{m.T().Start, m.T().Pause, m.T().Delete} {
		for _, h := range snap.Hits {
			if !h.IsLabel && h.Label == lbl {
				t.Fatalf("expected toolbar button %q hidden when download list is empty", lbl)
			}
		}
	}

	// Add an active-list item without selection: Start, Pause, Delete appear and remain disabled until selected.
	_ = mgr.AddWithConns(engine.AddReq{
		URL:  "https://example.com/toolbar-check.zip",
		Name: "toolbar-check.zip",
		Dir:  dir,
	}, 4)
	m.SelectedID = ""
	m.RefreshFromSnapshot(mgr.Snapshot(nil))
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	snap = driver.Snapshot()
	for _, lbl := range []string{m.T().Start, m.T().Pause, m.T().Delete} {
		found := false
		for _, h := range snap.Hits {
			if h.IsLabel || h.Label != lbl {
				continue
			}
			found = true
			if !h.Disabled {
				t.Fatalf("expected toolbar button %q disabled without selection", lbl)
			}
			if h.Cursor != gfx.PointerCursorNotAllowed {
				t.Fatalf("expected toolbar button %q cursor=PointerCursorNotAllowed, got %v", lbl, h.Cursor)
			}
		}
		if !found {
			t.Fatalf("toolbar button %q not found when list has downloads", lbl)
		}
	}

	// 2. Full Russian localization on main screen (Main queue, Не подключен, МБ/с).
	if !hasLabel(driver, "Основная очередь") {
		var lbls []string
		for _, l := range driver.Snapshot().Labels {
			lbls = append(lbls, l.Value)
		}
		t.Fatalf("expected localized queue name Основная очередь, labels=%v", lbls)
	}
	if hasLabel(driver, "Main queue") {
		t.Fatal("unexpected untranslated Main queue in Russian UI")
	}
	if !hasLabel(driver, "Браузер: Не подключен") {
		t.Fatal("expected localized browser status Браузер: Не подключен")
	}
	if hasLabel(driver, "Not connected") {
		t.Fatal("unexpected untranslated Not connected in Russian UI")
	}
	if !hasLabel(driver, "МБ/с") {
		t.Fatal("expected localized speed unit МБ/с")
	}
	if hasLabel(driver, "MB/s") {
		t.Fatal("unexpected untranslated MB/s in Russian UI")
	}

	// Verify browser bridge indicator state transitions (disconnected -> connected).
	if txt, kind := m.bridgeIndicatorState(); kind != bridgeStateDisconnected || txt != "Не подключен" {
		t.Fatalf("expected disconnected state, got (%q, %d)", txt, kind)
	}
	m.BridgeStatus = "Connected (native host)"
	if txt, kind := m.bridgeIndicatorState(); kind != bridgeStateConnected || txt != m.T().ExtStatusNative {
		t.Fatalf("expected connected state, got (%q, %d)", txt, kind)
	}

	// 3. Open Settings modal and check all toggles visible above footer at desktop size & clean at min size.
	m.OpenSettingsModal(0)
	m.Invalidator.Invalidate()
	_ = driver.Pump()

	if strings.Contains(m.T().SettingsDesc, "Keychain") || strings.Contains(m.T().SettingsDesc, "Credential Manager") {
		t.Fatalf("expected Russian SettingsDesc without English Keychain/Credential Manager, got %q", m.T().SettingsDesc)
	}
	assertLayoutClean(t, driver, "settings-general-desktop")

	snapDlg := driver.Snapshot()
	var saveBounds gfx.Rect
	for _, h := range snapDlg.Hits {
		if !h.IsLabel && h.Label == m.T().Save {
			saveBounds = h.Bounds
			break
		}
	}
	if saveBounds.Width == 0 {
		t.Fatal("Save button hit not found in Settings modal")
	}
	for _, swLbl := range []string{m.T().SettingsKeepAwake, m.T().SettingsTray, m.T().SettingsClipMon, m.T().UpdateAutoCheck, m.T().SettingsAutostart} {
		var swBounds gfx.Rect
		for _, h := range snapDlg.Hits {
			if !h.IsLabel && h.Label == swLbl {
				swBounds = h.Bounds
				break
			}
		}
		if swBounds.Width == 0 {
			t.Fatalf("switch %q missing from Settings modal hits", swLbl)
		}
		if swBounds.Y+swBounds.Height > saveBounds.Y-4 {
			t.Fatalf("switch %q (bottom=%.1f) overlaps or reaches past Save footer (top=%.1f)",
				swLbl, swBounds.Y+swBounds.Height, saveBounds.Y)
		}
	}

	// Also verify clean layout at minimum 820x500 window height (scrolling container protects footer).
	if err := driver.Resize(820, 500); err != nil {
		t.Fatal(err)
	}
	assertLayoutClean(t, driver, "settings-general-compact")
}

func TestAutoUpdateUIStatesAndSidebarBadge(t *testing.T) {
	m := NewModel(nil, nil)
	m.SetLanguage("ru")

	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// 1. When update 0.5.0 is available at 0%, bottom-left sidebar badge MUST stay hidden until 100%.
	m.Snap.Update = &engine.UpdateView{
		Current: AppVersion,
		Version: "0.5.0",
		Notes:   []string{"Автообновление через GitHub Releases", "Улучшена стабильность"},
		Asset:   "VivaZipline-0.5.0-windows-amd64-setup.exe",
		URL:     "https://github.com/jusix08062004/VivaZipline/releases/download/v0.5.0/VivaZipline-0.5.0-windows-amd64-setup.exe",
		Page:    "https://github.com/jusix08062004/VivaZipline/releases/tag/v0.5.0",
		Kind:    "nsis",
		Install: true,
		Checked: 1700000000000,
		Pct:     0,
	}
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if hasLabel(driver, "Обновить v0.5.0") {
		t.Fatal("sidebar update badge button 'Обновить v0.5.0' must be hidden at 0%")
	}

	// 2. Opening About modal displays release notes, links, and 'Обновить и перезапустить' cleanly.
	m.AboutOpen = true
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !hasLabel(driver, "Доступна версия 0.5.0") || !hasLabel(driver, "Обновить и перезапустить") {
		t.Fatal("expected update status and install button in About modal")
	}
	if !hasLabel(driver, m.T().AboutLinksHeader) {
		t.Fatal("expected Links & Libraries header in About modal")
	}
	assertLayoutClean(t, driver, "about-update-available")

	// Also verify compact 820x500 layout inside About modal with update notes.
	if err := driver.Resize(820, 500); err != nil {
		t.Fatal(err)
	}
	assertLayoutClean(t, driver, "about-update-compact")

	// 3. Downloading progress state disables 'Проверить обновления' and keeps sidebar badge hidden until 100%.
	m.Snap.Update.State = "downloading"
	m.Snap.Update.Pct = 62
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !hasLabel(driver, "Загрузка обновления (62%)") {
		t.Fatal("expected downloading progress label in About modal")
	}
	if hasLabel(driver, "Обновить v0.5.0") {
		t.Fatal("sidebar update badge must stay hidden while downloading at 62%")
	}
	snap := driver.Snapshot()
	chkDisabled := false
	for _, h := range snap.Hits {
		if !h.IsLabel && h.Label == m.T().CheckUpdates {
			chkDisabled = h.Disabled
			break
		}
	}
	if !chkDisabled {
		t.Fatal("expected Check Updates button disabled during update download")
	}
	assertLayoutClean(t, driver, "about-update-downloading")

	// 4. At 100% downloaded, sidebar update badge button appears.
	m.AboutOpen = false
	m.Snap.Update.State = "installing"
	m.Snap.Update.Pct = 100
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !hasLabel(driver, "Обновить v0.5.0") {
		t.Fatal("expected sidebar update badge button 'Обновить v0.5.0' when Pct == 100")
	}

	// 5. Up-to-date state renders check status cleanly.
	m.AboutOpen = true
	m.Snap.Update = &engine.UpdateView{
		Current: AppVersion,
		Checked: 1700000000000,
	}
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !hasLabel(driver, m.T().UpToDate) {
		t.Fatalf("expected up-to-date label %q in About modal", m.T().UpToDate)
	}

	// 6. Dedicated Update Modal opens via BeginUpdateInModal and renders downloading progress bar cleanly.
	m.AboutOpen = false
	m.Snap.Update = &engine.UpdateView{
		Current: AppVersion,
		Version: "0.5.0",
		Notes:   []string{"Загрузка в модальном окне"},
		URL:     "https://github.com/jusix08062004/VivaZipline/releases/download/v0.5.0/VivaZipline-0.5.0-windows-amd64-setup.exe",
		Install: true,
		State:   "downloading",
		Pct:     45,
	}
	m.UpdateModalOpen = true
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !hasLabel(driver, "Загрузка обновления (45%)") {
		t.Fatal("expected dedicated update modal to show downloading progress percentage")
	}
	assertLayoutClean(t, driver, "dedicated-update-modal")
}

func TestETAExactMathSearchWidthThemesIconsAndPairing(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	m := NewModel(mgr, nil)
	m.SetLanguage("ru")

	// 1. ETA calculation: 3.82 GiB remaining at 2.48 MiB/s MUST be ~26:17, never 33:42.
	remGB := 3.82
	remBytes := int64(remGB * 1024 * 1024 * 1024)
	spdBps := 2.48 * 1024 * 1024
	vm := buildRowVM(engine.DLView{
		ID:     "eta-test",
		Name:   "large.iso",
		Size:   remBytes,
		Done:   0,
		Speed:  spdBps,
		Status: engine.StDownloading,
		Conns:  16,
	}, m.Lang, m.T())
	if vm.ETAText != "26:17" {
		t.Fatalf("expected ETA 26:17 for 3.82 GiB at 2.48 MiB/s, got %q", vm.ETAText)
	}
	if !strings.Contains(vm.SizeText, "ГБ") {
		t.Fatalf("expected localized Russian size unit ГБ in %q", vm.SizeText)
	}

	// 2. Turkmen localization uses 'gatnaşyjy' instead of 'pir'
	if strings.Contains(strings.ToLower(LangPack("tk").PeersFmt), "pir") {
		t.Fatalf("expected Turkmen PeersFmt without 'pir', got %q", LangPack("tk").PeersFmt)
	}

	// 3. Themes switch cleanly and toggle light/dark icons.
	for _, th := range SupportedThemes {
		m.ApplyTheme(th.ID)
		if m.Dark != th.Dark {
			t.Fatalf("theme %s Dark=%v, want %v", th.ID, m.Dark, th.Dark)
		}
		ico := MainWindowIconForTheme(m.Dark)
		if len(ico.RGBA) == 0 {
			t.Fatalf("theme %s window icon missing", th.ID)
		}
		bmp := AppIconBitmapForTheme(m.Dark)
		if len(bmp.Pix) == 0 {
			t.Fatalf("theme %s app icon bitmap missing", th.ID)
		}
	}
	m.ApplyTheme("ocean")
	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// 4. Search field has >= 170px width at default 1160x740 window so placeholder isn't truncated to "UR..."
	snap := driver.Snapshot()
	var searchW float32
	for _, h := range snap.Hits {
		if !h.IsLabel && h.Label == m.T().SearchLabel {
			searchW = h.Bounds.Width
			break
		}
	}
	if searchW < 170 {
		t.Fatalf("search field width = %.1fpx at 1160x740, want >= 170px", searchW)
	}

	// 5. Pairing modal renders cleanly when triggered
	m.OpenPairModal("pair-1", "Google Chrome", "0.1.3", "chrome-extension://test")
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !hasLabel(driver, m.T().PairAllow) || !hasLabel(driver, m.T().PairDeny) {
		t.Fatal("expected Allow and Deny buttons in browser pairing modal")
	}
	assertLayoutClean(t, driver, "pair-modal")
}

func TestHeaderThemeButtonIconPickerExtGuideAndSafeAuthorLink(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	m := NewModel(mgr, nil)
	m.SetLanguage("ru")
	m.BridgeStatus = "Not connected"
	m.RefreshFromSnapshot(mgr.Snapshot(nil))

	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// 1. Fixed-size Theme button stays unclipped at narrow 820x500 width.
	if err := driver.Resize(820, 500); err != nil {
		t.Fatal(err)
	}
	assertLayoutClean(t, driver, "header-narrow")
	themeLbl := m.T().ThemeDark
	if m.Dark {
		themeLbl = m.T().ThemeLight
	}
	var themeBounds gfx.Rect
	for _, h := range driver.Snapshot().Hits {
		if !h.IsLabel && h.Label == themeLbl {
			themeBounds = h.Bounds
			break
		}
	}
	if themeBounds.Width < 30 || themeBounds.Height < 28 {
		t.Fatalf("expected fixed theme button >= 30x28 at 820x500, got %.1fx%.1f", themeBounds.Width, themeBounds.Height)
	}

	// Restore desktop size & verify header GitHub icon button (no language Select in header)
	if err := driver.Resize(1160, 740); err != nil {
		t.Fatal(err)
	}
	for _, h := range driver.Snapshot().Hits {
		if !h.IsLabel && h.Label == m.T().SettingsLanguage {
			t.Fatal("Language Select must not appear in header titlebar")
		}
	}
	clickLabel(t, driver, "GitHub")
	if got, ok := driver.LastOpenedURL(); !ok || got != repoURL {
		t.Fatalf("header GitHub LastOpenedURL = (%q, %v), want (%q, true)", got, ok, repoURL)
	}

	// 2. Clicking Browser status row opens Extension Install Guide modal.
	clickLabel(t, driver, m.T().BrowserPrefix+": "+m.T().ExtStatusDisconnected)
	if !m.ExtGuideOpen {
		t.Fatal("clicking browser status row did not open Extension Guide modal")
	}
	assertLayoutClean(t, driver, "ext-guide-modal")
	clickLabel(t, driver, m.T().Close)

	// 3. App Icon Picker supports all presets cleanly (window + tray) & persists across restart.
	for _, preset := range SupportedAppIcons {
		m.ApplyAppIcon(preset)
		if wi := m.AppWindowIcon(); len(wi.RGBA) == 0 {
			t.Fatalf("AppWindowIcon empty for preset %q", preset)
		}
		if bmp := m.AppIconBitmap(); len(bmp.Pix) == 0 {
			t.Fatalf("AppIconBitmap empty for preset %q", preset)
		}
		if tr := makeTrayIconForPreset(preset, m.Dark); len(tr.RGBA) != 32*32*4 {
			t.Fatalf("makeTrayIconForPreset invalid for preset %q", preset)
		}
	}
	if bytes.Equal(makeTrayIconForPreset("ocean", false).RGBA, makeTrayIconForPreset("sunset", false).RGBA) {
		t.Fatal("expected distinct tray icons for ocean vs sunset presets")
	}
	m.OpenSettingsModal(0)
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	assertLayoutClean(t, driver, "settings-with-icon-picker")
	m.Settings.Open = false

	// 4. Clicking Author and Viva links in About works safely without Zipline link or closing the app.
	m.AboutOpen = true
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	assertLayoutClean(t, driver, "about-links-and-libs")
	if !hasLabel(driver, m.T().AboutChangelogHeader) || !hasLabel(driver, aboutChangelogEntries(m.Lang)[0].Version) {
		t.Fatal("expected Changelog section and latest version inside About modal")
	}
	if hasLabel(driver, "purego") {
		t.Fatal("expected libraries section removed from About modal")
	}
	if hasHitLabel(driver, "Zipline") {
		t.Fatal("expected Zipline link button removed from About modal")
	}
	clickLabel(t, driver, m.T().AboutAuthor+": jusix08062004")
	if got, ok := driver.LastOpenedURL(); !ok || got != authorURL {
		t.Fatalf("LastOpenedURL = (%q, %v), want (%q, true)", got, ok, authorURL)
	}
	clickLabel(t, driver, "Viva")
	if got, ok := driver.LastOpenedURL(); !ok || got != vivaRepoURL {
		t.Fatalf("Viva LastOpenedURL = (%q, %v), want (%q, true)", got, ok, vivaRepoURL)
	}
	if !m.AboutOpen {
		t.Fatal("expected About modal and application to remain open after clicking links")
	}

	// 4b. Open Settings Auto-Grouping tab and verify clean layout.
	m.AboutOpen = false
	m.OpenSettingsModal(3)
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	assertLayoutClean(t, driver, "settings-grouping-tab")
	m.Settings.Open = false

	// 5. Verify saved App Icon preset persists cleanly across Engine/Model restart.
	mgr.SetIconPref("sunset")
	mgr.Shutdown()
	mgr2 := engine.NewManager(dir)
	defer mgr2.Shutdown()
	m2 := NewModel(mgr2, nil)
	if m2.IconID != "sunset" {
		t.Fatalf("reloaded IconID = %q, want sunset", m2.IconID)
	}
}

func TestFontSwitcherAndExtensionGuideUX(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	m := NewModel(mgr, nil)
	m.SetLanguage("ru")

	// 1. All 24 language packs define new Font and ExtGuide copy strings and highlight VivaZipline.
	for _, info := range SupportedLanguages {
		p := LangPack(info.Code)
		if p.FontLabel == "" || p.FontSystem == "" || p.ExtGuideCopy == "" || p.ExtGuideCopied == "" || p.SettingsAutostart == "" {
			t.Fatalf("lang %q missing font/copy/autostart strings: %+v", info.Code, p)
		}
		if !strings.Contains(p.ExtGuideStep3, "VivaZipline") {
			t.Fatalf("lang %q ExtGuideStep3 does not mention VivaZipline: %q", info.Code, p.ExtGuideStep3)
		}
	}

	// 2. Font presets normalize cleanly and bundle TTFs register cleanly.
	if got := NormalizeFontID("IBM Plex Sans"); got != "ibm-plex-sans" {
		t.Fatalf("NormalizeFontID(IBM Plex Sans) = %q, want ibm-plex-sans", got)
	}
	if len(SupportedFonts) != 4 {
		t.Fatalf("len(SupportedFonts) = %d, want 4", len(SupportedFonts))
	}
	fams := RegisterBundledFonts()
	if _, ok := app.PlatformTextEngine().(gfx.FontRegistrar); ok {
		for _, id := range []string{"inter", "manrope", "ibm-plex-sans"} {
			if fams[id] == "" {
				t.Fatalf("expected embedded font %q to register with platform engine, errs=%v", id, registeredFontErrs)
			}
		}
	}

	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// Verify header groups alignment: Left (Add/Actions) -> Center (Search) -> Right (GitHub + Theme)
	if err := driver.Resize(1400, 800); err != nil {
		t.Fatal(err)
	}
	assertLayoutClean(t, driver, "header-centered-wide")
	findHit := func(lbl string) gfx.Rect {
		for _, h := range driver.Snapshot().Hits {
			if !h.IsLabel && h.Label == lbl {
				return h.Bounds
			}
		}
		return gfx.Rect{}
	}
	addR := findHit(m.T().AddLink)
	searchR := findHit(m.T().SearchLabel)
	ghR := findHit("GitHub")
	themeLbl := m.T().ThemeDark
	if m.Dark {
		themeLbl = m.T().ThemeLight
	}
	themeR := findHit(themeLbl)
	if addR.Width == 0 || searchR.Width == 0 || ghR.Width == 0 || themeR.Width == 0 {
		t.Fatalf("missing header hits: add=%+v search=%+v gh=%+v theme=%+v", addR, searchR, ghR, themeR)
	}
	if !(addR.X+addR.Width <= searchR.X && searchR.X+searchR.Width <= ghR.X && ghR.X+ghR.Width <= themeR.X) {
		t.Fatalf("unexpected header ordering: add=%.1f..%.1f search=%.1f..%.1f gh=%.1f theme=%.1f",
			addR.X, addR.X+addR.Width, searchR.X, searchR.X+searchR.Width, ghR.X, themeR.X)
	}
	leftGap := searchR.X - (addR.X + addR.Width)
	rightGap := ghR.X - (searchR.X + searchR.Width)
	if diff := leftGap - rightGap; diff > 24 || diff < -24 {
		t.Fatalf("expected Search centered between left actions and right buttons: leftGap=%.1f rightGap=%.1f", leftGap, rightGap)
	}
	if err := driver.Resize(1160, 740); err != nil {
		t.Fatal(err)
	}
	// Verify compact 820x500 window keeps Left/Search/GitHub/Theme cleanly ordered with zero overlap even when selection buttons show.
	_ = mgr.AddWithConns(engine.AddReq{
		URL:  "https://example.com/header-narrow-check.zip",
		Name: "header-narrow-check.zip",
		Dir:  dir,
	}, 4)
	m.RefreshFromSnapshot(mgr.Snapshot(nil))
	if err := driver.Resize(820, 500); err != nil {
		t.Fatal(err)
	}
	assertLayoutClean(t, driver, "header-centered-narrow-with-items")
	nAddR := findHit(m.T().AddLink)
	nSearchR := findHit(m.T().SearchLabel)
	nGhR := findHit("GitHub")
	nThemeR := findHit(themeLbl)
	if nAddR.X+nAddR.Width > nSearchR.X || nSearchR.X+nSearchR.Width > nGhR.X || nGhR.X+nGhR.Width > nThemeR.X {
		t.Fatalf("compact header overlap: add=%.1f..%.1f search=%.1f..%.1f gh=%.1f theme=%.1f",
			nAddR.X, nAddR.X+nAddR.Width, nSearchR.X, nSearchR.X+nSearchR.Width, nGhR.X, nThemeR.X)
	}
	if err := driver.Resize(1160, 740); err != nil {
		t.Fatal(err)
	}

	// Verify Font selector inside Settings modal layout across desktop & compact sizes.
	m.OpenSettingsModal(0)
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	assertLayoutClean(t, driver, "settings-font-desktop")
	if !hasHitLabel(driver, m.T().FontLabel) {
		t.Fatalf("Font selector %q not found in Settings hits", m.T().FontLabel)
	}
	m.ApplyFont("manrope")
	if m.FontID != "manrope" {
		t.Fatalf("FontID = %q, want manrope", m.FontID)
	}
	m.Settings.Open = false
	m.Invalidator.Invalidate()
	_ = driver.Pump()

	// 3. Extension guide shows absolute full path, copy buttons, & highlights VivaZipline across Edge/Chrome/Firefox.
	m.ExtGuideOpen = true
	for tab, sub := range []string{"chrome", "edge", "firefox"} {
		m.ExtGuideTab = tab
		m.Invalidator.Invalidate()
		_ = driver.Pump()
		assertLayoutClean(t, driver, "ext-guide-"+sub)

		fullPath := m.extensionBrowserPath(sub)
		if !filepath.IsAbs(fullPath) {
			t.Fatalf("extensionBrowserPath(%q) = %q, expected absolute path", sub, fullPath)
		}
		if !strings.HasSuffix(fullPath, string(filepath.Separator)+sub) {
			t.Fatalf("extensionBrowserPath(%q) = %q, expected %s suffix", sub, fullPath, sub)
		}
		if !hasLabelTextContaining(driver, fullPath) {
			t.Fatalf("expected full extension folder path %q across dialog labels", fullPath)
		}

		copyHits := 0
		for _, h := range driver.Snapshot().Hits {
			if !h.IsLabel && h.Label == m.T().ExtGuideCopy {
				copyHits++
			}
		}
		if copyHits != 2 {
			t.Fatalf("expected 2 Copy icon buttons in ExtGuide tab %s, got %d", sub, copyHits)
		}
	}

	// Clicking Copy triggers success toast cleanly without closing modal.
	clickLabel(t, driver, m.T().ExtGuideCopy)
	if !m.ExtGuideOpen {
		t.Fatal("ExtGuide modal closed unexpectedly after Copy")
	}

	// Verify font preference persists across Manager/Model restart.
	mgr.SetFontPref("jetbrains") // unknown rejected
	mgr.SetFontPref("ibm-plex-sans")
	mgr.Shutdown()
	mgr2 := engine.NewManager(dir)
	defer mgr2.Shutdown()
	m2 := NewModel(mgr2, nil)
	if m2.FontID != "ibm-plex-sans" {
		t.Fatalf("reloaded FontID = %q, want ibm-plex-sans", m2.FontID)
	}
}

func TestAutostartSettingAndTrayToggle(t *testing.T) {
	origApply := applyAutostart
	t.Cleanup(func() { applyAutostart = origApply })

	var calls []struct {
		entry   app.Autostart
		enabled bool
	}
	applyAutostart = func(entry app.Autostart, enabled bool) error {
		calls = append(calls, struct {
			entry   app.Autostart
			enabled bool
		}{entry: entry, enabled: enabled})
		return nil
	}

	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	m := NewModel(mgr, nil)
	m.SetLanguage("ru")
	if m.EffectiveAutostart() {
		t.Fatal("expected autostart disabled by default")
	}

	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// 1. Enable autostart via Settings switch & Save (with Tray=true -> includes --nowindow)
	m.OpenSettingsModal(0)
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	clickLabel(t, driver, m.T().SettingsAutostart)
	if !m.Settings.Autostart {
		t.Fatal("expected Settings.Autostart switch to toggle on")
	}
	clickLabel(t, driver, m.T().Save)
	if len(calls) != 1 || !calls[0].enabled || calls[0].entry.ID != autostartAppID || len(calls[0].entry.Args) != 1 || calls[0].entry.Args[0] != "--nowindow" {
		t.Fatalf("unexpected Settings autostart apply calls: %+v", calls)
	}
	if !mgr.SettingsSnapshot().Autostart {
		t.Fatal("expected Manager Settings.Autostart=true after Save")
	}

	// 2. Toggle off via ToggleAutostart (used by Tray menu item)
	if err := m.ToggleAutostart(); err != nil {
		t.Fatal(err)
	}
	if m.EffectiveAutostart() || mgr.SettingsSnapshot().Autostart {
		t.Fatal("expected autostart false after ToggleAutostart")
	}
	if len(calls) != 2 || calls[1].enabled {
		t.Fatalf("expected second apply call with enabled=false, got %+v", calls)
	}

	// 3. Re-enable with Tray=false -> no --nowindow arg; persists across restart
	st := mgr.SettingsSnapshot()
	st.Tray = false
	if err := mgr.ApplySettings(st); err != nil {
		t.Fatal(err)
	}
	if err := m.ToggleAutostart(); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 3 || !calls[2].enabled || len(calls[2].entry.Args) != 0 {
		t.Fatalf("expected autostart without --nowindow when Tray=false, got %+v", calls)
	}

	mgr.Shutdown()
	mgr2 := engine.NewManager(dir)
	defer mgr2.Shutdown()
	m2 := NewModel(mgr2, nil)
	if !m2.EffectiveAutostart() || !m2.Settings.Autostart {
		t.Fatal("expected Autostart=true persisted across Manager/Model restart")
	}
}

func TestExtGuideAboutLinksAndSidebarAlignment(t *testing.T) {
	m := NewModel(nil, nil)
	m.SetLanguage("ru")
	m.BridgeStatus = "ok"

	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	if err := driver.Resize(1240, 780); err != nil {
		t.Fatal(err)
	}

	findHit := func(lbl string) gfx.Rect {
		for _, h := range driver.Snapshot().Hits {
			if !h.IsLabel && h.Label == lbl {
				return h.Bounds
			}
		}
		return gfx.Rect{}
	}

	// 1. Check Sidebar browser bridge indicator alignment & clean layout.
	assertLayoutClean(t, driver, "sidebar-indicator")

	// 2. Check Extension Guide modal: badges aligned, no overflow, clean layout, open folder clickable.
	m.ExtGuideOpen = true
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	assertLayoutClean(t, driver, "ext-guide-modal")
	openBtnR := findHit(m.T().ExtGuideOpenFolder)
	if openBtnR.Width == 0 {
		t.Fatalf("expected ExtGuideOpenFolder button hit")
	}
	m.ExtGuideOpen = false

	// 3. Check About modal Links header & button rows left-aligned cleanly.
	m.AboutOpen = true
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	assertLayoutClean(t, driver, "about-links-modal")

	repoR := findHit(m.T().AboutRepo)
	authorR := findHit(m.T().AboutAuthor + ": jusix08062004")
	vivaR := findHit("Viva")
	licR := findHit(m.T().AboutLicense + ": MIT")
	if repoR.Width == 0 || authorR.Width == 0 || vivaR.Width == 0 || licR.Width == 0 {
		t.Fatalf("missing About links hits: repo=%+v author=%+v viva=%+v lic=%+v", repoR, authorR, vivaR, licR)
	}
	if zipR := findHit("Zipline"); zipR.Width != 0 {
		t.Fatalf("expected Zipline button removed from About modal, got %+v", zipR)
	}
	if repoR.X != vivaR.X {
		t.Fatalf("expected Row1 left edge (X=%.1f) to align cleanly with Row2 left edge (X=%.1f)", repoR.X, vivaR.X)
	}
	if (authorR.X+authorR.Width)-(licR.X+licR.Width) > 2 || (licR.X+licR.Width)-(authorR.X+authorR.Width) > 2 {
		t.Fatalf("expected Row1 right edge (%.1f) and Row2 right edge (%.1f) to align cleanly",
			authorR.X+authorR.Width, licR.X+licR.Width)
	}
}

func hasHitLabel(driver *app.Driver, lbl string) bool {
	for _, h := range driver.Snapshot().Hits {
		if !h.IsLabel && h.Label == lbl {
			return true
		}
	}
	return false
}

func hasLabelTextContaining(driver *app.Driver, needle string) bool {
	snap := driver.Snapshot()
	var parts []string
	for _, l := range snap.Labels {
		parts = append(parts, l.Value)
	}
	return strings.Contains(strings.Join(parts, " "), needle) ||
		strings.Contains(strings.Join(parts, ""), needle)
}

func TestTorrentAddModalInspectorTabsAndSettings(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	m := NewModel(mgr, nil)
	m.SetLanguage("ru")

	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// 1. Open multi-file .torrent and verify file list, summary, checkboxes & clean modal layout.
	multiPath := filepath.Join(dir, "bundle.torrent")
	multiData := []byte("d8:announce25:http://127.0.0.1/announce4:infod5:filesld6:lengthi4096e4:pathl9:movie.mkveed6:lengthi512e4:pathl10:readme.txteee4:name6:Bundle12:piece lengthi16384e6:pieces20:12345678901234567890ee")
	if err := os.WriteFile(multiPath, multiData, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.OpenLocalTorrentFile(multiPath); err != nil {
		t.Fatal(err)
	}
	m.Invalidator.Invalidate()
	_ = driver.Pump()

	if !m.Add.Open || m.Add.Torrent == nil || len(m.Add.Torrent.Files) != 2 {
		t.Fatalf("expected open Add modal with 2 torrent files, got open=%v torrent=%+v", m.Add.Open, m.Add.Torrent)
	}
	assertLayoutClean(t, driver, "add-torrent-multifile")

	// Toggle sequential mode & skip second file, then add via Queue button (no network swarm needed).
	m.Add.TorSeq = true
	m.Add.TorSkip[1] = true
	m.Add.TorPrio[0] = 1
	clickLabel(t, driver, m.T().AddToQueue)
	m.RefreshFromSnapshot(mgr.Snapshot(nil))
	m.Invalidator.Invalidate()
	_ = driver.Pump()

	if m.Add.Open {
		t.Fatal("expected Add modal to close after adding torrent")
	}
	if m.Counts[CatTorrents] != 1 {
		t.Fatalf("expected 1 torrent in CatTorrents, got %d", m.Counts[CatTorrents])
	}
	if !m.DetailOpen || m.DetailTorrent == nil || !m.DetailTorrent.Seq {
		t.Fatalf("expected torrent selected with DetailOpen=true and Seq=true, got detail=%v tv=%+v", m.DetailOpen, m.DetailTorrent)
	}

	// 2. Verify all 5 Torrent Inspector tabs render cleanly without overlap/clipping.
	for tabIdx, name := range []string{"overview", "files", "peers", "chart", "logs"} {
		m.DetailTab = tabIdx
		m.Invalidator.Invalidate()
		_ = driver.Pump()
		assertLayoutClean(t, driver, "torrent-detail-"+name)
	}

	// 3. Verify Settings Tab 4 (Torrents) renders cleanly and saves configuration.
	m.DetailOpen = false
	m.OpenSettingsModal(4)
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	assertLayoutClean(t, driver, "settings-torrents-desktop")

	m.Settings.TorMaxPeers = "88"
	m.Settings.TorUpKB = "512"
	m.Settings.TorSeedRatio = "2.50"
	m.Settings.TorDHT = false
	clickLabel(t, driver, m.T().Save)
	m.Invalidator.Invalidate()
	_ = driver.Pump()

	st := mgr.SettingsSnapshot()
	if st.Torrent.MaxPeers != 88 || st.Torrent.UpKB != 512 || !st.Torrent.NoDHT {
		t.Fatalf("unexpected persisted torrent settings: %+v", st.Torrent)
	}
}

func TestClearCompletedClosesDetailsRefreshLinkAndPeerGrammar(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	m := NewModel(mgr, nil)
	m.SetLanguage("ru")

	// 1. Russian peer pluralization: 1 пир, 24 пира, 46 пиров, 11 пиров.
	for _, tc := range []struct {
		n    int
		want string
	}{
		{1, "1 пир"},
		{24, "24 пира"},
		{46, "46 пиров"},
		{11, "11 пиров"},
	} {
		if got := formatPeersCount(tc.n, m.Lang, m.T()); got != tc.want {
			t.Fatalf("formatPeersCount(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}

	// 2. RefreshFromSnapshot closes empty Detail panel when SelectedID is cleared by ClearCompleted().
	dl := mgr.AddWithConns(engine.AddReq{
		URL:  "https://example.com/archive.zip",
		Name: "archive.zip",
		Dir:  dir,
	}, 4)
	m.RefreshFromSnapshot(mgr.Snapshot(nil))
	m.SelectedID = dl.ID
	m.DetailOpen = true

	mgr.Remove([]string{dl.ID}, false)
	m.RefreshFromSnapshot(mgr.Snapshot(nil))
	if m.SelectedID != "" || m.DetailOpen {
		t.Fatalf("expected SelectedID=\"\" and DetailOpen=false after removal, got id=%q open=%v", m.SelectedID, m.DetailOpen)
	}

	// 3. Refresh Link modal opens cleanly for unfinished HTTP downloads & passes layout check.
	dl2 := mgr.AddWithConns(engine.AddReq{
		URL:  "https://example.com/expired.zip",
		Name: "expired.zip",
		Dir:  dir,
	}, 4)
	m.RefreshFromSnapshot(mgr.Snapshot(nil))
	m.SelectedID = dl2.ID
	m.DetailOpen = true

	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	clickLabel(t, driver, m.T().CtxUpdateLink)
	if !m.RefreshLink.Open || m.RefreshLink.DLID != dl2.ID {
		t.Fatalf("expected RefreshLink modal open for %s, got %+v", dl2.ID, m.RefreshLink)
	}
	assertLayoutClean(t, driver, "refresh-link-modal")
	clickLabel(t, driver, m.T().Cancel)

	// 4. Detached Inspector tab labels stay unclipped even at compact 560x380 and default 820x520 sizes.
	m.DetailTorrent = &engine.TorrentView{
		Peers: 32,
		Count: 3,
		Trackers: []engine.TrackerView{
			{Tier: 0, URL: "https://tracker.example/announce", Status: "ok", Seeders: 10, Peers: 32},
		},
	}
	var inspCanvas gfx.Canvas
	inspPage := vivaui.NewPage(vivaui.PageConfig{
		View:  m.inspectorPage,
		Theme: &m.ThemeVal,
	})
	inspDriver, err := app.NewDriver(desktop.Configure(inspPage, app.Config{
		Title:  m.T().InspectorTitle,
		Width:  560,
		Height: 380,
	}), &inspCanvas)
	if err != nil {
		t.Fatal(err)
	}
	defer inspDriver.Close()
	assertLayoutClean(t, inspDriver, "inspector-compact-560")

	if err := inspDriver.Resize(820, 520); err != nil {
		t.Fatal(err)
	}
	assertLayoutClean(t, inspDriver, "inspector-default-820")

	// 5. QR Code modal renders cleanly from Details button and closes on Close click.
	clickLabel(t, driver, m.T().QRModalTitle)
	if !m.QR.Open || m.QR.Code == nil || m.QR.Code.Size <= 0 {
		t.Fatalf("expected QR modal open with valid encoded matrix, got %+v", m.QR)
	}
	assertLayoutClean(t, driver, "qr-modal")
	clickLabel(t, driver, m.T().Close)
	if m.QR.Open {
		t.Fatal("expected QR modal to close on Close button")
	}
}

func TestAll24LanguagesCompleteAndLocalized(t *testing.T) {
	en := LangPack("en")
	if en == nil {
		t.Fatal("missing English language pack")
	}
	enVal := reflect.ValueOf(*en)
	typ := enVal.Type()

	for _, info := range SupportedLanguages {
		pack := LangPack(info.Code)
		if pack == nil {
			t.Fatalf("missing language pack %q", info.Code)
		}
		pVal := reflect.ValueOf(*pack)
		var sameList []string
		for i := 0; i < typ.NumField(); i++ {
			fName := typ.Field(i).Name
			s := pVal.Field(i).String()
			if strings.TrimSpace(s) == "" {
				t.Fatalf("lang %q has empty localization field %s", info.Code, fName)
			}
			if info.Code != "en" && s == enVal.Field(i).String() {
				sameList = append(sameList, fmt.Sprintf("%s=%q", fName, s))
			}
		}
		if info.Code != "en" {
			if pack.SettingsSaved == en.SettingsSaved ||
				pack.Cancel == en.Cancel ||
				pack.EmptyTitle == en.EmptyTitle ||
				pack.ClearHistoryTitle == en.ClearHistoryTitle ||
				pack.GrabSiteDesc == en.GrabSiteDesc ||
				pack.CmdPaletteEmpty == en.CmdPaletteEmpty {
				t.Fatalf("lang %q appears to contain untranslated English sentences", info.Code)
			}
			if len(sameList) > 65 {
				t.Fatalf("lang %q has unexpectedly many identical strings to English (%d / %d): %s", info.Code, len(sameList), typ.NumField(), strings.Join(sameList, ", "))
			}
		}
	}
}

func TestCommandPaletteGrabberAndCloudFolderModals(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	mgr.Add(engine.AddReq{
		URL:   "https://example.com/sdk-pack.zip",
		Name:  "sdk-pack.zip",
		Start: false,
	})

	m := NewModel(mgr, nil)
	m.SetLanguage("ru")

	var canvas gfx.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// 1. Command Palette opens with Ctrl+K / OpenPalette, renders interactive items on dialog layer, filters & executes on click.
	m.OpenPalette()
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !m.Palette.Open || len(m.Palette.Entries) < 5 {
		t.Fatalf("expected Command Palette open with populated entries, got open=%v count=%d", m.Palette.Open, len(m.Palette.Entries))
	}
	var cmdItemHit gfx.Hit
	for _, h := range driver.Snapshot().Hits {
		if !h.IsLabel && h.Label == m.T().AddLink && h.Layer >= 2 {
			cmdItemHit = h
		}
	}
	if cmdItemHit.ID.IsZero() {
		t.Fatal("expected Command Palette interactive item hit inside dialog layer")
	}
	assertLayoutClean(t, driver, "command-palette-modal")
	if err := driver.Click(cmdItemHit.Bounds.X+cmdItemHit.Bounds.Width/2, cmdItemHit.Bounds.Y+cmdItemHit.Bounds.Height/2); err != nil {
		t.Fatal(err)
	}
	_ = driver.Pump()
	if m.Palette.Open {
		t.Fatal("expected Command Palette to close after clicking an action")
	}
	if !m.Add.Open {
		t.Fatal("expected clicking AddLink in Command Palette to open Add Download modal")
	}
	m.Add.Open = false
	m.Invalidator.Invalidate()
	_ = driver.Pump()

	// 1b. Sidebar bottom Settings & Grabber buttons share equal height (34px), min width >= 244, and no About button in sidebar.
	var settingsH, grabH float32
	for _, h := range driver.Snapshot().Hits {
		if h.IsLabel || h.Bounds.Y < 500 {
			continue
		}
		if h.Label == m.T().Settings {
			settingsH = h.Bounds.Height
		}
		if h.Label == m.T().GrabSiteTitle {
			grabH = h.Bounds.Height
		}
		if h.Label == m.T().AboutTitle {
			t.Fatal("unexpected About button in bottom left sidebar")
		}
	}
	if settingsH < 33 || grabH < 33 || settingsH != grabH {
		t.Fatalf("expected equal Settings (%.1f) and Grabber (%.1f) sidebar button heights == 34", settingsH, grabH)
	}
	if m.SidebarSpt.Pos < sidebarMinW {
		t.Fatalf("expected sidebar width >= %.0f, got %.1f", sidebarMinW, m.SidebarSpt.Pos)
	}

	// 2. Site Grabber modal opens with beginner guide + crawler toggle and lays out cleanly.
	m.OpenGrabModal("https://example.com/files/")
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !m.Grab.Open {
		t.Fatal("expected Site Grabber modal open")
	}
	assertLayoutClean(t, driver, "site-grabber-modal")
	clickLabel(t, driver, m.T().Cancel)
	if m.Grab.Open {
		t.Fatal("expected Site Grabber modal to close on Cancel")
	}

	// 3. Add modal renders Cloud Folder file checklist cleanly.
	m.OpenAddModal("https://drive.google.com/drive/folders/demo123", "", "")
	m.Add.Probing = false
	m.Add.Kind = "cloud_folder"
	m.Add.Cloud = &engine.CloudFolderProbe{
		Name:    "SDK Bundle",
		Service: "Google Drive",
		Files: []engine.CloudFileProbe{
			{Name: "installer.exe", Size: 2048},
			{Name: "docs/manual.pdf", Size: 1024},
		},
	}
	m.Add.CloudSel = []bool{true, true}
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	assertLayoutClean(t, driver, "cloud-folder-add-modal")
	clickLabel(t, driver, m.T().Cancel)

	// 4. Middle ellipsis keeps file extensions visible, Export uses vivazipline- prefix, and Detached QR renders in inspectorPage.
	shortISO := middleEllipsisExt("Adobe.Photoshop.2027.Multilingual.Enterprise.x64.iso", 34)
	if !strings.HasSuffix(shortISO, ".iso") || !strings.Contains(shortISO, "...") {
		t.Fatalf("middleEllipsisExt failed to keep .iso suffix: %q", shortISO)
	}
	shortSHA := middleEllipsisExt("Adobe.Photoshop.2027.Multilingual.Enterprise.sha256", 34)
	if !strings.HasSuffix(shortSHA, ".sha256") || !strings.Contains(shortSHA, "...") {
		t.Fatalf("middleEllipsisExt failed to keep .sha256 suffix: %q", shortSHA)
	}

	_, jsonName := mgr.Export("json", nil, false)
	_, txtName := mgr.Export("txt", nil, false)
	if !strings.HasPrefix(jsonName, "vivazipline-") || !strings.HasPrefix(txtName, "vivazipline-") {
		t.Fatalf("expected vivazipline- export names, got %q and %q", jsonName, txtName)
	}

	m.SelectedID = m.AllRows[0].View.ID
	m.OpenQRModalIn("sdk-pack.zip", "https://example.com/sdk-pack.zip", true)
	var inspCanvas gfx.Canvas
	inspPage := vivaui.NewPage(vivaui.PageConfig{View: m.inspectorPage, Theme: &m.ThemeVal})
	inspCanvas.BeginFrame()
	inspPage.Draw(&inspCanvas, gfx.Rect{Width: 820, Height: 520}, m.inspectorPage)
	inspCanvas.EndFrame()
	inspHasQRTitle, inspHasQRCopy := false, false
	for _, tr := range inspCanvas.Texts() {
		if tr.Value == m.T().QRModalTitle && tr.Layer >= 2 {
			inspHasQRTitle = true
			break
		}
	}
	for _, h := range inspCanvas.Hits() {
		if h.Label == m.T().CtxCopyURL && h.Layer >= 2 {
			inspHasQRCopy = true
			break
		}
	}
	if !inspHasQRTitle || !inspHasQRCopy {
		t.Fatalf("expected QR modal inside detached inspectorPage (title=%v, copy=%v)", inspHasQRTitle, inspHasQRCopy)
	}
	m.QR.Open = false
}
