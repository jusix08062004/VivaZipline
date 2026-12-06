package bridge

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"vivazipline/internal/engine"
)

func TestExtensionBridgePingAndCheck(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	srv := NewServer(mgr, 17890, nil)
	h := srv.Handler()

	// Unpaired ping returns app identity and pair=true
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/ext/ping", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("ping status = %d, want 200", rec.Code)
	}
	if rec.Header().Get("X-Zipline-Version") == "" {
		t.Fatal("missing X-Zipline-Version header")
	}

	// Authenticated request with X-Token + nonce returns valid HMAC proof
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/api/ext/ping", nil)
	nonce := "0123456789abcdef0123456789abcdef"
	req2.Header.Set("X-Token", srv.Token())
	req2.Header.Set("X-Zipline-Nonce", nonce)
	h.ServeHTTP(rec2, req2)
	if got, want := rec2.Header().Get("X-Zipline-Proof"), engine.LinkProof(srv.Token(), nonce); got != want {
		t.Fatalf("X-Zipline-Proof mismatch: got %q want %q", got, want)
	}

	// Authenticated settings update via /api/ext/settings
	body, _ := json.Marshal(map[string]any{"takeover": true, "minKB": 512})
	rec3 := httptest.NewRecorder()
	sreq := httptest.NewRequest(http.MethodPost, "/api/ext/settings", bytes.NewReader(body))
	sreq.Header.Set("X-Token", srv.Token())
	sreq.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec3, sreq)
	if rec3.Code != http.StatusOK {
		t.Fatalf("/api/ext/settings status = %d, want 200", rec3.Code)
	}
	if !mgr.SettingsSnapshot().Browser.Takeover {
		t.Fatal("expected Browser.Takeover to be updated via extension bridge")
	}

	raw := nmManifestJSON(`C:\Program Files\VivaZipline\vivazipline.exe`, true)
	var doc nmManifest
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("invalid nmManifestJSON: %v", err)
	}
	if doc.Name != "app.vivazipline.host" || len(doc.AllowedExtensions) != 1 || doc.AllowedExtensions[0] != "vivazipline@vivazipline.dev" {
		t.Fatalf("unexpected firefox native host manifest: %+v", doc)
	}
}

func TestExtensionRootCORSProbeAndPairingFlow(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	srv := NewServer(mgr, 17890, nil)
	h := srv.Handler()

	// 1. HEAD / with browser extension Origin MUST return CORS headers so link.js listening() succeeds.
	origin := "chrome-extension://abcdefghijklmnopabcdefghijklmnop"
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodHead, "/", nil)
	req.Header.Set("Origin", origin)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("HEAD / status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origin {
		t.Fatalf("HEAD / Access-Control-Allow-Origin = %q, want %q", got, origin)
	}
	if rec.Header().Get("X-Zipline-Version") == "" {
		t.Fatal("HEAD / missing X-Zipline-Version")
	}

	// 2. /api/ext/pair queues a UI pair prompt and AnswerPairing resolves it to allowed with credentials.
	pairBody, _ := json.Marshal(map[string]any{"browser": "Google Chrome", "version": "0.1.3"})
	prec := httptest.NewRecorder()
	preq := httptest.NewRequest(http.MethodPost, "/api/ext/pair", bytes.NewReader(pairBody))
	preq.Header.Set("Origin", origin)
	preq.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(prec, preq)
	if prec.Code != http.StatusOK {
		t.Fatalf("/api/ext/pair status = %d, want 200", prec.Code)
	}
	var ask struct {
		ID    string `json:"id"`
		State string `json:"state"`
	}
	if err := json.Unmarshal(prec.Body.Bytes(), &ask); err != nil || ask.ID == "" || ask.State != "pending" {
		t.Fatalf("unexpected /api/ext/pair response: %s (%v)", prec.Body.String(), err)
	}

	prompts := mgr.TakePrompts()
	if len(prompts) != 1 || prompts[0].Kind != "pair" || prompts[0].JobID != ask.ID {
		t.Fatalf("expected queued pair prompt for %s, got %+v", ask.ID, prompts)
	}

	srv.AnswerPairing(ask.ID, true)

	pollBody, _ := json.Marshal(map[string]any{"id": ask.ID})
	prec2 := httptest.NewRecorder()
	preq2 := httptest.NewRequest(http.MethodPost, "/api/ext/pair", bytes.NewReader(pollBody))
	preq2.Header.Set("Origin", origin)
	preq2.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(prec2, preq2)
	var poll struct {
		State string `json:"state"`
		Pair  string `json:"pair"`
		Key   string `json:"key"`
	}
	if err := json.Unmarshal(prec2.Body.Bytes(), &poll); err != nil {
		t.Fatal(err)
	}
	if poll.State != "allowed" || poll.Pair == "" || poll.Key == "" {
		t.Fatalf("expected allowed pair credentials, got %+v", poll)
	}
}

func TestExtensionAutoStartPromptAndSettingsPersistence(t *testing.T) {
	dir := t.TempDir()
	mgr := engine.NewManager(dir)
	defer mgr.Shutdown()

	srv := NewServer(mgr, 17890, nil)
	h := srv.Handler()

	// 1. Default Browser settings enable extension and autoStart.
	def := mgr.SettingsSnapshot().Browser
	if !def.IsEnabled() || !def.IsAutoStart() {
		t.Fatalf("expected default Browser enabled=true autoStart=true, got enabled=%v autoStart=%v", def.IsEnabled(), def.IsAutoStart())
	}

	// 2. /api/ext/add with autoStart=false asks the user by queuing a prompt instead of adding immediately.
	askBody, _ := json.Marshal(map[string]any{
		"url":       "http://127.0.0.1:1/ask-first.zip",
		"autoStart": false,
	})
	recAsk := httptest.NewRecorder()
	reqAsk := httptest.NewRequest(http.MethodPost, "/api/ext/add", bytes.NewReader(askBody))
	reqAsk.Header.Set("X-Token", srv.Token())
	reqAsk.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(recAsk, reqAsk)
	if recAsk.Code != http.StatusOK {
		t.Fatalf("/api/ext/add (autoStart=false) status = %d, want 200", recAsk.Code)
	}
	if ps := mgr.TakePrompts(); len(ps) != 1 || ps[0].URL != "http://127.0.0.1:1/ask-first.zip" {
		t.Fatalf("expected 1 queued prompt when autoStart=false, got %+v", ps)
	}
	if snap := mgr.Snapshot(nil); len(snap.Downloads) != 0 {
		t.Fatalf("expected 0 downloads queued directly when autoStart=false, got %d", len(snap.Downloads))
	}

	// 3. /api/ext/add with autoStart=true starts download directly without opening Add prompt.
	autoBody, _ := json.Marshal(map[string]any{
		"url":       "http://127.0.0.1:1/auto-start.zip",
		"name":      "auto-start.zip",
		"autoStart": true,
	})
	recAuto := httptest.NewRecorder()
	reqAuto := httptest.NewRequest(http.MethodPost, "/api/ext/add", bytes.NewReader(autoBody))
	reqAuto.Header.Set("X-Token", srv.Token())
	reqAuto.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(recAuto, reqAuto)
	if recAuto.Code != http.StatusOK {
		t.Fatalf("/api/ext/add (autoStart=true) status = %d, want 200", recAuto.Code)
	}
	if ps := mgr.TakePrompts(); len(ps) != 0 {
		t.Fatalf("expected 0 prompts when autoStart=true, got %+v", ps)
	}
	if snap := mgr.Snapshot(nil); len(snap.Downloads) != 1 || snap.Downloads[0].Name != "auto-start.zip" {
		t.Fatalf("expected 1 auto-started download item, got %+v", snap.Downloads)
	}

	// 4. Disabling extension & autoStart via /api/ext/settings persists across restart.
	setBody, _ := json.Marshal(map[string]any{
		"enabled":   false,
		"takeover":  false,
		"autoStart": false,
	})
	recSet := httptest.NewRecorder()
	reqSet := httptest.NewRequest(http.MethodPost, "/api/ext/settings", bytes.NewReader(setBody))
	reqSet.Header.Set("X-Token", srv.Token())
	reqSet.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(recSet, reqSet)
	if recSet.Code != http.StatusOK {
		t.Fatalf("/api/ext/settings status = %d, want 200", recSet.Code)
	}
	mgr.Shutdown()

	mgr2 := engine.NewManager(dir)
	defer mgr2.Shutdown()
	br2 := mgr2.SettingsSnapshot().Browser
	if br2.IsEnabled() || br2.Takeover || br2.IsAutoStart() {
		t.Fatalf("expected persisted enabled=false takeover=false autoStart=false, got enabled=%v takeover=%v autoStart=%v",
			br2.IsEnabled(), br2.Takeover, br2.IsAutoStart())
	}
}
