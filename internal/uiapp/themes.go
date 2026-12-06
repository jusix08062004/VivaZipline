package uiapp

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"vivazipline/internal/branding"
)

// ThemeInfo describes an available UI color theme.
type ThemeInfo = branding.ThemeInfo

// SupportedThemes lists all built-in UI themes in display order.
var SupportedThemes = branding.SupportedThemes

// NormalizeThemeID maps arbitrary theme strings onto one of SupportedThemes.
func NormalizeThemeID(id string) string { return branding.NormalizeThemeID(id) }

// ThemeIndex returns the index of theme id in SupportedThemes (defaults to 0).
func ThemeIndex(id string) int { return branding.ThemeIndex(id) }

// ThemeIsDark reports whether a theme ID uses dark surfaces and dark-mode app icons.
func ThemeIsDark(id string) bool { return branding.ThemeIsDark(id) }

func chromeSurfaceColor(theme ui.Theme) gfx.Color {
	return branding.ChromeSurfaceColor(theme)
}

// BuildTheme builds the ui.Theme palette for a given theme ID.
func BuildTheme(id string) ui.Theme { return branding.BuildTheme(id) }
