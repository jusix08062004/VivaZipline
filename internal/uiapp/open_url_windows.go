//go:build windows

package uiapp

import (
	"net/url"
	"os/exec"
	"strings"
	"syscall"
	"testing"

	"github.com/vivaui/viva/app"
)

func openURLSafe(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return app.OpenURL(raw)
	}
	if testing.Testing() {
		return app.OpenURL(raw)
	}
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", raw)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd.Start()
}

func openFolderSafe(dir string) error {
	if testing.Testing() {
		return app.OpenPath(dir)
	}
	cmd := exec.Command("explorer", dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Start()
}
