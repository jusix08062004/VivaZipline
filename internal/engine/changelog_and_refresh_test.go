package engine

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTorrentStorageSwitchesToReadOnlyOnFinished(t *testing.T) {
	dir := t.TempDir()
	mi := &Metainfo{
		Name: "archive.zip",
		Files: []TFile{
			{Path: []string{"archive.zip"}, Length: 128},
		},
		Total: 128,
	}
	ih := "0123456789abcdef0123456789abcdef01234567"
	st := newStorage(mi, dir, []bool{false}, ih)
	defer st.Close()

	payload := bytes.Repeat([]byte("Z"), 128)
	if err := st.WriteAt(payload, 0); err != nil {
		t.Fatalf("WriteAt: %v", err)
	}
	st.finished("magnet:?xt=urn:btih:0123456789abcdef", "")

	if !st.readOnly {
		t.Fatal("expected tstorage.readOnly = true after finished()")
	}
	if len(st.open) != 0 {
		t.Fatalf("expected open RW handles closed after finished(), got %d", len(st.open))
	}

	// Reading for seeding reopens strictly read-only, allowing concurrent external file open/rename checks.
	buf := make([]byte, 128)
	if err := st.ReadAt(buf, 0); err != nil {
		t.Fatalf("ReadAt while readOnly: %v", err)
	}
	if !bytes.Equal(buf, payload) {
		t.Fatal("ReadAt mismatch after finished()")
	}
	outPath := filepath.Join(dir, "archive.zip")
	f, err := os.Open(outPath)
	if err != nil {
		t.Fatalf("external read open failed while seeding: %v", err)
	}
	_ = f.Close()
}

func TestParseBilingualReleaseNotesFiltersInternalDevNotes(t *testing.T) {
	body := `## English
- Fixed opening completed torrent files on Windows while seeding.
- Updated AGENTS.md release automation and Manager.loop tests.
- Added HTTP link refresh dialog to resume expired downloads.

## Русский
- Исправлено открытие завершённых торрент-файлов на Windows во время раздачи.
- Исправлен ShellExecuteW и go vet в ci.yml.
- Добавлено обновление просроченных HTTP-ссылок для возобновления загрузок.
`
	en, ru := parseBilingualReleaseNotes(body)
	if len(en) != 2 || len(ru) != 2 {
		t.Fatalf("expected 2 filtered EN & 2 filtered RU bullets, got en=%v ru=%v", en, ru)
	}
	for _, s := range append(append([]string(nil), en...), ru...) {
		if strings.Contains(s, "AGENTS.md") || strings.Contains(s, "Manager.loop") || strings.Contains(s, "ShellExecuteW") {
			t.Fatalf("internal dev note leaked into parsed changelog: %q", s)
		}
	}
}

func TestReplaceDownloadURLUpdatesAndResumes(t *testing.T) {
	payload := bytes.Repeat([]byte(" VivaZiplineData "), 512) // 8192 bytes
	oldSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer oldSrv.Close()

	modTime := time.Unix(1700000000, 0)
	newSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "sample.bin", modTime, bytes.NewReader(payload))
	}))
	defer newSrv.Close()

	dir := t.TempDir()
	mgr := NewManager(dir)
	defer mgr.Shutdown()

	partDir := filepath.Join(dir, "partial")
	if err := os.MkdirAll(partDir, 0o755); err != nil {
		t.Fatal(err)
	}

	dl := mgr.AddWithConns(AddReq{
		URL:  oldSrv.URL + "/expired/sample.bin",
		Name: "sample.bin",
		Dir:  partDir,
	}, 1)

	mgr.mu.Lock()
	d := mgr.byID[dl.ID]
	d.Size = int64(len(payload))
	d.done = 1024
	d.Resumable = true
	d.Segments = []*Segment{{Start: 0, End: int64(len(payload) - 1), Pos: 1024}}
	d.Status = StError
	d.Error = "HTTP 403 Forbidden"
	partPath := d.partPath()
	destPath := d.path()
	mgr.mu.Unlock()

	if err := os.WriteFile(partPath, payload[:1024], 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := mgr.ReplaceDownloadURL(ctx, dl.ID, newSrv.URL+"/fresh/sample.bin"); err != nil {
		t.Fatalf("ReplaceDownloadURL failed: %v", err)
	}
	if got := mgr.DownloadURL(dl.ID); got != newSrv.URL+"/fresh/sample.bin" {
		t.Fatalf("DownloadURL = %q, want refreshed URL", got)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		snap := mgr.Snapshot(nil)
		if len(snap.Downloads) == 1 && snap.Downloads[0].Status == StCompleted {
			gotBytes, err := os.ReadFile(destPath)
			if err != nil {
				t.Fatalf("read completed file: %v", err)
			}
			if !bytes.Equal(gotBytes, payload) {
				t.Fatalf("completed file content mismatch (%d vs %d bytes)", len(gotBytes), len(payload))
			}
			return
		}
		time.Sleep(40 * time.Millisecond)
	}
	snap := mgr.Snapshot(nil)
	t.Fatalf("download did not complete after ReplaceDownloadURL: %+v", snap.Downloads)
}

func TestPendingBringToFrontReplaysAfterSetUIHooks(t *testing.T) {
	SetUIHooks(UIHooks{})
	t.Cleanup(func() { SetUIHooks(UIHooks{}) })

	dir := t.TempDir()
	mgr := NewManager(dir)
	defer mgr.Shutdown()

	torPath := filepath.Join(dir, "sample.torrent")
	torData := []byte("d8:announce25:http://127.0.0.1/announce4:infod6:lengthi1024e4:name10:sample.bin12:piece lengthi16384e6:pieces20:12345678901234567890ee")
	if err := os.WriteFile(torPath, torData, 0o600); err != nil {
		t.Fatal(err)
	}

	req, err := ParseCLI([]string{torPath}, true)
	if err != nil {
		t.Fatalf("ParseCLI: %v", err)
	}
	if _, err := mgr.ApplyCLI(req); err != nil {
		t.Fatalf("ApplyCLI: %v", err)
	}
	time.Sleep(30 * time.Millisecond)

	shown := make(chan struct{}, 2)
	SetUIHooks(UIHooks{
		BringToFront: func() {
			shown <- struct{}{}
		},
	})
	select {
	case <-shown:
	case <-time.After(2 * time.Second):
		t.Fatal("expected buffered BringToFront hook to replay when SetUIHooks installs")
	}
	if prompts := mgr.TakePrompts(); len(prompts) != 1 || !strings.HasPrefix(prompts[0].URL, "torrent:") {
		t.Fatalf("expected queued torrent prompt, got %+v", prompts)
	}
}
