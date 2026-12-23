package main

import (
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"

	"vivazipline/internal/uiapp"
)

func TestMainWindowBootstrapsHeadless(t *testing.T) {
	m := uiapp.NewModel(nil, nil)
	m.SetLanguage("ru")
	var canvas gfx.Canvas
	driver, err := app.NewDriver(uiapp.NewMainConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	foundTitle := false
	foundAdd := false
	for _, lbl := range driver.Snapshot().Labels {
		if strings.Contains(lbl.Value, "VivaZipline") {
			foundTitle = true
		}
		if strings.Contains(lbl.Value, "Добавить ссылку") {
			foundAdd = true
		}
	}
	if !foundTitle || !foundAdd {
		t.Fatalf("expected title and Add button in snapshot; got foundTitle=%v foundAdd=%v", foundTitle, foundAdd)
	}
}
