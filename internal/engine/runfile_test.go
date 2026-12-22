package engine

import (
	"path/filepath"
	"testing"
)

func TestAppDataDirUsesVivaZiplineName(t *testing.T) {
	cfgRoot := t.TempDir()
	t.Setenv("AppData", cfgRoot)
	t.Setenv("XDG_CONFIG_HOME", cfgRoot)
	t.Setenv("HOME", cfgRoot)

	if got := AppDataDir(); filepath.Base(got) != "VivaZipline" {
		t.Fatalf("expected AppDataDir() basename to be VivaZipline, got %q", got)
	}
}
