//go:build !windows

package uiapp

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
)

func openURLSafe(raw string) error {
	return app.OpenURL(raw)
}

func openFolderSafe(dir string) error {
	clean := filepath.Clean(strings.TrimSpace(dir))
	if clean == "" || clean == "." {
		return fmt.Errorf("empty directory path")
	}
	if abs, err := filepath.Abs(clean); err == nil {
		clean = abs
	}
	if testing.Testing() {
		return nil
	}
	if runtime.GOOS == "darwin" {
		return exec.Command("open", clean).Start()
	}
	return exec.Command("xdg-open", clean).Start()
}
