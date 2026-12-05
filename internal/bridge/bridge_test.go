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
