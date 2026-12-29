package ui

import (
	"github.com/vivaui/viva/gfx"
	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/popconfirm"
)

func (m *Model) paintTitlebar() {
	t := m.T()
	theme := vivaui.PageTheme()
	leading, trailing := vivaui.TitlebarInsets()
	sel, ok := m.SelectedRow()
	hasActiveSel := ok && m.SelectedID != "" && len(m.FilteredRows) > 0
	canStart := hasActiveSel && sel.View.Status != "completed" && sel.View.Status != "downloading" && sel.View.Status != "connecting"
	canPause := hasActiveSel && (sel.View.Status == "downloading" || sel.View.Status == "connecting" || sel.View.Status == "queued")
	canDelete := hasActiveSel
	hasDownloads := len(m.FilteredRows) > 0
	// Keep full button labels only when the inner titlebar has generous width
	// so controls never crowd or collide with the right-hand window buttons.
	wideToolbar := vivaui.AtLeast(vivaui.Width(1280))

	vivaui.Row().
		Height(titlebarHeight).
		FillWidth().
		MovesWindow().
		Background(chromeSurfaceColor(*theme)).
		Items(vivaui.Center).
		Children(func() {
			// 1. Left/main application toolbar area: Left actions | Centered Search | Right GitHub & Theme
			vivaui.Row().
				Grow(1).
				FillHeight().
				Clip().
				PadSides(0, 4, 0, leading+10).
				Gap(8).
				Items(vivaui.Center).
				Children(func() {
					// Left group: Brand + Add + selection actions
					vivaui.Row().Gap(8).Items(vivaui.Center).Shrink(0).Children(func() {
						brand := vivaui.Row().
							Gap(8).
							PadX(6).
							PadY(4).
							Radius(theme.Metrics.RadiusControl).
							Items(vivaui.Center).
							Shrink(0).
							Transition().
							Hover(vivaui.Look{}.Background(theme.Hover)).
							Pressed(vivaui.Look{}.Background(theme.Muted)).
							Focus(vivaui.Look{}.Ring(2, theme.Ring)).
							HitWith(vivaui.ID(), "VivaZipline", gfx.HitOptions{Cursor: gfx.PointerCursorHand}).
							Tooltip(t.AboutTitle)
						brand.Children(func() {
							vivaui.Image(m.AppIconBitmap()).Size(24, 24).Radius(6)
							vivaui.Text("VivaZipline").FontSize(13).Bold().Color(theme.Foreground).Shrink(0)
						})
						if brand.Clicked() {
							m.OpenAboutModal()
						}

						vivaui.Divider().Height(20).MarginX(2)

						// Action toolbar (focus-grouped for crisp keyboard arrow traversal, never shrinks)
						vivaui.Row().FocusGroup(vivaui.FocusHorizontal).Gap(5).Items(vivaui.Center).Shrink(0).Children(func() {
							addBtn := vivaui.Button(t.AddLink).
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
								vivaui.Divider().Height(20).MarginX(4)

								startBtn := applyActionButtonState(vivaui.Button(t.Start).Icon(iconPlay).Outline().Small(), t.Start, !canStart)
								if !wideToolbar {
									startBtn.IconOnly().Tooltip(t.Start + shortcutHint("P"))
								} else if canStart {
									startBtn.Tooltip(t.Start + shortcutHint("P"))
								}
								if hoverScaleIcon(startBtn, 0.14).Clicked() && canStart && m.Manager != nil {
									id := m.SelectedID
									go m.Manager.Start([]string{id})
								}

								pauseBtn := applyActionButtonState(vivaui.Button(t.Pause).Icon(iconPause).Outline().Small(), t.Pause, !canPause)
								if !wideToolbar {
									pauseBtn.IconOnly().Tooltip(t.Pause + shortcutHint("P"))
								} else if canPause {
									pauseBtn.Tooltip(t.Pause + shortcutHint("P"))
								}
								if hoverScaleIcon(pauseBtn, 0.14).Clicked() && canPause && m.Manager != nil {
									id := m.SelectedID
									go m.Manager.Pause([]string{id})
								}

								delBtn := applyActionButtonState(vivaui.Button(t.Delete).Icon(iconTrash).DangerOutline().Small(), t.Delete, !canDelete)
								if !wideToolbar {
									delBtn.IconOnly().Tooltip(t.Delete + " (Del)")
								} else if canDelete {
									delBtn.Tooltip(t.Delete + " (Del)")
								}
								if hoverScaleIcon(delBtn, 0.14).Clicked() && canDelete {
									if m.DeletePop != nil {
										m.DeletePop.Open()
									} else {
										m.DeleteSelected()
									}
								}
								if m.DeletePop != nil {
									m.DeletePop.View(delBtn, popconfirm.Spec{
										Title:       t.PopconfirmDeleteTitle,
										Description: t.PopconfirmDeleteDesc,
										OkLabel:     t.PopconfirmConfirm,
										CancelLabel: t.Cancel,
										Danger:      true,
									})
									if m.DeletePop.Confirmed() {
										m.DeleteSelected()
									}
								}
							}
						})
					})

					// Center group: Search field centered cleanly between Left and Right action groups
					vivaui.Row().Grow(1).FillHeight().Center().PadX(8).Clip().Children(func() {
						searchField := vivaui.TextField(&m.SearchQuery, t.SearchLabel, t.SearchPlaceholder).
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
						} else {
							searchField.Action(iconCommand, t.CmdPaletteTitle)
							if searchField.ActionClicked() {
								vivaui.After(func() { m.OpenPalette() })
							}
						}
						if m.SearchQuery != m.lastQuery {
							m.ApplyFilter()
						}
					})

					// Right group: GitHub repository link + Light/Dark theme toggle
					vivaui.Row().Gap(8).Items(vivaui.Center).Shrink(0).Children(func() {
						ghBtn := vivaui.Button("GitHub").
							Icon(iconGitHub).
							Outline().
							Small().
							IconOnly().
							Width(32).
							Height(30).
							Shrink(0).
							Tooltip("GitHub — VivaZipline")
						if hoverScaleIcon(ghBtn, 0.12).Clicked() {
							vivaui.After(func() { m.openExternalURL(repoURL) })
						}

						themeIcon := iconMoon
						themeLabel := t.ThemeDark
						if m.Dark {
							themeIcon = iconSun
							themeLabel = t.ThemeLight
						}
						themeBtn := vivaui.Button(themeLabel).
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
				vivaui.Divider().Height(22).MarginX(8)
				btnW := trailing / 3
				vivaui.Row().
					Width(trailing).
					FillHeight().
					Shrink(0).
					Items(vivaui.Center).
					Children(func() {
						for range 3 {
							vivaui.Row().Width(btnW).FillHeight().Shrink(0).Center()
						}
					})
			}
		})
	vivaui.Divider()
}
