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

	ui.Column(c).Grow(1).FillHeight().Pad(14).Gap(10).Children(func() {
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
				detBtn := ui.Button(c, t.Details).Icon(iconExternal).Outline().XSmall().Tooltip(shortcutLabel("I"))
				if hoverScaleIcon(c, detBtn, 0.14).Clicked() {
					m.DetailOpen = true
				}
			}
		})

		if len(m.FilteredRows) == 0 {
			ui.Column(c).Grow(1).FillWidth().Center().Gap(12).Children(func() {
				logoTileBg := theme.Muted
				if m.Dark {
					logoTileBg = gfx.RGBA(255, 255, 255, 0.94)
				}
				ui.Row(c).Size(68, 68).Radius(16).Background(logoTileBg).Center().Children(func() {
					ui.Image(c, UILogoBitmap()).Size(52, 52)
				})
				ui.Text(c, t.EmptyTitle).FontSize(16).Bold()
				ui.Paragraph(c, t.EmptySubtitle, 2).FontSize(12).Muted().TextCenter().MaxWidth(420)
				emptyAddBtn := ui.Button(c, t.AddLink).
					Icon(iconPlus).
					ButtonRecipe(softPrimaryButtonRecipe).
					Transition().
					PadX(22).
					PadY(10).
					Gap(8).
					Radius(8).
					Tooltip(shortcutLabel("N"))
				if hoverRotateIcon(c, emptyAddBtn, 90).Clicked() {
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
				id := m.SelectedID
				go m.Manager.OpenDownloadFile(id)
			}
		}
	})
}

func (m *Model) paintDownloadListRow(row ui.ListRow) {
	c := row.C
	t := m.T()
	theme := c.Theme()
	canvas := c.Canvas()
	r := m.FilteredRows[row.Index]
	selected := m.SelectedID == r.View.ID || row.Current()

	// Smoothly animate selection background/border and download progress fraction
	selT := float32(0)
	if selected {
		selT = 1
	}
	progT := r.Progress
	if canvas != nil {
		selT = canvas.Animate(row.ID, animSlotSelect, selT, motionSnap)
		if !r.Indet {
			progT = canvas.Animate(row.ID, animSlotProg, r.Progress, motionSmooth)
		}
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
					ui.Text(c, r.PctText).FontSize(10).Mono().Muted().Width(34).TextEnd()
				})

				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Text(c, r.SizeText).FontSize(11).Muted().Mono()
					ui.Text(c, "•").FontSize(11).Muted()
					ui.Text(c, r.SpeedText).FontSize(11).Mono().Color(theme.Foreground)
					ui.Text(c, "•").FontSize(11).Muted()
					ui.Text(c, "ETA "+r.ETAText).FontSize(11).Muted().Mono()
					ui.Text(c, "•").FontSize(11).Muted()
					ui.Text(c, r.ThreadText).FontSize(11).Muted().Ellipsis()
					ui.Spacer(c)
					if r.View.Error != "" {
						ui.Text(c, r.View.Error).FontSize(11).Color(theme.Danger).MaxWidth(220).Ellipsis()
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
		m.DetailOpen = true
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
			id := dl.ID
			go m.Manager.OpenDownloadFile(id)
		}
	}
	if menu.Item(t.CtxReveal).Icon(iconFolder).Clicked() && m.Manager != nil {
		id := dl.ID
		go m.Manager.RevealDownloadFile(id)
	}
	if menu.Item(t.CtxCopyURL).Icon(iconLink).Clicked() && m.Manager != nil {
		if u := m.Manager.DownloadURL(dl.ID); u != "" {
			c.After(func() {
				_ = copyClipboardText(u)
				m.ShowToast(t.CtxCopyURL)
			})
		}
	}
	if menu.Item(t.CtxOpenWindow).Icon(iconExternal).Clicked() {
		m.SelectedID = dl.ID
		c.After(func() {
			m.OpenInspectorWindow()
		})
	}
	menu.Separator()
	if menu.Item(t.Delete).Icon(iconTrash).Keys(0, "delete").Destructive().Clicked() {
		id := dl.ID
		c.After(func() {
			if m.SelectedID == id {
				m.DeleteSelected()
			} else if m.Manager != nil {
				go m.Manager.Remove([]string{id}, false)
			}
		})
	}
}
