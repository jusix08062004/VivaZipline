package core

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMobileCoreLifecycleAndDownload(t *testing.T) {
	Shutdown()
	t.Cleanup(Shutdown)

	payload := []byte("vivazipline-android-engine-payload-0123456789abcdefghijklmnopqrstuvwxyz")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Disposition", `attachment; filename="android-test.bin"`)
		http.ServeContent(w, r, "android-test.bin", time.Now(), bytes.NewReader(payload))
	}))
	defer srv.Close()

	dataDir := filepath.Join(t.TempDir(), "data")
	dlDir := filepath.Join(t.TempDir(), "downloads")
	if err := Init(dataDir, dlDir); err != nil {
		t.Fatalf("Init: %v", err)
	}

	// Probe URL
	var probe ProbePayload
	if err := json.Unmarshal([]byte(ProbeJSON(srv.URL+"/android-test.bin")), &probe); err != nil {
		t.Fatal(err)
	}
	if probe.Error != "" || probe.Name != "android-test.bin" || probe.Size != int64(len(payload)) {
		t.Fatalf("unexpected probe payload: %+v", probe)
	}

	// Update settings
	setRes := UpdateSettingsJSON(`{"conns":4,"maxActive":3,"speedLimitOn":false,"speedLimitKB":2048,"theme":"ocean","lang":"en","autoCheck":true}`)
	var sr AddResult
	if err := json.Unmarshal([]byte(setRes), &sr); err != nil || !sr.OK {
		t.Fatalf("UpdateSettingsJSON failed: %s", setRes)
	}

	var st MobileSettings
	if err := json.Unmarshal([]byte(SettingsJSON()), &st); err != nil {
		t.Fatal(err)
	}
	if st.Conns != 4 || st.Theme != "ocean" || st.Lang != "en" || st.DownloadDir != dlDir {
		t.Fatalf("unexpected settings after update: %+v", st)
	}

	// Add & complete download
	reqBytes, _ := json.Marshal(AddRequest{
		URL:   srv.URL + "/android-test.bin",
		Name:  "android-test.bin",
		Dir:   dlDir,
		Conns: 4,
		Start: true,
	})
	var addRes AddResult
	if err := json.Unmarshal([]byte(AddDownloadJSON(string(reqBytes))), &addRes); err != nil || !addRes.OK || addRes.ID == "" {
		t.Fatalf("AddDownloadJSON failed: %+v", addRes)
	}

	deadline := time.Now().Add(8 * time.Second)
	var completed bool
	for time.Now().Before(deadline) {
		var snap SnapshotPayload
		if err := json.Unmarshal([]byte(SnapshotJSON()), &snap); err != nil {
			t.Fatal(err)
		}
		if len(snap.Downloads) == 1 && snap.Downloads[0].Status == "completed" {
			completed = true
			if snap.Downloads[0].ProgressPct != 100 {
				t.Fatalf("expected ProgressPct=100, got %.1f", snap.Downloads[0].ProgressPct)
			}
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if !completed {
		t.Fatalf("download did not complete in time; snapshot=%s", SnapshotJSON())
	}

	var detail DetailPayload
	if err := json.Unmarshal([]byte(DetailJSON(addRes.ID)), &detail); err != nil || !detail.OK || detail.Item == nil {
		t.Fatalf("DetailJSON failed: %+v", detail)
	}

	gotBytes, err := os.ReadFile(filepath.Join(dlDir, "android-test.bin"))
	if err != nil || string(gotBytes) != string(payload) {
		t.Fatalf("downloaded file mismatch: err=%v len=%d", err, len(gotBytes))
	}

	Delete(addRes.ID, true)
	var after SnapshotPayload
	_ = json.Unmarshal([]byte(SnapshotJSON()), &after)
	if len(after.Downloads) != 0 {
		t.Fatalf("expected 0 downloads after Delete, got %d", len(after.Downloads))
	}

	// Browser header forwarding (Cookie + User-Agent + Referer)
	hdrSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "sid=secret123" || r.Header.Get("Referer") != "https://browser.example/" {
			http.Error(w, "missing browser headers", http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte("browser-cookie-ok"))
	}))
	defer hdrSrv.Close()

	hdrReq, _ := json.Marshal(AddRequest{
		URL:     hdrSrv.URL + "/cookie.bin",
		Name:    "cookie.bin",
		Dir:     dlDir,
		Conns:   1,
		Start:   true,
		Headers: map[string]string{"Cookie": "sid=secret123", "Referer": "https://browser.example/", "User-Agent": "VivaBrowser/1.0"},
	})
	var hAdd AddResult
	if err := json.Unmarshal([]byte(AddDownloadJSON(string(hdrReq))), &hAdd); err != nil || !hAdd.OK {
		t.Fatalf("AddDownloadJSON with browser headers failed: %+v", hAdd)
	}
	hDeadline := time.Now().Add(6 * time.Second)
	hDone := false
	for time.Now().Before(hDeadline) {
		var s SnapshotPayload
		_ = json.Unmarshal([]byte(SnapshotJSON()), &s)
		if len(s.Downloads) == 1 && s.Downloads[0].Status == "completed" {
			hDone = true
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !hDone {
		t.Fatalf("browser-header download did not complete; snap=%s", SnapshotJSON())
	}
}

func TestMobileCoreTorrentProbeAndOptions(t *testing.T) {
	Shutdown()
	t.Cleanup(Shutdown)

	dataDir := filepath.Join(t.TempDir(), "data")
	dlDir := filepath.Join(t.TempDir(), "downloads")
	if err := Init(dataDir, dlDir); err != nil {
		t.Fatalf("Init: %v", err)
	}

	multiPath := filepath.Join(t.TempDir(), "bundle.torrent")
	multiData := []byte("d8:announce25:http://127.0.0.1/announce4:infod5:filesld6:lengthi4096e4:pathl9:movie.mkveed6:lengthi512e4:pathl10:readme.txteee4:name6:Bundle12:piece lengthi16384e6:pieces20:12345678901234567890ee")
	if err := os.WriteFile(multiPath, multiData, 0o600); err != nil {
		t.Fatal(err)
	}

	var probe struct {
		Hash      string `json:"Hash"`
		Name      string `json:"Name"`
		FileCount int    `json:"FileCount"`
		Trackers  int    `json:"Trackers"`
		Error     string `json:"Error"`
	}
	if err := json.Unmarshal([]byte(ProbeTorrentFileJSON(multiPath)), &probe); err != nil {
		t.Fatal(err)
	}
	if probe.Error != "" || probe.Name != "Bundle" || probe.FileCount != 2 || probe.Hash == "" {
		t.Fatalf("unexpected torrent probe: %+v", probe)
	}

	addReq, _ := json.Marshal(AddRequest{
		TorrentPath: multiPath,
		Dir:         dlDir,
		Start:       false,
		Select:      []int{0},
		Seq:         true,
		Ends:        true,
	})
	var addRes AddResult
	if err := json.Unmarshal([]byte(AddDownloadJSON(string(addReq))), &addRes); err != nil || !addRes.OK {
		t.Fatalf("AddDownloadJSON torrent failed: %+v", addRes)
	}

	var detail DetailPayload
	if err := json.Unmarshal([]byte(DetailJSON(addRes.ID)), &detail); err != nil || !detail.OK || detail.Item == nil || detail.Item.Torrent == nil {
		t.Fatalf("DetailJSON missing torrent payload: %+v", detail)
	}
	if !detail.Item.Torrent.Seq || !detail.Item.Torrent.Ends || len(detail.Item.Torrent.Files) != 2 {
		t.Fatalf("unexpected torrent detail: %+v", detail.Item.Torrent)
	}

	optRes := SetTorrentOptionsJSON(addRes.ID, `{"select":[0,1],"seq":false}`)
	var optOut AddResult
	if err := json.Unmarshal([]byte(optRes), &optOut); err != nil || !optOut.OK {
		t.Fatalf("SetTorrentOptionsJSON failed: %s", optRes)
	}
	var detail2 DetailPayload
	if err := json.Unmarshal([]byte(DetailJSON(addRes.ID)), &detail2); err != nil || detail2.Item == nil || detail2.Item.Torrent == nil {
		t.Fatalf("DetailJSON after SetTorrentOptionsJSON failed: %+v", detail2)
	}
	if detail2.Item.Torrent.Seq || detail2.Item.Torrent.Files[1].Skip {
		t.Fatalf("expected Seq=false and Files[1].Skip=false after SetTorrentOptionsJSON, got %+v", detail2.Item.Torrent)
	}

	setRes := UpdateSettingsJSON(`{"torMaxPeers":75,"torUpKB":256,"torStopRatio":1.75,"torNoDHT":true}`)
	var sr AddResult
	if err := json.Unmarshal([]byte(setRes), &sr); err != nil || !sr.OK {
		t.Fatalf("UpdateSettingsJSON torrent fields failed: %s", setRes)
	}
	var st MobileSettings
	if err := json.Unmarshal([]byte(SettingsJSON()), &st); err != nil {
		t.Fatal(err)
	}
	if st.TorMaxPeers != 75 || st.TorUpKB != 256 || !st.TorNoDHT {
		t.Fatalf("unexpected persisted torrent mobile settings: %+v", st.TorMaxPeers)
	}

	qrRaw := EncodeQRJSON("magnet:?xt=urn:btih:0123456789ABCDEF0123456789ABCDEF01234567")
	var qrOut struct {
		OK   bool     `json:"ok"`
		Size int      `json:"size"`
		Rows []string `json:"rows"`
	}
	if err := json.Unmarshal([]byte(qrRaw), &qrOut); err != nil || !qrOut.OK || qrOut.Size <= 0 || len(qrOut.Rows) != qrOut.Size {
		t.Fatalf("EncodeQRJSON failed: %s", qrRaw)
	}

	sRes := UpdateSettingsJSON(`{"categoryFolders":true,"unpackOn":true}`)
	var sOut AddResult
	if err := json.Unmarshal([]byte(sRes), &sOut); err != nil || !sOut.OK {
		t.Fatalf("UpdateSettingsJSON category/unpack failed: %s", sRes)
	}
	var st2 MobileSettings
	if err := json.Unmarshal([]byte(SettingsJSON()), &st2); err != nil {
		t.Fatal(err)
	}
	if !st2.CategoryFolders || !st2.UnpackOn {
		t.Fatalf("expected categoryFolders=true and unpackOn=true, got %+v", st2)
	}

	if n := ClearHistory(false); n < 1 {
		t.Fatalf("expected ClearHistory(false) >= 1, got %d", n)
	}
}
