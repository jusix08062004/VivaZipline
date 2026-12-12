package uiapp

import (
	"fmt"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"vivazipline/internal/engine"
)

func (m *Model) paintDownloadWorkspace(c ui.C) {
	t := m.T()
	theme := c.Theme()

	ws := ui.Column(c).Grow(1).FillHeight().Pad(14).Gap(10).Hit(ui.ID(c), "Downloads Workspace")
	ws.Children(func() {
		// Summary bar
		ui.Row(c).FillWidth().Height(30).Gap(10).Items(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf(t.DownloadsCountFmt, len(m.FilteredRows))).FontSize(12).Bold()
			ui.Text(c, "•").FontSize(12).Muted()
			ui.Text(c, t.SpeedLabel+": "+m.TotalSpeedStr).FontSize(12).Mono().Color(theme.Primary)
			if m.Snap.SpeedLimitOn {
				ui.Text(c, fmt.Sprintf(t.LimitFmt, m.Snap.SpeedLimitKB)).
					FontSize(11).
					Color(theme.AccentForeground).
					Background(theme.Accent).
					Radius(6).
					PadX(8).
					PadY(2)
			}
			ui.Spacer(c)
			if m.SelectedID != "" && !m.DetailOpen {
				detBtn := ui.Button(c, t.CtxToggleDetails).Icon(iconExternal).Outline().XSmall().Tooltip(t.Details + shortcutHint("I"))
				if hoverScaleIcon(c, detBtn, 0.14).Clicked() {
					m.DetailOpen = true
				}
			}
		})

		if len(m.FilteredRows) == 0 {
			ui.Column(c).Grow(1).FillWidth().Center().Gap(12).Children(func() {
				ui.Image(c, m.AppIconBitmap()).Size(64, 64).Radius(14)
				ui.Text(c, t.EmptyTitle).FontSize(17).Bold().Color(theme.Foreground)
				ui.Paragraph(c, t.EmptySubtitle, 2).
					FontSize(13).
					Color(theme.Foreground.WithAlpha(0.78)).
					TextCenter().
					MaxWidth(560)
				emptyAddBtn := ui.Button(c, t.AddLink).
					Icon(iconPlus).
					ButtonRecipe(softPrimaryButtonRecipe).
					Transition().
					PadX(22).
					PadY(10).
					Gap(8).
					Radius(8).
					Tooltip(shortcutLabel("N"))
				if hoverScaleIcon(c, emptyAddBtn, 0.12).Clicked() {
					m.OpenAddModal("", "", "")
				}
			})
			return
		}

		// Built-in virtualized scrollable list with keyboard navigation & typeahead
		dlList := ui.List(c, &m.List, len(m.FilteredRows), m.paintDownloadListRow).
			Label(t.Categories).
			Scrollbars().
			Grow(1).
			FillWidth().
			Gap(6)
		if dlList.Shortcut(0, "delete") {
			c.After(func() {
				m.DeleteSelected()
			})
		}

		if m.List.Changed() {
			if idx := m.List.Selected(); idx >= 0 && idx < len(m.FilteredRows) {
				m.SelectedID = m.FilteredRows[idx].View.ID
				m.DetailOpen = true
			}
		}
		if idx, ok := m.List.Submitted(); ok && idx >= 0 && idx < len(m.FilteredRows) {
			m.SelectedID = m.FilteredRows[idx].View.ID
			m.DetailOpen = true
			if m.Manager != nil && m.FilteredRows[idx].View.Status == engine.StCompleted {
				m.openDownloadFileAsync(m.SelectedID)
			}
		}
	})

	ui.ContextMenu(c, ws, func(menu *ui.MenuItems) {
		m.fillWorkspaceMenuItems(c, menu)
	})
}

func (m *Model) openDownloadFileAsync(id string) {
	if m.Manager == nil || id == "" {
		return
	}
	go func() {
		if err := m.Manager.OpenDownloadFile(id); err != nil {
			m.Post(func() {
				m.ShowErrorToast(err.Error())
			})
		}
	}()
}

func (m *Model) paintDownloadListRow(row ui.ListRow) {
	c := row.C
	t := m.T()
	theme := c.Theme()
	canvas := c.Canvas()
	r := m.FilteredRows[row.Index]
	selected := m.SelectedID == r.View.ID || row.Current()

	// Smoothly animate selection background/border; keep progress fraction strictly 1:1 with real progress
	selT := float32(0)
	if selected {
		selT = 1
	}
	progT := min(max(r.Progress, 0), 1)
	if canvas != nil {
		selT = canvas.Animate(row.ID, animSlotSelect, selT, motionSnap)
	}

	bg := theme.Card.Mix(theme.Accent, selT*0.35)
	borderCol := theme.Border.Mix(theme.Primary, selT)

	row.Element.
		Height(dlRowHeight).
		Background(bg).
		Border(1, borderCol).
		Radius(theme.Metrics.RadiusSurface).
		PadX(12).
		PadY(8).
		Gap(12).
		Items(ui.Center).
		Transition().
		Hover(ui.Look{}.Background(theme.Hover).Border(theme.Primary.Mix(theme.Border, 0.5))).
		Pressed(ui.Look{}.Background(theme.Muted)).
		Focus(ui.Look{}.Ring(2, theme.Ring)).
		Glide(motionSmooth, gfx.Point{}).
		Children(func() {
			// File type tile
			tileBg := theme.Muted.Mix(theme.Primary, selT*0.16)
			ui.Row(c).
				Size(40, 40).
				Radius(9).
				Background(tileBg).
				Center().
				Children(func() {
					ui.Text(c, r.IconTag).FontSize(11).Bold().Mono().Color(theme.Primary)
				})

			// Name, status pill, animated progress bar, metadata
			ui.Column(c).Grow(1).Gap(5).Children(func() {
				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					name := r.View.Name
					if name == "" {
						name = r.View.URL
					}
					ui.Text(c, name).FontSize(13).Bold().Grow(1).Ellipsis()

					statusCol := theme.MutedForeground
					statusBg := theme.Muted
					switch r.View.Status {
					case engine.StDownloading, engine.StConnecting:
						statusCol = theme.PrimaryForeground
						statusBg = theme.Primary
					case engine.StCompleted:
						statusCol = theme.PrimaryForeground
						statusBg = theme.Success
					case engine.StError:
						statusCol = theme.DangerForeground
						statusBg = theme.Danger
					}
					ui.Text(c, r.StatusText).
						FontSize(10).
						Bold().
						Color(statusCol).
						Background(statusBg).
						Radius(6).
						PadX(7).
						PadY(2)
				})

				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					prog := ui.Progress(c, progT).Grow(1).Height(6)
					switch {
					case r.Indet:
						prog.Indeterminate()
					case r.View.Status == engine.StCompleted:
						prog.Status(ui.StatusSuccess)
					case r.View.Status == engine.StError:
						prog.Status(ui.StatusDanger)
					}
					ui.Text(c, r.PctText).
						FontSize(12).
						Mono().
						Bold().
						Color(theme.Foreground.WithAlpha(0.88)).
						Width(40).
						TextEnd()
				})

				metaCol := theme.Foreground.WithAlpha(0.80)
				dotCol := theme.Foreground.WithAlpha(0.55)
				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Text(c, r.SizeText).FontSize(12).Color(metaCol).Mono()
					ui.Text(c, "•").FontSize(12).Color(dotCol)
					ui.Text(c, r.SpeedText).FontSize(12).Mono().Color(theme.Foreground)
					ui.Text(c, "•").FontSize(12).Color(dotCol)
					ui.Text(c, t.ETALabel+" "+r.ETAText).FontSize(12).Color(metaCol).Mono()
					ui.Text(c, "•").FontSize(12).Color(dotCol)
					ui.Text(c, r.ThreadText).FontSize(12).Color(metaCol).Ellipsis()
					ui.Spacer(c)
					if r.View.Error != "" {
						ui.Text(c, r.View.Error).FontSize(12).Color(theme.Danger).MaxWidth(240).Ellipsis()
					}
				})
			})

			// Per-row action menu button
			menuOpen := ui.State[bool](c, "row-menu")
			menuBtn := ui.Button(c, t.Details).Icon(iconMore).Ghost().XSmall().IconOnly().Tooltip(t.Details)
			if menuBtn.Clicked() {
				m.SelectedID = r.View.ID
				*menuOpen = !*menuOpen
			}
			ui.Menu(c, menuBtn, menuOpen, func(menu *ui.MenuItems) {
				m.fillRowMenuItems(c, menu, r.View)
			})
		})

	ui.ContextMenu(c, row.Element, func(menu *ui.MenuItems) {
		m.SelectedID = r.View.ID
		m.fillRowMenuItems(c, menu, r.View)
	})
}

func (m *Model) fillRowMenuItems(c ui.C, menu *ui.MenuItems, dl engine.DLView) {
	t := m.T()
	isRun := dl.Status == engine.StDownloading || dl.Status == engine.StConnecting || dl.Status == engine.StQueued
	toggleLbl := t.CtxResume
	toggleIcon := iconPlay
	if isRun {
		toggleLbl = t.CtxPause
		toggleIcon = iconPause
	}

	if dl.Status != engine.StCompleted {
		if menu.Item(toggleLbl).Icon(toggleIcon).Keys(ui.Primary, "p").Clicked() && m.Manager != nil {
			id := dl.ID
			go func() {
				if isRun {
					m.Manager.Pause([]string{id})
				} else {
					m.Manager.Start([]string{id})
				}
			}()
		}
	}
	if dl.Status == engine.StCompleted {
		if menu.Item(t.CtxOpenFile).Icon(iconExternal).Clicked() && m.Manager != nil {
			m.openDownloadFileAsync(dl.ID)
		}
	}
	if menu.Item(t.CtxReveal).Icon(iconFolder).Clicked() && m.Manager != nil {
		id := dl.ID
		go m.Manager.RevealDownloadFile(id)
	}
	if menu.Item(t.CtxToggleDetails).Icon(iconInfo).Keys(ui.Primary, "i").Clicked() {
		c.After(func() {
			if m.SelectedID != dl.ID {
				m.SelectedID = dl.ID
				m.DetailOpen = true
			} else {
				m.DetailOpen = !m.DetailOpen
			}
		})
	}
	if menu.Item(t.CtxOpenWindow).Icon(iconExternal).Clicked() {
		m.SelectedID = dl.ID
		c.After(func() {
			m.OpenInspectorWindow()
		})
	}
	if menu.Item(t.CtxCopyURL).Icon(iconLink).Clicked() && m.Manager != nil {
		if u := m.Manager.DownloadURL(dl.ID); u != "" {
			c.After(func() {
				_ = copyClipboardText(u)
				m.ShowToast(t.CtxCopyURL)
			})
		}
	}
	if menu.Item(t.CtxRedownload).Icon(iconRefresh).Clicked() && m.Manager != nil {
		id := dl.ID
		go func() {
			m.Manager.Redownload([]string{id})
			m.Manager.Start([]string{id})
		}()
	}

	menu.Separator()

	if menu.Item(t.CtxDelete).Icon(iconTrash).Keys(0, "delete").Destructive().Clicked() {
		id := dl.ID
		c.After(func() {
			if m.SelectedID == id {
				m.DeleteSelected()
			} else if m.Manager != nil {
				go m.Manager.Remove([]string{id}, false)
			}
		})
	}
	if dl.Status == engine.StCompleted {
		if menu.Item(t.CtxDeleteFile).Icon(iconTrash).Destructive().Clicked() && m.Manager != nil {
			id := dl.ID
			c.After(func() {
				if m.SelectedID == id {
					m.SelectedID = ""
					m.DetailOpen = false
				}
				go m.Manager.Remove([]string{id}, true)
			})
		}
	}

	m.appendGlobalHistoryMenuItems(c, menu)
}

func (m *Model) fillWorkspaceMenuItems(c ui.C, menu *ui.MenuItems) {
	t := m.T()
	if menu.Item(t.AddLink).Icon(iconPlus).Keys(ui.Primary, "n").Clicked() {
		c.After(func() {
			m.OpenAddModal("", "", "")
		})
	}
	m.appendGlobalHistoryMenuItems(c, menu)
	menu.Separator()
	if menu.Item(t.Settings).Icon(iconSettings).Keys(ui.Primary, ",").Clicked() {
		c.After(func() {
			m.OpenSettingsModal(0)
		})
	}
}

func (m *Model) appendGlobalHistoryMenuItems(c ui.C, menu *ui.MenuItems) {
	t := m.T()
	running := 0
	resumable := 0
	if m.Manager != nil {
		running = len(m.Manager.AllRunningIDs())
		resumable = len(m.Manager.AllResumableIDs())
	}
	menu.Separator()
	if menu.Item(t.CtxResumeAll).Icon(iconPlay).Disabled(resumable == 0 || m.Manager == nil).Clicked() {
		go m.Manager.ResumeAll()
	}
	if menu.Item(t.CtxPauseAll).Icon(iconPause).Disabled(running == 0 || m.Manager == nil).Clicked() {
		go m.Manager.PauseAll()
	}
	menu.Separator()
	if menu.Item(t.CtxClearCompleted).Icon(iconCheckCircle).Disabled(m.Counts[CatCompleted] == 0 || m.Manager == nil).Clicked() {
		c.After(func() {
			if m.Manager != nil {
				n := m.Manager.ClearCompleted()
				if m.SelectedID != "" {
					if _, ok := m.SelectedRow(); !ok {
						m.SelectedID = ""
						m.DetailOpen = false
					}
				}
				if n > 0 {
					m.ShowToast(fmt.Sprintf("%s (%d)", t.CtxClearCompleted, n))
				}
			}
		})
	}
	if menu.Item(t.CtxClearHistory).Icon(iconTrash).Disabled(m.Counts[CatAll] == 0 || m.Manager == nil).Destructive().Clicked() {
		c.After(func() {
			m.ClearWithFiles = false
			m.ClearConfirmOpen = true
		})
	}
}

func (m *Model) paintClearHistoryModal(c ui.C) {
	if !m.ClearConfirmOpen {
		return
	}
	t := m.T()
	theme := c.Theme()

	ui.Modal(c, &m.ClearConfirmOpen, t.ClearHistoryTitle, ui.ModalSpec{
		Width: 440,
	}, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Paragraph(c, t.ClearHistoryDesc, 3).FontSize(13).Color(theme.Foreground).FillWidth()
			ui.Checkbox(c, &m.ClearWithFiles, t.ClearHistoryWithFiles)
		})
	}, func() {
		if ui.Button(c, t.Cancel).Outline().Clicked() {
			m.ClearConfirmOpen = false
		}
		if ui.Button(c, t.ClearHistoryConfirm).Icon(iconTrash).Destructive().Clicked() {
			withFiles := m.ClearWithFiles
			m.ClearConfirmOpen = false
			m.ClearWithFiles = false
			m.SelectedID = ""
			m.DetailOpen = false
			if m.Manager != nil {
				go m.Manager.ClearHistory(withFiles)
			}
		}
	})
}
