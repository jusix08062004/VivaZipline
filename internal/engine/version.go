package engine

import "strings"

// appVersion is VivaZipline's running version (Zero-based SemVer 0.Y.Z).
// A release build can also override it via -ldflags "-X vivazipline/internal/engine.appVersion=...".
var appVersion = "0.4.15"

// SetAppVersion updates both internal version fields when non-empty.
func SetAppVersion(v string) {
	v = strings.TrimSpace(strings.TrimPrefix(v, "v"))
	if v != "" {
		appVersion = v
		AppVersion = v
	}
}
