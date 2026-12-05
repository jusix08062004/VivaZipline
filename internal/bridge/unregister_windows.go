//go:build windows

package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"vivazipline/internal/engine"
)

// UnregisterCopy undoes OS associations and native-messaging registrations for this executable.
func UnregisterCopy() {
	if cmd := engine.AssocCommand(); cmd != "" {
		if engine.RegGetString(`Software\Classes\magnet\shell\open\command`, "") == cmd {
			engine.RegDeleteTree(`Software\Classes\magnet`)
		}
		if engine.RegGetString(`Software\Classes\`+engine.AssocProgID+`\shell\open\command`, "") == cmd {
			_ = engine.SetTorrentAssociation(false)
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	unregisterNativeHostFor(exe, engine.AppDataDir())
}

func unregisterNativeHostFor(exe, dataDir string) {
	chromium, firefox := filepath.Join(dataDir, "nmhost", nmHostName+".json"), filepath.Join(dataDir, "nmhost", "firefox", nmHostName+".json")
	b, err := os.ReadFile(chromium)
	if err != nil {
		return
	}
	var m nmManifest
	if json.Unmarshal(b, &m) != nil || !strings.EqualFold(filepath.Clean(m.Path), filepath.Clean(exe)) {
		return
	}
	for _, r := range nmRegKeys {
		key := r.vendor + `\NativeMessagingHosts\` + nmHostName
		if v := engine.RegGetString(key, ""); strings.EqualFold(v, chromium) || strings.EqualFold(v, firefox) {
			engine.RegDeleteTree(key)
		}
	}
	os.Remove(chromium)
	os.Remove(firefox)
}
