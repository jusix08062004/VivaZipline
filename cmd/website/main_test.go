package main

import (
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
)

func TestWebsiteBootstrapsHeadlessAndSwitchesLanguageAndTheme(t *testing.T) {
	m := NewSiteModel()
	var canvas ui.Canvas
	driver, err := app.NewDriver(NewSiteConfig(m), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	checkLabel := func(substr string) bool {
		for _, lbl := range driver.Snapshot().Labels {
			if strings.Contains(lbl.Value, substr) {
				return true
			}
		}
		return false
	}

	if !checkLabel("VivaZipline") || !checkLabel("Native multi-threaded download manager") {
		t.Fatalf("expected English hero and brand in website snapshot")
	}

	m.lang = "ru"
	m.setTheme("nord")
	m.addDemoItem()
	if err := driver.Advance(200 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}

	if !checkLabel("Нативный многопоточный менеджер загрузок") {
		t.Fatalf("expected Russian hero copy after language switch")
	}
	if !m.hasRunningDemo() {
		t.Fatalf("expected simulated demo downloads to be active")
	}

	// Verify mobile responsive viewport renders cleanly too.
	if err := driver.Resize(412, 860); err != nil {
		t.Fatal(err)
	}
	if !checkLabel("VivaZipline") {
		t.Fatalf("expected header title on narrow viewport")
	}
}
