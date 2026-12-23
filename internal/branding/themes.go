package branding

import (
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// ThemeInfo describes an available UI color theme.
type ThemeInfo struct {
	ID   string
	Dark bool
}

// SupportedThemes lists all built-in UI themes in display order.
var SupportedThemes = []ThemeInfo{
	{ID: "light", Dark: false},
	{ID: "dark", Dark: true},
	{ID: "ocean", Dark: false},
	{ID: "emerald", Dark: true},
	{ID: "sunset", Dark: true},
	{ID: "nord", Dark: true},
}

// NormalizeThemeID maps arbitrary theme strings onto one of SupportedThemes.
func NormalizeThemeID(id string) string {
	low := strings.ToLower(strings.TrimSpace(id))
	for _, th := range SupportedThemes {
		if th.ID == low {
			return th.ID
		}
	}
	return ""
}

// ThemeIndex returns the index of theme id in SupportedThemes (defaults to 0).
func ThemeIndex(id string) int {
	norm := NormalizeThemeID(id)
	for i, th := range SupportedThemes {
		if th.ID == norm {
			return i
		}
	}
	return 0
}

// ThemeIsDark reports whether a theme ID uses dark surfaces and dark-mode app icons.
func ThemeIsDark(id string) bool {
	norm := NormalizeThemeID(id)
	for _, th := range SupportedThemes {
		if th.ID == norm {
			return th.Dark
		}
	}
	return false
}

// ChromeSurfaceColor returns a subtle tinted surface color for the header and sidebar
// so they cleanly separate from the bright workspace on light themes while keeping dark themes cohesive.
func ChromeSurfaceColor(theme ui.Theme) gfx.Color {
	if theme.Background.Red > 0.5 && theme.Background.Green > 0.5 && theme.Background.Blue > 0.5 {
		return theme.Background.Mix(theme.Muted, 0.65)
	}
	return theme.Card
}

// BuildTheme builds the ui.Theme palette for a given theme ID.
func BuildTheme(id string) ui.Theme {
	switch NormalizeThemeID(id) {
	case "dark":
		th := gfx.DarkThemeBlue()
		th.Muted = gfx.RGB(38, 38, 42)
		th.Border = gfx.RGB(66, 66, 74)
		th.Hover = gfx.RGB(48, 48, 54)
		return th

	case "ocean":
		th := gfx.LightThemeBlue()
		th.Background = gfx.RGB(240, 246, 252)
		th.Foreground = gfx.RGB(15, 29, 46)
		th.Card = gfx.RGB(250, 253, 255)
		th.CardForeground = gfx.RGB(15, 29, 46)
		th.CardElevated = gfx.RGB(255, 255, 255)
		th.Popover = gfx.RGB(250, 253, 255)
		th.PopoverForeground = gfx.RGB(15, 29, 46)
		th.Muted = gfx.RGB(224, 236, 248)
		th.MutedForeground = gfx.RGB(71, 95, 122)
		th.Border = gfx.RGB(162, 196, 230)
		th.Hover = gfx.RGB(218, 233, 248)
		th.Input = gfx.RGB(255, 255, 255)
		th.Primary = gfx.RGB(2, 132, 199)
		th.PrimaryForeground = gfx.RGB(255, 255, 255)
		th.Selection = gfx.RGBA(2, 132, 199, 0.22)
		th.SelectionForeground = gfx.RGB(15, 29, 46)
		th.Secondary = gfx.RGB(219, 234, 254)
		th.SecondaryForeground = gfx.RGB(12, 74, 110)
		th.Accent = gfx.RGB(224, 242, 254)
		th.AccentForeground = gfx.RGB(7, 89, 133)
		th.Ring = gfx.RGB(14, 165, 233)
		th.Chart[0] = gfx.RGB(2, 132, 199)
		return th

	case "emerald":
		th := gfx.DarkThemeBlue()
		th.Background = gfx.RGB(10, 20, 17)
		th.Foreground = gfx.RGB(232, 247, 240)
		th.Card = gfx.RGB(16, 30, 25)
		th.CardForeground = gfx.RGB(232, 247, 240)
		th.CardElevated = gfx.RGB(22, 41, 34)
		th.Popover = gfx.RGB(16, 32, 26)
		th.PopoverForeground = gfx.RGB(232, 247, 240)
		th.Muted = gfx.RGB(24, 46, 38)
		th.MutedForeground = gfx.RGB(148, 184, 169)
		th.Border = gfx.RGB(52, 92, 77)
		th.Hover = gfx.RGB(28, 52, 43)
		th.Input = gfx.RGB(14, 27, 22)
		th.Primary = gfx.RGB(16, 185, 129)
		th.PrimaryForeground = gfx.RGB(5, 28, 20)
		th.Selection = gfx.RGBA(16, 185, 129, 0.28)
		th.SelectionForeground = gfx.RGB(240, 253, 248)
		th.Secondary = gfx.RGB(24, 52, 41)
		th.SecondaryForeground = gfx.RGB(167, 243, 208)
		th.Accent = gfx.RGB(24, 52, 41)
		th.AccentForeground = gfx.RGB(167, 243, 208)
		th.Ring = gfx.RGB(52, 211, 153)
		th.Success = gfx.RGB(52, 211, 153)
		th.Chart[0] = gfx.RGB(16, 185, 129)
		return th

	case "sunset":
		th := gfx.DarkThemeBlue()
		th.Background = gfx.RGB(22, 16, 26)
		th.Foreground = gfx.RGB(248, 240, 244)
		th.Card = gfx.RGB(32, 24, 38)
		th.CardForeground = gfx.RGB(248, 240, 244)
		th.CardElevated = gfx.RGB(44, 32, 51)
		th.Popover = gfx.RGB(34, 25, 40)
		th.PopoverForeground = gfx.RGB(248, 240, 244)
		th.Muted = gfx.RGB(48, 35, 56)
		th.MutedForeground = gfx.RGB(190, 165, 188)
		th.Border = gfx.RGB(98, 70, 114)
		th.Hover = gfx.RGB(56, 40, 66)
		th.Input = gfx.RGB(27, 20, 32)
		th.Primary = gfx.RGB(249, 115, 22)
		th.PrimaryForeground = gfx.RGB(255, 250, 245)
		th.Selection = gfx.RGBA(249, 115, 22, 0.28)
		th.SelectionForeground = gfx.RGB(255, 247, 237)
		th.Secondary = gfx.RGB(58, 38, 54)
		th.SecondaryForeground = gfx.RGB(254, 215, 170)
		th.Accent = gfx.RGB(58, 38, 54)
		th.AccentForeground = gfx.RGB(254, 215, 170)
		th.Ring = gfx.RGB(251, 146, 60)
		th.Chart[0] = gfx.RGB(249, 115, 22)
		return th

	case "nord":
		th := gfx.DarkThemeBlue()
		th.Background = gfx.RGB(46, 52, 64)
		th.Foreground = gfx.RGB(236, 239, 244)
		th.Card = gfx.RGB(59, 66, 82)
		th.CardForeground = gfx.RGB(236, 239, 244)
		th.CardElevated = gfx.RGB(67, 76, 94)
		th.Popover = gfx.RGB(59, 66, 82)
		th.PopoverForeground = gfx.RGB(236, 239, 244)
		th.Muted = gfx.RGB(67, 76, 94)
		th.MutedForeground = gfx.RGB(203, 212, 225)
		th.Border = gfx.RGB(96, 108, 134)
		th.Hover = gfx.RGB(72, 82, 102)
		th.Input = gfx.RGB(52, 59, 73)
		th.Primary = gfx.RGB(136, 192, 208)
		th.PrimaryForeground = gfx.RGB(28, 34, 44)
		th.Selection = gfx.RGBA(136, 192, 208, 0.30)
		th.SelectionForeground = gfx.RGB(236, 239, 244)
		th.Secondary = gfx.RGB(76, 86, 106)
		th.SecondaryForeground = gfx.RGB(229, 233, 240)
		th.Accent = gfx.RGB(76, 86, 106)
		th.AccentForeground = gfx.RGB(229, 233, 240)
		th.Ring = gfx.RGB(143, 188, 187)
		th.Success = gfx.RGB(163, 190, 140)
		th.Danger = gfx.RGB(191, 97, 106)
		th.Warning = gfx.RGB(235, 203, 139)
		th.Chart[0] = gfx.RGB(136, 192, 208)
		return th

	default:
		th := gfx.LightThemeBlue()
		th.Border = gfx.RGB(203, 213, 225)
		th.Hover = gfx.RGB(241, 245, 249)
		return th
	}
}
