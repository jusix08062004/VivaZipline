package bridge

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"

	"vivazipline/internal/engine"
)

type nmManifest struct {
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Path              string   `json:"path"`
	Type              string   `json:"type"`
	AllowedOrigins    []string `json:"allowed_origins,omitempty"`
	AllowedExtensions []string `json:"allowed_extensions,omitempty"`
}

func nmManifestJSON(exe string, firefox bool) []byte {
	m := nmManifest{Name: nmHostName, Description: "VivaZipline Download Manager (browser extension link)", Path: exe, Type: "stdio"}
	if firefox {
		m.AllowedExtensions = []string{firefoxExtID}
	} else {
		for _, id := range chromeExtIDs {
			m.AllowedOrigins = append(m.AllowedOrigins, "chrome-extension://"+id+"/")
		}
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	return append(b, '\n')
}

func writeIfChanged(p string, b []byte) error {
	if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, b) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}

// RegisterNativeHost registers this executable as the browser native-messaging host.
func RegisterNativeHost(dataDir string) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	for _, err := range registerNativeHostFor(exe, dataDir) {
		engine.Logf("native messaging: %v", err)
	}
}
