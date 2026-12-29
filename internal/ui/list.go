package ui

import (
	"fmt"

	"github.com/vivaui/viva/gfx"
	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/empty"

	"vivazipline/internal/engine"
)

func (m *Model) paintDownloadWorkspace() {
	t := m.T()
	theme := vivaui.PageTheme()

	ws := vivaui.Column().Grow(1).FillHeight().Pad(14).Gap(10).Hit(vivaui.ID(), "Downloads Workspace")
	ws.Children(func() {
		// Summary bar
		vivaui.Row().FillWidth().Height(30).Gap(10).Items(vivaui.Center).Children(func() {
			vivaui.Text(fmt.Sprintf(t.DownloadsCountFmt, len(m.FilteredRows))).FontSize(12).Bold()
			vivaui.Text("•").FontSize(12).Muted()
			vivaui.Text(t.SpeedLabel + ": " + m.TotalSpeedStr).FontSize(12).Mono().Color(theme.Primary)
			if m.Snap.SpeedLimitOn {
				vivaui.Text(fmt.Sprintf(t.LimitFmt, m.Snap.SpeedLimitKB)).
					FontSize(11).
					Color(theme.AccentForeground).
					Background(theme.Accent).
					Radius(6).
					PadX(8).
					PadY(2)
			}
			vivaui.Spacer()
			if m.SelectedID != "" && !m.DetailOpen {
				detBtn := vivaui.Button(t.CtxToggleDetails).Icon(iconExternal).Outline().XSmall().Tooltip(t.Details + shortcutHint("I"))
				if hoverScaleIcon(detBtn, 0.14).Clicked() {
					m.DetailOpen = true
				}
			}
		})

		if len(m.FilteredRows) == 0 {
			empty.View(empty.Spec{
				Icon:        iconDownload,
				Boxed:       true,
				Title:       t.EmptyTitle,
				Description: t.EmptySubtitle,
			}, func() {
				emptyAddBtn := vivaui.Button(t.AddLink).
					Icon(iconPlus).
					ButtonRecipe(softPrimaryButtonRecipe).
					Transition().
					PadX(22).
					PadY(10).
					Gap(8).
					Radius(8).
					Tooltip(shortcutLabel("N"))
				if hoverScaleIcon(emptyAddBtn, 0.12).Clicked() {
					m.OpenAddModal("", "", "")
				}
			}).Fill()
			return
		}

		// Built-in virtualized scrollable list with keyboard navigation & typeahead
		dlList := vivaui.List(&m.List, len(m.FilteredRows), m.paintDownloadListRow).
			Label(t.Categories).
			Scrollbars().
			Grow(1).
			FillWidth().
			Gap(6)
		if dlList.Shortcut(0, "delete") {
			vivaui.After(func() {
				m.DeleteSelected()
			})
		}

		if m.List.Changed() {
			if idx := m.List.Selected(); idx >= 0 && idx < len(m.FilteredRows) {
				m.SelectedID = m.FilteredRows[idx].View.ID
				m.DetailOpen = true
				m.refreshDetailTorrent()
			}
		}
		if idx, ok := m.List.Submitted(); ok && idx >= 0 && idx < len(m.FilteredRows) {
			m.SelectedID = m.FilteredRows[idx].View.ID
			m.DetailOpen = true
			m.refreshDetailTorrent()
			if m.Manager != nil && m.FilteredRows[idx].View.Status == engine.StCompleted {
				m.openDownloadFileAsync(m.SelectedID)
			}
		}
	})

	vivaui.ContextMenu(ws, func(menu *vivaui.MenuItems) {
		m.fillWorkspaceMenuItems(menu)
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

func (m *Model) paintDownloadListRow(row vivaui.ListRow) {
	t := m.T()
	theme := vivaui.PageTheme()
	canvas := vivaui.Canvas()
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
		Items(vivaui.Center).
		Transition().
		Hover(vivaui.Look{}.Background(theme.Hover).Border(theme.Primary.Mix(theme.Border, 0.5))).
		Pressed(vivaui.Look{}.Background(theme.Muted)).
		Focus(vivaui.Look{}.Ring(2, theme.Ring)).
		Glide(motionSmooth, gfx.Point{}).
		Children(func() {
			// File type tile
			tileBg := theme.Muted.Mix(theme.Primary, selT*0.16)
			vivaui.Row().
				Size(40, 40).
				Radius(9).
				Background(tileBg).
				Center().
				Children(func() {
					vivaui.Text(r.IconTag).FontSize(11).Bold().Mono().Color(theme.Primary)
				})

			// Name, status pill, animated progress bar, metadata
			vivaui.Column().Grow(1).Gap(5).Children(func() {
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					name := r.View.Name
					if name == "" {
						name = r.View.URL
					}
					vivaui.Text(name).FontSize(13).Bold().Grow(1).Ellipsis()

					statusCol := theme.MutedForeground
					statusBg := theme.Muted
					switch {
					case r.View.Torrent != nil && r.View.Torrent.Checking:
						statusCol = theme.PrimaryForeground
						statusBg = theme.Primary
					case r.View.Torrent != nil && r.View.Torrent.Seeding && r.View.Status == engine.StCompleted:
						statusCol = theme.PrimaryForeground
						statusBg = theme.Success
					case r.View.Status == engine.StDownloading, r.View.Status == engine.StConnecting:
						statusCol = theme.PrimaryForeground
						statusBg = theme.Primary
					case r.View.Status == engine.StCompleted:
						statusCol = theme.PrimaryForeground
						statusBg = theme.Success
					case r.View.Status == engine.StError:
						statusCol = theme.DangerForeground
						statusBg = theme.Danger
					}
					vivaui.Text(r.StatusText).
						FontSize(10).
						Bold().
						Color(statusCol).
						Background(statusBg).
						Radius(6).
						PadX(7).
						PadY(2)
				})

				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					prog := vivaui.Progress(progT).Grow(1).Height(6)
					switch {
					case r.Indet:
						prog.Indeterminate()
					case r.View.Status == engine.StCompleted:
						prog.Status(vivaui.StatusSuccess)
					case r.View.Status == engine.StError:
						prog.Status(vivaui.StatusDanger)
					}
					vivaui.Text(r.PctText).
						FontSize(12).
						Mono().
						Bold().
						Color(theme.Foreground.WithAlpha(0.88)).
						Width(40).
						TextEnd()
				})

				metaCol := theme.Foreground.WithAlpha(0.80)
				dotCol := theme.Foreground.WithAlpha(0.55)
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					vivaui.Text(r.SizeText).FontSize(12).Color(metaCol).Mono()
					vivaui.Text("•").FontSize(12).Color(dotCol)
					vivaui.Text(r.SpeedText).FontSize(12).Mono().Color(theme.Foreground)
					if r.View.Torrent != nil && (r.View.Torrent.Up > 0 || r.View.Torrent.Seeding) {
						upStr := "—"
						if r.View.Torrent.Up > 0 {
							upStr = formatSpeed(r.View.Torrent.Up, t)
						}
						vivaui.Text("↑ " + upStr).FontSize(12).Mono().Color(theme.Primary)
					}
					vivaui.Text("•").FontSize(12).Color(dotCol)
					etaText := r.ETAText
					if etaText != t.ETADone {
						etaText = t.ETALabel + " " + etaText
					}
					vivaui.Text(etaText).FontSize(12).Color(metaCol).Mono()
					vivaui.Text("•").FontSize(12).Color(dotCol)
					vivaui.Text(r.ThreadText).FontSize(12).Color(metaCol).Ellipsis()
					if r.View.Torrent != nil && (r.View.Torrent.Uploaded > 0 || r.View.Torrent.Ratio > 0) {
						vivaui.Text(fmt.Sprintf("• %s %.2f", t.TorRatioLabel, r.View.Torrent.Ratio)).FontSize(12).Mono().Color(metaCol)
					}
					vivaui.Spacer()
					if r.View.Error != "" {
						vivaui.Text(r.View.Error).FontSize(12).Color(theme.Danger).MaxWidth(240).Ellipsis()
					}
				})
			})

			// Per-row action menu button
			menuOpen := vivaui.State[bool]("row-menu")
			menuBtn := vivaui.Button(t.Details).Icon(iconMore).Ghost().XSmall().IconOnly().Tooltip(t.Details)
			if menuBtn.Clicked() {
				m.SelectedID = r.View.ID
				*menuOpen = !*menuOpen
			}
			vivaui.Menu(menuBtn, menuOpen, func(menu *vivaui.MenuItems) {
				m.fillRowMenuItems(menu, r.View)
			})
		})

	vivaui.ContextMenu(row.Element, func(menu *vivaui.MenuItems) {
		m.SelectedID = r.View.ID
		m.fillRowMenuItems(menu, r.View)
	})
}

func (m *Model) fillRowMenuItems(menu *vivaui.MenuItems, dl engine.DLView) {
	t := m.T()
	isRun := dl.Status == engine.StDownloading || dl.Status == engine.StConnecting || dl.Status == engine.StQueued
	toggleLbl := t.CtxResume
	toggleIcon := iconPlay
	if isRun {
		toggleLbl = t.CtxPause
		toggleIcon = iconPause
	}

	if dl.Status != engine.StCompleted {
		if menu.Item(toggleLbl).Icon(toggleIcon).Keys(vivaui.Primary, "p").Clicked() && m.Manager != nil {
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
	if menu.Item(t.CtxToggleDetails).Icon(iconInfo).Keys(vivaui.Primary, "i").Clicked() {
		vivaui.After(func() {
			if m.SelectedID != dl.ID {
				m.SelectedID = dl.ID
				m.DetailOpen = true
			} else {
				m.DetailOpen = !m.DetailOpen
			}
			m.refreshDetailTorrent()
		})
	}
	if menu.Item(t.CtxOpenWindow).Icon(iconExternal).Clicked() {
		m.SelectedID = dl.ID
		vivaui.After(func() {
			m.refreshDetailTorrent()
			m.OpenInspectorWindow()
		})
	}
	if dl.Torrent != nil {
		if dl.Torrent.Magnet != "" {
			if menu.Item(t.TorCopyMagnet).Icon(iconLink).Clicked() {
				mag := dl.Torrent.Magnet
				vivaui.After(func() {
					_ = copyClipboardText(mag)
					m.ShowToast(t.TorCopiedMagnet)
				})
			}
		}
		if dl.Status == engine.StCompleted && m.Manager != nil {
			shareLbl := t.TorShareAgain
			if dl.Torrent.Seeding {
				shareLbl = t.TorStopSharing
			}
			if menu.Item(shareLbl).Icon(iconUpload).Clicked() {
				id, seeding := dl.ID, dl.Torrent.Seeding
				vivaui.After(func() { m.toggleTorrentShare(id, seeding) })
			}
		}
		if menu.Item(t.TorRecheck).Icon(iconRefresh).Disabled(dl.Torrent.Checking || m.Manager == nil).Clicked() {
			id := dl.ID
			go m.Manager.CheckTorrents([]string{id})
		}
		if menu.Item(t.TorSequential).Checked(dl.Torrent.Seq).Disabled(m.Manager == nil).Clicked() {
			id := dl.ID
			nextSeq := !dl.Torrent.Seq
			vivaui.After(func() {
				_ = m.Manager.SetTorrentPick(id, nil, &nextSeq, nil)
				m.refreshDetailTorrent()
			})
		}
		if menu.Item(t.TorFirstLast).Checked(dl.Torrent.Ends).Disabled(m.Manager == nil).Clicked() {
			id := dl.ID
			nextEnds := !dl.Torrent.Ends
			vivaui.After(func() {
				_ = m.Manager.SetTorrentPick(id, nil, nil, &nextEnds)
				m.refreshDetailTorrent()
			})
		}
	}
	if dl.Torrent == nil && dl.Status != engine.StCompleted && m.Manager != nil {
		if menu.Item(t.CtxUpdateLink).Icon(iconRefresh).Clicked() {
			dlCopy := dl
			vivaui.After(func() {
				m.OpenRefreshLinkModal(dlCopy)
			})
		}
	}
	if menu.Item(t.CtxCopyURL).Icon(iconLink).Clicked() && m.Manager != nil {
		if u := m.Manager.DownloadURL(dl.ID); u != "" {
			vivaui.After(func() {
				_ = copyClipboardText(u)
				m.ShowToast(t.CtxCopyURL)
			})
		}
	}
	qrTarget := ""
	if dl.Torrent != nil && dl.Torrent.Magnet != "" {
		qrTarget = dl.Torrent.Magnet
	} else if m.Manager != nil {
		qrTarget = m.Manager.DownloadURL(dl.ID)
	}
	if qrTarget != "" {
		if menu.Item(t.CtxShowQR).Icon(iconQR).Clicked() {
			name, target := dl.Name, qrTarget
			vivaui.After(func() {
				m.OpenQRModal(name, target)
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
	if dl.Status == engine.StCompleted && m.Manager != nil {
		if isArchiveFileName(dl.Name) {
			if menu.Item(t.CtxUnpackNow).Icon(iconArchive).Clicked() {
				id := dl.ID
				vivaui.After(func() { m.unpackDownloadNow(id) })
			}
		}
		if menu.Item(t.CtxScanNow).Icon(iconShield).Clicked() {
			id := dl.ID
			vivaui.After(func() { m.scanDownloadNow(id) })
		}
		if menu.Item(t.CtxMoveFolder).Icon(iconFolder).Clicked() {
			id := dl.ID
			vivaui.After(func() { m.moveDownloadFolderDialog(id) })
		}
	}
	if m.Manager != nil {
		menu.Sub(t.CtxMoveQueue, func(sub *vivaui.MenuItems) {
			for _, q := range m.Snap.Queues {
				q := q
				qName := m.localizedQueueName(q.ID, q.Name)
				if sub.Item(qName).Checked(dl.Queue == q.ID).Clicked() {
					id, qid := dl.ID, q.ID
					go m.Manager.SetQueue([]string{id}, qid)
				}
			}
			sub.Separator()
			if sub.Item(t.CtxMoveUp).Clicked() {
				id := dl.ID
				go m.Manager.Move([]string{id}, -1)
			}
			if sub.Item(t.CtxMoveDown).Clicked() {
				id := dl.ID
				go m.Manager.Move([]string{id}, 1)
			}
		})
	}

	menu.Separator()

	if menu.Item(t.CtxDelete).Icon(iconTrash).Keys(0, "delete").Destructive().Clicked() {
		id := dl.ID
		vivaui.After(func() {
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
			vivaui.After(func() {
				if m.SelectedID == id {
					m.SelectedID = ""
					m.DetailOpen = false
				}
				go m.Manager.Remove([]string{id}, true)
			})
		}
	}

	m.appendGlobalHistoryMenuItems(menu)
}

func (m *Model) fillWorkspaceMenuItems(menu *vivaui.MenuItems) {
	t := m.T()
	if menu.Item(t.AddLink).Icon(iconPlus).Keys(vivaui.Primary, "n").Clicked() {
		vivaui.After(func() {
			m.OpenAddModal("", "", "")
		})
	}
	if menu.Item(t.AddPickTorrent).Icon(iconFolder).Disabled(m.Manager == nil).Clicked() {
		vivaui.After(func() {
			m.pickTorrentFile()
		})
	}
	if menu.Item(t.GrabSiteTitle).Icon(iconGlobe).Disabled(m.Manager == nil).Clicked() {
		vivaui.After(func() {
			m.OpenGrabModal("")
		})
	}
	menu.Separator()
	if menu.Item(t.CtxImport).Icon(iconDownload).Disabled(m.Manager == nil).Clicked() {
		vivaui.After(func() {
			m.importLinksDialog()
		})
	}
	if menu.Item(t.CtxExportJSON).Icon(iconUpload).Disabled(m.Manager == nil || m.Counts[CatAll] == 0).Clicked() {
		vivaui.After(func() {
			m.exportDownloadsDialog("json")
		})
	}
	if menu.Item(t.CtxExportLinks).Icon(iconLink).Disabled(m.Manager == nil || m.Counts[CatAll] == 0).Clicked() {
		vivaui.After(func() {
			m.exportDownloadsDialog("txt")
		})
	}
	m.appendGlobalHistoryMenuItems(menu)
	menu.Separator()
	if menu.Item(t.Settings).Icon(iconSettings).Keys(vivaui.Primary, ",").Clicked() {
		vivaui.After(func() {
			m.OpenSettingsModal(0)
		})
	}
}

func (m *Model) appendGlobalHistoryMenuItems(menu *vivaui.MenuItems) {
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
		vivaui.After(func() {
			if m.Manager != nil {
				n := m.Manager.ClearCompleted()
				m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
				if n > 0 {
					m.ShowToast(fmt.Sprintf("%s (%d)", t.CtxClearCompleted, n))
				}
			}
		})
	}
	if menu.Item(t.CtxClearHistory).Icon(iconTrash).Disabled(m.Counts[CatAll] == 0 || m.Manager == nil).Destructive().Clicked() {
		vivaui.After(func() {
			m.ClearWithFiles = false
			m.ClearConfirmOpen = true
		})
	}
}

func (m *Model) paintClearHistoryModal() {
	if !m.ClearConfirmOpen {
		return
	}
	t := m.T()
	theme := vivaui.PageTheme()

	vivaui.Modal(&m.ClearConfirmOpen, t.ClearHistoryTitle, vivaui.ModalSpec{
		Width: 440,
	}, func() {
		vivaui.Column().FillWidth().Gap(12).Children(func() {
			vivaui.Paragraph(t.ClearHistoryDesc, 3).FontSize(13).Color(theme.Foreground).FillWidth()
			vivaui.Checkbox(&m.ClearWithFiles, t.ClearHistoryWithFiles)
		})
	}, func() {
		if vivaui.Button(t.Cancel).Outline().Clicked() {
			m.ClearConfirmOpen = false
		}
		if vivaui.Button(t.ClearHistoryConfirm).Icon(iconTrash).Danger().Clicked() {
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
