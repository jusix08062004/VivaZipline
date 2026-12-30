package ui

import (
	vivaui "github.com/vivaui/viva/ui"
)

func paintLangFlagBadge(code string) {
	theme := vivaui.PageTheme()
	ic, ok := FlagIcons[code]
	vivaui.Row().
		Size(24, 18).
		Radius(3).
		Border(1, theme.Border.WithAlpha(0.85)).
		Clip().
		Shrink(0).
		Center().
		Children(func() {
			if ok && ic.HasContent() {
				vivaui.Icon(ic).Size(24, 18)
			}
		})
}
