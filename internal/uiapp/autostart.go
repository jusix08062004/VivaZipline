package uiapp

import (
	"errors"

	"github.com/vivaui/viva/app"
)

const (
	autostartAppID   = "dev.vivazipline.app"
	autostartAppName = "VivaZipline"
)

var (
	applyAutostart = func(entry app.Autostart, enabled bool) error {
		return app.SetAutostart(entry, enabled)
	}
	queryAutostartEnabled = func(id string) (bool, error) {
		return app.AutostartEnabled(id)
	}
)

func autostartArgs(tray bool) []string {
	if tray {
		return []string{"--nowindow"}
	}
	return nil
}

// syncAutostart registers or removes the OS login entry for VivaZipline.
func syncAutostart(enabled, tray bool) error {
	entry := app.Autostart{
		ID:   autostartAppID,
		Name: autostartAppName,
		Args: autostartArgs(tray),
	}
	err := applyAutostart(entry, enabled)
	if errors.Is(err, app.ErrAutostartUnsupported) {
		return nil
	}
	return err
}

// EffectiveAutostart reports whether OS startup launch is currently enabled.
func (m *Model) EffectiveAutostart() bool {
	if m.Manager != nil {
		return m.Manager.SettingsSnapshot().Autostart
	}
	return m.Settings.Autostart
}

// ToggleAutostart flips the OS startup launch preference, updates the OS entry, and refreshes UI/tray.
func (m *Model) ToggleAutostart() error {
	tray := true
	next := !m.Settings.Autostart
	if m.Manager != nil {
		st := m.Manager.SettingsSnapshot()
		tray = st.Tray
		next = !st.Autostart
	}
	err := syncAutostart(next, tray)
	if err != nil {
		return err
	}
	m.Settings.Autostart = next
	if m.Manager != nil {
		m.Manager.SetAutostartPref(next)
	}
	m.syncTrayState(true)
	if m.Invalidator != nil {
		m.Invalidator.Invalidate()
	}
	return nil
}
