package uiapp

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
	"github.com/vivaui/viva/ui"

	"vivazipline/internal/engine"
)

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

func clickID(t *testing.T, driver *app.Driver, id ui.Identity) {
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
	var canvas ui.Canvas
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

	var canvas ui.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// ui.List declares only visible rows + small overscan buffer (far fewer than 500)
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
	var canvas ui.Canvas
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
	var canvas ui.Canvas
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
	var canvas ui.Canvas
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

	// About Modal (uses localized Close label instead of Cancel)
	clickLabel(t, driver, m.T().AboutTitle)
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

	var canvas ui.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// Cmd/Ctrl+T toggles theme
	if err := driver.Chord(ui.Primary, "t"); err != nil {
		t.Fatal(err)
	}
	if !m.Dark {
		t.Fatal("Primary+T did not toggle theme to dark")
	}

	// Cmd/Ctrl+I toggles detail inspector panel
	if err := driver.Chord(ui.Primary, "i"); err != nil {
		t.Fatal(err)
	}
	if !m.DetailOpen {
		t.Fatal("Primary+I did not open detail inspector")
	}
	if err := driver.Chord(ui.Primary, "i"); err != nil {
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
	if err := driver.Chord(ui.Primary, "n"); err != nil {
		t.Fatal(err)
	}
	if !m.Add.Open {
		t.Fatal("Primary+N did not open Add Link modal")
	}
	clickLabel(t, driver, m.T().Cancel)

	// Cmd/Ctrl+F focuses search bar
	if err := driver.Chord(ui.Primary, "f"); err != nil {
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
	var canvas ui.Canvas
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
	if !hasLabel(driver, m.T().CtxCopyURL) {
		t.Fatal("right-click context menu did not open")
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
	// Open empty state and right-click empty workspace
	mgr.Remove([]string{d1.ID}, false)
	m.RefreshFromSnapshot(mgr.Snapshot(nil))
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if err := driver.ClickButton(600, 350, gfx.PointerButtonSecondary); err != nil {
		t.Fatal(err)
	}
}

func TestTitlebarNoOverlapWithWindowControls(t *testing.T) {
	m := NewModel(nil, nil)
	var canvas ui.Canvas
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

	var canvas ui.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// 1. Empty list: Start, Pause, Delete MUST be disabled with PointerCursorNotAllowed.
	snap := driver.Snapshot()
	for _, lbl := range []string{m.T().Start, m.T().Pause, m.T().Delete} {
		found := false
		for _, h := range snap.Hits {
			if h.IsLabel || h.Label != lbl {
				continue
			}
			found = true
			if !h.Disabled {
				t.Fatalf("expected toolbar button %q disabled when list is empty", lbl)
			}
			if h.Cursor != gfx.PointerCursorNotAllowed {
				t.Fatalf("expected toolbar button %q cursor=PointerCursorNotAllowed, got %v", lbl, h.Cursor)
			}
		}
		if !found {
			t.Fatalf("toolbar button %q not found in hits", lbl)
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
	for _, swLbl := range []string{m.T().SettingsKeepAwake, m.T().SettingsTray, m.T().SettingsClipMon, m.T().UpdateAutoCheck} {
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

	var canvas ui.Canvas
	driver, err := app.NewDriver(NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	// 1. When update 0.5.0 is available, sidebar shows update badge button.
	m.Snap.Update = &engine.UpdateView{
		Current: AppVersion,
		Version: "0.5.0",
		Notes:   []string{"Автообновление через GitHub Releases", "Улучшена стабильность"},
		Asset:   "vivazipline-0.5.0-windows-amd64-setup.exe",
		URL:     "https://github.com/jusix08062004/VivaZipline/releases/download/v0.5.0/vivazipline-0.5.0-windows-amd64-setup.exe",
		Page:    "https://github.com/jusix08062004/VivaZipline/releases/tag/v0.5.0",
		Kind:    "nsis",
		Install: true,
		Checked: 1700000000000,
	}
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !hasLabel(driver, "Обновить v0.5.0") {
		t.Fatal("expected sidebar update badge button 'Обновить v0.5.0'")
	}

	// 2. Opening About modal displays release notes and 'Обновить и перезапустить' cleanly.
	m.AboutOpen = true
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !hasLabel(driver, "Доступна версия 0.5.0") || !hasLabel(driver, "Обновить и перезапустить") {
		t.Fatal("expected update status and install button in About modal")
	}
	assertLayoutClean(t, driver, "about-update-available")

	// Also verify compact 820x500 layout inside About modal with update notes.
	if err := driver.Resize(820, 500); err != nil {
		t.Fatal(err)
	}
	assertLayoutClean(t, driver, "about-update-compact")

	// 3. Downloading progress state renders smoothly.
	m.Snap.Update.State = "downloading"
	m.Snap.Update.Pct = 62
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !hasLabel(driver, "Загрузка обновления (62%)") {
		t.Fatal("expected downloading progress label in About modal")
	}
	assertLayoutClean(t, driver, "about-update-downloading")

	// 4. Up-to-date state renders check status cleanly.
	m.Snap.Update = &engine.UpdateView{
		Current: AppVersion,
		Checked: 1700000000000,
	}
	m.Invalidator.Invalidate()
	_ = driver.Pump()
	if !hasLabel(driver, m.T().UpToDate) {
		t.Fatalf("expected up-to-date label %q in About modal", m.T().UpToDate)
	}
}
