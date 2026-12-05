package uiapp

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func (m *Model) paintTitlebar(c ui.C) {
	t := m.T()
	theme := c.Theme()
	leading, trailing := c.TitlebarInsets()
	sel, ok := m.SelectedRow()
	hasActiveSel := ok && m.SelectedID != "" && len(m.FilteredRows) > 0
	canStart := hasActiveSel && sel.View.Status != "completed" && sel.View.Status != "downloading" && sel.View.Status != "connecting"
	canPause := hasActiveSel && (sel.View.Status == "downloading" || sel.View.Status == "connecting" || sel.View.Status == "queued")
	canDelete := hasActiveSel
	// Keep full button labels only when the inner titlebar has generous width
	// so controls never crowd or collide with the right-hand window buttons.
	wideToolbar := c.AtLeast(ui.Width(1160))

	ui.Row(c).
		Height(titlebarHeight).
		FillWidth().
		MovesWindow().
		Background(theme.Card).
		Items(ui.Center).
		Children(func() {
			// 1. Left/main application toolbar area (clipped with guaranteed clearance before window controls)
			ui.Row(c).
				Grow(1).
				FillHeight().
				Clip().
				PadSides(0, 4, 0, leading+10).
				Gap(6).
				Items(ui.Center).
				Children(func() {
					// Brand logo badge + title (opens About modal on click; never shrinks)
					logoBg := gfx.Color{}
					if m.Dark {
						logoBg = gfx.RGBA(255, 255, 255, 0.94)
					}
					brand := ui.Row(c).
						Gap(7).
						PadX(5).
						PadY(3).
						Radius(theme.Metrics.RadiusControl).
						Items(ui.Center).
						Shrink(0).
						Transition().
						Hover(ui.Look{}.Background(theme.Hover)).
						Pressed(ui.Look{}.Background(theme.Muted)).
						Focus(ui.Look{}.Ring(2, theme.Ring)).
						HitWith(ui.ID(c), "VivaZipline", gfx.HitOptions{Cursor: gfx.PointerCursorHand}).
						Tooltip(t.AboutTitle)
					brand.Children(func() {
						ui.Row(c).Size(24, 24).Radius(6).Background(logoBg).Center().Children(func() {
							ui.Image(c, UILogoBitmap()).Size(20, 20)
						})
						ui.Text(c, "VivaZipline").FontSize(13).Bold().Color(theme.Foreground).Shrink(0)
					})
					if brand.Clicked() {
						m.AboutOpen = true
					}

					ui.Divider(c).MarginX(2)

					// Action toolbar (focus-grouped for crisp keyboard arrow traversal, never shrinks)
					ui.Row(c).FocusGroup(ui.FocusHorizontal).Gap(4).Items(ui.Center).Shrink(0).Children(func() {
						addBtn := ui.Button(c, t.AddLink).
							Icon(iconPlus).
							ButtonRecipe(softPrimaryButtonRecipe).
							Transition().
							PadX(12).
							PadY(5).
							Gap(6).
							Radius(7).
							Tooltip(shortcutLabel("N"))
						if hoverRotateIcon(c, addBtn, 90).Clicked() {
							m.OpenAddModal("", "", "")
						}

						startBtn := applyActionButtonState(ui.Button(c, t.Start).Icon(iconPlay).Outline().Small(), t.Start, !canStart)
						if !wideToolbar {
							startBtn.IconOnly().Tooltip(t.Start + shortcutHint("P"))
						} else if canStart {
							startBtn.Tooltip(shortcutLabel("P"))
						}
						if hoverScaleIcon(c, startBtn, 0.14).Clicked() && canStart && m.Manager != nil {
							id := m.SelectedID
							go m.Manager.Start([]string{id})
						}

						pauseBtn := applyActionButtonState(ui.Button(c, t.Pause).Icon(iconPause).Outline().Small(), t.Pause, !canPause)
						if !wideToolbar {
							pauseBtn.IconOnly().Tooltip(t.Pause + shortcutHint("P"))
						} else if canPause {
							pauseBtn.Tooltip(shortcutLabel("P"))
						}
						if hoverScaleIcon(c, pauseBtn, 0.14).Clicked() && canPause && m.Manager != nil {
							id := m.SelectedID
							go m.Manager.Pause([]string{id})
						}

						delBtn := applyActionButtonState(ui.Button(c, t.Delete).Icon(iconTrash).DestructiveOutline().Small(), t.Delete, !canDelete)
						if !wideToolbar {
							delBtn.IconOnly().Tooltip(t.Delete + " (Del)")
						} else if canDelete {
							delBtn.Tooltip("Del")
						}
						if hoverScaleIcon(c, delBtn, 0.14).Clicked() && canDelete {
							m.DeleteSelected()
						}
					})

					ui.Spacer(c)

					// Search field with clear action & Cmd/Ctrl+F focus
					searchField := ui.TextField(c, &m.SearchQuery, t.SearchLabel, t.SearchPlaceholder).
						Icon(iconSearch).
						Tooltip(t.SearchLabel + shortcutHint("F")).
						MinWidth(84).
						MaxWidth(210).
						Grow(1)
					if m.FocusSearch {
						searchField.RequestFocus()
						m.FocusSearch = false
					}
					if m.SearchQuery != "" {
						searchField.Action(iconCross, t.CtxCloseMenu)
						if searchField.ActionClicked() {
							m.SearchQuery = ""
							m.ApplyFilter()
						}
					}
					if m.SearchQuery != m.lastQuery {
						m.ApplyFilter()
					}

					// Language selector (all 24 languages)
					if ui.Select(c, &m.LangIdx, langIndices, langDisplayLabel).
						Small().
						Width(104).
						ListMaxHeight(340).
						Shrink(0).
						Label(t.SettingsLanguage).
						Changed() {
						m.SetLanguage(SupportedLanguages[m.LangIdx].Code)
					}

					// Light/Dark theme switch button (strictly separated from window buttons)
					themeIcon := iconMoon
					themeLabel := t.ThemeDark
					if m.Dark {
						themeIcon = iconSun
						themeLabel = t.ThemeLight
					}
					themeBtn := ui.Button(c, themeLabel).
						Icon(themeIcon).
						Ghost().
						Small().
						Shrink(0)
					if !wideToolbar {
						themeBtn.IconOnly().Tooltip(themeLabel + shortcutHint("T"))
					} else {
						themeBtn.Tooltip(shortcutLabel("T"))
					}
					if hoverRotateIcon(c, themeBtn, 25).Clicked() {
						m.ToggleTheme()
					}
				})

			// 2. Clear margin + vertical separator + 3. Dedicated fixed-width right container (3 × 46px = 138px on Windows)
			// keeping interface controls cleanly separated and aligned horizontally with ("—", "□", "×").
			if trailing > 0 {
				ui.Divider(c).Height(22).MarginX(8)
				btnW := trailing / 3
				ui.Row(c).
					Width(trailing).
					FillHeight().
					Shrink(0).
					Items(ui.Center).
					Children(func() {
						for range 3 {
							ui.Row(c).Width(btnW).FillHeight().Shrink(0).Center()
						}
					})
			}
		})
	ui.Divider(c)
}
