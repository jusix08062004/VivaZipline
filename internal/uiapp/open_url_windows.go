//go:build windows

package uiapp

import (
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/vivaui/viva/app"

	"vivazipline/internal/engine"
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
	return engine.OpenPath(raw)
}

func openFolderSafe(dir string) error {
	clean := filepath.Clean(strings.TrimSpace(dir))
	if clean == "" || clean == "." {
		return fmt.Errorf("empty directory path")
	}
	if abs, err := filepath.Abs(clean); err == nil {
		clean = abs
	}
	winPath := filepath.FromSlash(clean)
	if testing.Testing() {
		return nil
	}
	// Do NOT pass HideWindow: true to explorer.exe, or Windows suppresses the new Explorer window.
	cmd := exec.Command("explorer.exe", winPath)
	if err := cmd.Start(); err == nil {
		go func() { _ = cmd.Wait() }()
		return nil
	}
	cmd = exec.Command("cmd.exe", "/c", "start", "", winPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
