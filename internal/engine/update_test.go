package engine

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCheckUpdateGitHubAndSHA256SumsFallback(t *testing.T) {
	payload := []byte("mock-vivazipline-installer-binary")
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	const assetName = "vivazipline-0.5.0-test.zip"

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/jusix08062004/VivaZipline/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":   "v0.5.0",
				"html_url":   srv.URL + "/releases/tag/v0.5.0",
				"body":       "## What's Changed\n* Auto-update support added by @jusix08062004 in https://github.com/jusix08062004/VivaZipline/pull/1\n- Faster engine\n",
				"draft":      false,
				"prerelease": false,
				"assets": []map[string]any{
					{
						"name":                 assetName,
						"browser_download_url": srv.URL + "/download/v0.5.0/" + assetName,
						"size":                 len(payload),
					},
					{
						"name":                 "SHA256SUMS.txt",
						"browser_download_url": srv.URL + "/download/v0.5.0/SHA256SUMS.txt",
						"size":                 80,
					},
				},
			})
		case "/download/v0.5.0/SHA256SUMS.txt":
			_, _ = w.Write([]byte(hexSum + "  " + assetName + "\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	origAPI, origFrom, origPage := updateAPI, updateFrom, updatePage
	origAssets := updateAssetsFor
	origVer := appVersion
	t.Cleanup(func() {
		updateAPI, updateFrom, updatePage = origAPI, origFrom, origPage
		updateAssetsFor = origAssets
		SetAppVersion(origVer)
	})

	updateAPI = srv.URL + "/repos/jusix08062004/VivaZipline/releases/latest"
	updateFrom = srv.URL + "/download/"
	updatePage = srv.URL + "/releases/"
	SetAppVersion("0.4.0")
	updateAssetsFor = func(ver string) []assetCandidate {
		return []assetCandidate{{name: "vivazipline-" + ver + "-test.zip", kind: "zip-exe", install: true}}
	}

	m := NewManager(t.TempDir())
	t.Cleanup(func() { m.Shutdown() })

	uv := m.CheckUpdate(context.Background())
	if uv.Error != "" {
		t.Fatalf("unexpected error: %s", uv.Error)
	}
	if uv.Version != "0.5.0" {
		t.Fatalf("expected Version=0.5.0, got %q", uv.Version)
	}
	if uv.Asset != assetName {
		t.Fatalf("expected Asset=%q, got %q", assetName, uv.Asset)
	}
	if !uv.Install {
		t.Fatal("expected Install=true via SHA256SUMS.txt fallback")
	}
	if uv.digest != "sha256:"+hexSum {
		t.Fatalf("expected digest=%q, got %q", "sha256:"+hexSum, uv.digest)
	}
	if len(uv.Notes) != 2 || uv.Notes[0] != "Auto-update support added" || uv.Notes[1] != "Faster engine" {
		t.Fatalf("unexpected parsed notes: %#v", uv.Notes)
	}
}

func TestInstallUpdateVerifiesSHA256AndRefusesMismatch(t *testing.T) {
	goodPayload := []byte("valid-update-archive-bytes")
	badPayload := []byte("tampered-update-archive-bytes")
	goodSum := sha256.Sum256(goodPayload)
	goodHex := hex.EncodeToString(goodSum[:])

	var serveBad atomic.Bool
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v0.6.0",
				"html_url": srv.URL + "/releases/tag/v0.6.0",
				"assets": []map[string]any{
					{
						"name":                 "pkg.exe",
						"browser_download_url": srv.URL + "/dl/v0.6.0/pkg.exe",
						"size":                 len(goodPayload),
						"digest":               "sha256:" + goodHex,
					},
				},
			})
		case "/dl/v0.6.0/pkg.exe":
			if serveBad.Load() {
				_, _ = w.Write(badPayload)
				return
			}
			_, _ = w.Write(goodPayload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	origAPI, origFrom, origPage := updateAPI, updateFrom, updatePage
	origAssets := updateAssetsFor
	origRunner := runInstaller
	origVer := appVersion
	t.Cleanup(func() {
		updateAPI, updateFrom, updatePage = origAPI, origFrom, origPage
		updateAssetsFor = origAssets
		runInstaller = origRunner
		SetAppVersion(origVer)
	})

	updateAPI = srv.URL + "/latest"
	updateFrom = srv.URL + "/dl/"
	updatePage = srv.URL + "/releases/"
	SetAppVersion("0.4.0")
	updateAssetsFor = func(string) []assetCandidate {
		return []assetCandidate{{name: "pkg.exe", kind: "nsis", install: true}}
	}

	var installedPath atomic.Value
	var quitCalled atomic.Bool
	doneCh := make(chan struct{}, 1)
	runInstaller = func(v UpdateView, artifactPath string, onStep func(string), quit func()) error {
		onStep("verifying installer")
		installedPath.Store(artifactPath)
		quit()
		quitCalled.Store(true)
		select {
		case doneCh <- struct{}{}:
		default:
		}
		return nil
	}

	m := NewManager(t.TempDir())
	t.Cleanup(func() { m.Shutdown() })

	uv := m.CheckUpdate(context.Background())
	if !uv.Install {
		t.Fatal("expected Install=true")
	}

	// 1. Mismatch must fail and delete bad download without invoking runInstaller.
	serveBad.Store(true)
	if err := m.InstallUpdate(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		st := m.UpdateStateSnapshot()
		if st != nil && st.State == "failed" {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	st := m.UpdateStateSnapshot()
	if st == nil || st.State != "failed" || !strings.Contains(st.Error, "SHA-256") {
		t.Fatalf("expected SHA-256 verification failure, got %+v", st)
	}
	if quitCalled.Load() {
		t.Fatal("quit must not be called on checksum failure")
	}

	// 2. Valid download must verify SHA-256, clear MOTW, invoke runInstaller and quit.
	serveBad.Store(false)
	if err := m.InstallUpdate(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-doneCh:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for valid update installer hook")
	}
	if !quitCalled.Load() {
		t.Fatal("expected quit callback to run")
	}
	gotFile, _ := installedPath.Load().(string)
	if gotFile == "" {
		t.Fatal("expected artifact path passed to installer")
	}
	raw, err := os.ReadFile(gotFile)
	if err != nil || string(raw) != string(goodPayload) {
		t.Fatalf("downloaded file mismatch: err=%v len=%d", err, len(raw))
	}
}

func TestStageWindowsPortableZip(t *testing.T) {
	tmp := t.TempDir()
	zipPath := filepath.Join(tmp, "portable.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("nested/vivazipline.exe")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("MZ-dummy-exe"))
	_ = zw.Close()
	_ = f.Close()

	staging, err := stageWindowsPortableZip(zipPath)
	if err != nil {
		t.Fatalf("stageWindowsPortableZip failed: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(staging) })

	exe, _ := os.Executable()
	stagedExe := filepath.Join(staging, filepath.Base(exe))
	got, err := os.ReadFile(stagedExe)
	if err != nil {
		t.Fatalf("expected staged executable at %s: %v", stagedExe, err)
	}
	if string(got) != "MZ-dummy-exe" {
		t.Fatalf("unexpected staged executable contents: %q", string(got))
	}
}
