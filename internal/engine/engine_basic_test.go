package engine

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSegmentedDownloadAndMetrics(t *testing.T) {
	payload := bytes.Repeat([]byte("VivaZipline-Data-Block-"), 16384) // ~368 KB
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "test.bin", time.Unix(1700000000, 0), bytes.NewReader(payload))
	}))
	defer srv.Close()

	dir := t.TempDir()
	mgr := NewManager(dir)
	defer mgr.Shutdown()

	d := mgr.AddWithConns(AddReq{
		URL:   srv.URL + "/test.bin",
		Name:  "test.bin",
		Dir:   dir,
		Start: true,
	}, 4)

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		snap := mgr.Snapshot(map[string]bool{d.ID: true})
		RecordSpeedSamples(snap)
		if len(snap.Downloads) == 1 && snap.Downloads[0].Status == StCompleted {
			break
		}
		time.Sleep(40 * time.Millisecond)
	}

	snap := mgr.Snapshot(map[string]bool{d.ID: true})
	if len(snap.Downloads) != 1 || snap.Downloads[0].Status != StCompleted {
		t.Fatalf("download did not complete, status=%v err=%v", snap.Downloads[0].Status, snap.Downloads[0].Error)
	}
	got, err := os.ReadFile(filepath.Join(dir, "test.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("downloaded bytes mismatch: got %d bytes, want %d", len(got), len(payload))
	}
	if _, err := os.Stat(filepath.Join(dir, "test.bin") + ":Zone.Identifier"); !os.IsNotExist(err) {
		t.Fatalf("expected no :Zone.Identifier stream on downloaded file, got err=%v", err)
	}
	if logs := ConnLogs(d.ID); len(logs) == 0 {
		t.Fatal("expected connection log entries to be recorded")
	}

	pr := mgr.ProbeURL(context.Background(), srv.URL+"/test.bin", "", nil)
	if pr.Error != "" || pr.Size != int64(len(payload)) {
		t.Fatalf("ProbeURL got err=%q size=%d, want size=%d", pr.Error, pr.Size, len(payload))
	}
}
