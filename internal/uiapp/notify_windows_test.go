//go:build windows

package uiapp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsToastAssetsAndShortcutCOM(t *testing.T) {
	dir := t.TempDir()
	appPNG, appICO, donePNG, err := ensureToastAssets(dir)
	if err != nil {
		t.Fatalf("ensureToastAssets: %v", err)
	}
	for _, p := range []string{appPNG, appICO, donePNG} {
		st, err := os.Stat(p)
		if err != nil || st.Size() == 0 {
			t.Fatalf("expected non-empty toast asset %s (err=%v)", p, err)
		}
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	lnkPath := filepath.Join(dir, windowsShortcutName)
	if err := ensureWindowsStartMenuShortcut(lnkPath, exe, appICO, windowsAppUserModelID, windowsAppDisplayName); err != nil {
		t.Fatalf("ensureWindowsStartMenuShortcut: %v", err)
	}
	st, err := os.Stat(lnkPath)
	if err != nil || st.Size() < 128 {
		t.Fatalf("expected valid .lnk shortcut at %s (err=%v)", lnkPath, err)
	}
}
