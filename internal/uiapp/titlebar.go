package uiapp

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func (m *Model) paintTitlebar() {
	t := m.T()
	theme := ui.PageTheme()
	leading, trailing := ui.TitlebarInsets()
	sel, ok := m.SelectedRow()
	hasActiveSel := ok && m.SelectedID != "" && len(m.FilteredRows) > 0
	canStart := hasActiveSel && sel.View.Status != "completed" && sel.View.Status != "downloading" && sel.View.Status != "connecting"
	canPause := hasActiveSel && (sel.View.Status == "downloading" || sel.View.Status == "connecting" || sel.View.Status == "queued")
	canDelete := hasActiveSel
	hasDownloads := len(m.FilteredRows) > 0
	// Keep full button labels only when the inner titlebar has generous width
	// so controls never crowd or collide with the right-hand window buttons.
	wideToolbar := ui.AtLeast(ui.Width(1280))

	ui.Row().
		Height(titlebarHeight).
		FillWidth().
		MovesWindow().
		Background(chromeSurfaceColor(*theme)).
		Items(ui.Center).
		Children(func() {
			// 1. Left/main application toolbar area: Left actions | Centered Search | Right GitHub & Theme
			ui.Row().
				Grow(1).
				FillHeight().
				Clip().
				PadSides(0, 4, 0, leading+10).
				Gap(8).
				Items(ui.Center).
				Children(func() {
					// Left group: Brand + Add + selection actions
					ui.Row().Gap(8).Items(ui.Center).Shrink(0).Children(func() {
						brand := ui.Row().
							Gap(8).
							PadX(6).
							PadY(4).
							Radius(theme.Metrics.RadiusControl).
							Items(ui.Center).
							Shrink(0).
							Transition().
							Hover(ui.Look{}.Background(theme.Hover)).
							Pressed(ui.Look{}.Background(theme.Muted)).
							Focus(ui.Look{}.Ring(2, theme.Ring)).
							HitWith(ui.ID(), "VivaZipline", gfx.HitOptions{Cursor: gfx.PointerCursorHand}).
							Tooltip(t.AboutTitle)
						brand.Children(func() {
							ui.Image(m.AppIconBitmap()).Size(24, 24).Radius(6)
							ui.Text("VivaZipline").FontSize(13).Bold().Color(theme.Foreground).Shrink(0)
						})
						if brand.Clicked() {
							m.AboutOpen = true
						}

						ui.Divider().Height(20).MarginX(2)

						// Action toolbar (focus-grouped for crisp keyboard arrow traversal, never shrinks)
						ui.Row().FocusGroup(ui.FocusHorizontal).Gap(5).Items(ui.Center).Shrink(0).Children(func() {
							addBtn := ui.Button(t.AddLink).
								Icon(iconPlus).
								ButtonRecipe(softPrimaryButtonRecipe).
								Transition().
								PadX(12).
								PadY(5).
								Gap(6).
								Radius(7).
								Tooltip(t.AddLink + shortcutHint("N"))
							if hoverScaleIcon(addBtn, 0.12).Clicked() {
								m.OpenAddModal("", "", "")
							}

							if hasDownloads {
								ui.Divider().Height(20).MarginX(4)

								startBtn := applyActionButtonState(ui.Button(t.Start).Icon(iconPlay).Outline().Small(), t.Start, !canStart)
								if !wideToolbar {
									startBtn.IconOnly().Tooltip(t.Start + shortcutHint("P"))
								} else if canStart {
									startBtn.Tooltip(t.Start + shortcutHint("P"))
								}
								if hoverScaleIcon(startBtn, 0.14).Clicked() && canStart && m.Manager != nil {
									id := m.SelectedID
									go m.Manager.Start([]string{id})
								}

								pauseBtn := applyActionButtonState(ui.Button(t.Pause).Icon(iconPause).Outline().Small(), t.Pause, !canPause)
								if !wideToolbar {
									pauseBtn.IconOnly().Tooltip(t.Pause + shortcutHint("P"))
								} else if canPause {
									pauseBtn.Tooltip(t.Pause + shortcutHint("P"))
								}
								if hoverScaleIcon(pauseBtn, 0.14).Clicked() && canPause && m.Manager != nil {
									id := m.SelectedID
									go m.Manager.Pause([]string{id})
								}

								delBtn := applyActionButtonState(ui.Button(t.Delete).Icon(iconTrash).DangerOutline().Small(), t.Delete, !canDelete)
								if !wideToolbar {
									delBtn.IconOnly().Tooltip(t.Delete + " (Del)")
								} else if canDelete {
									delBtn.Tooltip(t.Delete + " (Del)")
								}
								if hoverScaleIcon(delBtn, 0.14).Clicked() && canDelete {
									m.DeleteSelected()
								}
							}
						})
					})

					// Center group: Search field centered cleanly between Left and Right action groups
					ui.Row().Grow(1).FillHeight().Center().PadX(8).Clip().Children(func() {
						searchField := ui.TextField(&m.SearchQuery, t.SearchLabel, t.SearchPlaceholder).
							Icon(iconSearch).
							Tooltip(t.SearchLabel + shortcutHint("F")).
							MinWidth(120).
							MaxWidth(420).
							FillWidth()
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
					})

					// Right group: GitHub repository link + Light/Dark theme toggle
					ui.Row().Gap(8).Items(ui.Center).Shrink(0).Children(func() {
						ghBtn := ui.Button("GitHub").
							Icon(iconGitHub).
							Outline().
							Small().
							IconOnly().
							Width(32).
							Height(30).
							Shrink(0).
							Tooltip("GitHub — VivaZipline")
						if hoverScaleIcon(ghBtn, 0.12).Clicked() {
							ui.After(func() { m.openExternalURL(repoURL) })
						}

						themeIcon := iconMoon
						themeLabel := t.ThemeDark
						if m.Dark {
							themeIcon = iconSun
							themeLabel = t.ThemeLight
						}
						themeBtn := ui.Button(themeLabel).
							Icon(themeIcon).
							Outline().
							Small().
							IconOnly().
							Width(32).
							Height(30).
							Shrink(0).
							Tooltip(themeLabel + " (Alt+T)")
						if hoverScaleIcon(themeBtn, 0.12).Clicked() {
							m.ToggleTheme()
						}
					})
				})

			// 2. Clear margin + vertical separator + 3. Dedicated fixed-width right container (3 × 46px = 138px on Windows)
			// keeping interface controls cleanly separated and aligned horizontally with ("—", "□", "×").
			if trailing > 0 {
				ui.Divider().Height(22).MarginX(8)
				btnW := trailing / 3
				ui.Row().
					Width(trailing).
					FillHeight().
					Shrink(0).
					Items(ui.Center).
					Children(func() {
						for range 3 {
							ui.Row().Width(btnW).FillHeight().Shrink(0).Center()
						}
					})
			}
		})
	ui.Divider()
}
