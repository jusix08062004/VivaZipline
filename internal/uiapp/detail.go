package uiapp

import (
	"fmt"
	"strings"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/chart"
	"github.com/vivaui/viva/ui/descriptions"
	"github.com/vivaui/viva/ui/desktop"
	"github.com/vivaui/viva/ui/tag"

	"vivazipline/internal/engine"
)

func (m *Model) paintDetailPanel(tabIdx *int, chartView *chart.AreaChartView, detached bool) {
	t := m.T()
	theme := ui.PageTheme()
	r, ok := m.SelectedRow()
	if !ok {
		ui.Column().Grow(1).FillHeight().Background(theme.Card).Pad(16).Center().Children(func() {
			ui.Text(t.DetailSelectPrompt).FontSize(13).Muted()
		})
		return
	}

	isTor := r.View.Torrent != nil || r.View.Kind == "torrent"
	var tv *engine.TorrentView
	if isTor {
		if m.DetailTorrent != nil && r.View.Torrent != nil && m.DetailTorrent.Hash == r.View.Torrent.Hash {
			tv = m.DetailTorrent
		} else {
			tv = r.View.Torrent
		}
	}

	tabLabel := func(i int) string {
		if isTor {
			switch i {
			case 0:
				return t.TabTorOverview
			case 1:
				if tv != nil && len(tv.Files) > 0 {
					return fmt.Sprintf("%s (%d)", t.TabTorFiles, len(tv.Files))
				}
				return t.TabTorFiles
			case 2:
				if tv != nil {
					label := t.TabTorPeers
					if !ui.AtLeast(ui.Width(760)) && t.TabTorPeersShort != "" {
						label = t.TabTorPeersShort
					}
					return fmt.Sprintf("%s (%d)", label, tv.Peers)
				}
				if !ui.AtLeast(ui.Width(760)) && t.TabTorPeersShort != "" {
					return t.TabTorPeersShort
				}
				return t.TabTorPeers
			case 3:
				return t.TabSpeedChart
			case 4:
				return t.TabConnLogs
			default:
				return ""
			}
		}
		switch i {
		case 0:
			return t.TabSegments
		case 1:
			return t.TabSpeedChart
		case 2:
			return t.TabConnLogs
		default:
			return ""
		}
	}

	tabs := tabIndices3
	if isTor {
		tabs = tabIndices5
	} else if *tabIdx >= len(tabs) {
		*tabIdx = 0
	}

	ui.Column().Fill().Background(theme.Card).Pad(12).Gap(8).Children(func() {
		ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
			ui.Column().Grow(1).Gap(2).Children(func() {
				ui.Text(r.View.Name).FontSize(14).Bold().Ellipsis()
				metaLine := fmt.Sprintf("%s • %s • %s • %s", r.StatusText, r.SizeText, r.SpeedText, r.ThreadText)
				if isTor && tv != nil {
					upText := "—"
					if tv.Up > 0 {
						upText = formatSpeed(tv.Up, t)
					}
					metaLine = fmt.Sprintf("%s • %s • ↓ %s • ↑ %s • %s %.2f",
						r.StatusText, r.SizeText, r.SpeedText, upText, t.TorRatioLabel, tv.Ratio)
				}
				ui.Text(metaLine).
					FontSize(12).
					Color(theme.Foreground.WithAlpha(0.82)).
					Ellipsis()
			})
			if !isTor && r.View.Status != engine.StCompleted {
				refreshBtn := ui.Button(t.CtxUpdateLink).Icon(iconRefresh).Outline().XSmall()
				if hoverRotateIcon(refreshBtn, 180).Clicked() {
					dl := r.View
					ui.After(func() {
						m.OpenRefreshLinkModal(dl)
					})
				}
			}
			qrTarget := ""
			if tv != nil && tv.Magnet != "" {
				qrTarget = tv.Magnet
			} else if m.Manager != nil {
				qrTarget = m.Manager.DownloadURL(r.View.ID)
			} else if r.View.URL != "" {
				qrTarget = r.View.URL
			}
			if qrTarget != "" {
				qrBtn := ui.Button(t.QRModalTitle).Icon(iconQR).Outline().XSmall().IconOnly().Tooltip(t.CtxShowQR)
				if hoverScaleIcon(qrBtn, 0.14).Clicked() {
					name, target := r.View.Name, qrTarget
					ui.After(func() {
						m.OpenQRModal(name, target)
					})
				}
			}
			if !detached {
				inWinBtn := ui.Button(t.DetailInWindow).Icon(iconExternal).Outline().XSmall()
				if hoverScaleIcon(inWinBtn, 0.14).Clicked() {
					ui.After(func() {
						m.OpenInspectorWindow()
					})
				}
				hideBtn := ui.Button(t.DetailHide).Icon(iconCross).Ghost().XSmall().Tooltip(t.DetailHide + shortcutHint("I"))
				if hoverRotateIcon(hideBtn, 90).Clicked() {
					m.DetailOpen = false
				}
			}
		})

		ui.Tabs(tabIdx, tabs, tabLabel).Line()

		effectiveTab := *tabIdx
		if isTor {
			switch effectiveTab {
			case 0:
				m.paintTorrentOverviewTab(r, tv)
				return
			case 1:
				m.paintTorrentFilesTab(r, tv)
				return
			case 2:
				m.paintTorrentPeersTab(tv)
				return
			case 3:
				effectiveTab = 1
			case 4:
				effectiveTab = 2
			}
		}

		switch effectiveTab {
		case 0:
			ui.Column().Grow(1).FillWidth().Gap(8).PadY(4).Children(func() {
				ui.Row().FillWidth().Gap(12).Items(ui.Center).Children(func() {
					ui.Text(fmt.Sprintf("%s: %s", t.ThreadsPrefix, r.ThreadText)).FontSize(12).Bold()
					ui.Row().Size(10, 10).Radius(3).Background(theme.Success)
					ui.Text(t.SegDownloaded).FontSize(11).Muted()
					ui.Row().Size(10, 10).Radius(3).Background(theme.Primary)
					ui.Text(t.SegActive).FontSize(11).Muted()
					ui.Row().Size(10, 10).Radius(3).Background(theme.Muted)
					ui.Text(t.SegWaiting).FontSize(11).Muted()
					ui.Spacer()
					ui.Text(fmt.Sprintf(t.SegCountFmt, len(r.View.Segs))).FontSize(11).Mono().Muted()
				})

				ui.Slot().FillWidth().Height(48).Draw(func(d *ui.DrawContext) {
					paintSegmentBar(d, r, tv)
				})

				ui.Scroll().Scrollbars().Grow(1).FillWidth().Gap(4).Children(func() {
					if len(r.View.Segs) == 0 {
						if r.View.Kind == "hls" {
							ui.Text(fmt.Sprintf(t.SegHLSFmt, r.View.PartsDone, r.View.Parts)).FontSize(12)
						} else {
							ui.Text(t.SegUnavailable).FontSize(12).Muted()
						}
						return
					}
					for i, seg := range r.View.Segs {
						sStart := toInt64(seg[0])
						sEnd := toInt64(seg[1])
						sPos := toInt64(seg[2])
						sState, _ := seg[3].(string)
						total := max(sEnd-sStart+1, 1)
						done := min(max(sPos-sStart, 0), total)
						pct := float32(done) / float32(total) * 100
						if sState == "" {
							if done >= total {
								sState = "done"
							} else {
								sState = "idle"
							}
						}
						ui.KeyInt(i)
						ui.Row().
							FillWidth().
							Height(24).
							PadX(8).
							Radius(4).
							Background(theme.Background).
							Gap(10).
							Items(ui.Center).
							Children(func() {
								ui.Text(fmt.Sprintf("#%02d", i+1)).FontSize(11).Mono().Bold().Width(34)
								ui.Text(sState).FontSize(11).Mono().Width(88).Color(theme.Primary)
								ui.Text(fmt.Sprintf("%s / %s", formatBytes(done, t), formatBytes(total, t))).FontSize(11).Mono().Muted().Grow(1)
								ui.Text(fmt.Sprintf("%.1f%%", pct)).FontSize(11).Mono().Width(48).TextEnd()
							})
					}
				})
			})

		case 1:
			ui.Column().Grow(1).FillWidth().Gap(6).PadY(4).Children(func() {
				ui.Row().FillWidth().Items(ui.Center).Children(func() {
					ui.Text(t.SpeedChartTitle).FontSize(12).Bold()
					ui.Spacer()
					ui.Text(t.SpeedCurrent + ": " + r.SpeedText).FontSize(12).Mono().Color(theme.Primary)
				})
				vals := m.ChartSamples
				if len(vals) < 2 {
					vals = []float32{0, 0}
				}
				chartView.Chart.Series[0].Label = t.SpeedLabel + " (" + t.UnitMBps + ")"
				chartView.Chart.Series[0].Color = theme.Chart[0]
				chartView.Chart.Values = [][]float32{vals}
				chartView.Chart.Label = t.SpeedChartLabel
				chartView.Chart.Version = m.ChartVersion
				chart.View(t.SpeedChartLabel, chartView).Fill().MarginY(4)
			})

		case 2:
			logs := engine.ConnLogs(r.View.ID)
			ui.Scroll().
				Follow(true).
				Scrollbars().
				Grow(1).
				FillWidth().
				Background(theme.Background).
				Border(1, theme.Border).
				Radius(6).
				Pad(8).
				Gap(3).
				Children(func() {
					if len(logs) == 0 {
						ui.Text(t.LogsEmpty).FontSize(12).Muted()
						return
					}
					for i, entry := range logs {
						col := theme.Foreground
						switch entry.Level {
						case "warn":
							col = theme.Chart[2]
						case "error":
							col = theme.Danger
						}
						ui.KeyInt(i)
						ui.Row().FillWidth().Gap(8).Children(func() {
							ui.Text(entry.Time.Format("15:04:05")).FontSize(11).Mono().Muted()
							ui.Text(entry.Message).FontSize(11).Mono().Color(col).Grow(1)
						})
					}
				})
		}
	})
}

func (m *Model) paintTorrentOverviewTab(r RowVM, tv *engine.TorrentView) {
	t := m.T()
	theme := ui.PageTheme()
	dlID := r.View.ID

	ui.Scroll().Scrollbars().Grow(1).FillWidth().Gap(8).PadY(4).Children(func() {
		ui.Row().FillWidth().Gap(12).Items(ui.Center).Children(func() {
			if tv != nil {
				ui.Text(fmt.Sprintf(t.TorPeersSeedsFmt, tv.Peers, tv.Seeds, tv.Known)).FontSize(12).Bold()
			} else {
				ui.Text(r.ThreadText).FontSize(12).Bold()
			}
			ui.Row().Size(10, 10).Radius(3).Background(theme.Success)
			ui.Text(t.SegDownloaded).FontSize(11).Muted()
			ui.Row().Size(10, 10).Radius(3).Background(theme.Primary)
			ui.Text(t.SegActive).FontSize(11).Muted()
			ui.Row().Size(10, 10).Radius(3).Background(theme.Muted)
			ui.Text(t.SegWaiting).FontSize(11).Muted()
			ui.Spacer()
			if tv != nil && tv.Private {
				_ = tag.View(t.TorPrivate, tag.Spec{Size: tag.Small, Status: ui.StatusWarning})
			}
		})

		ui.Slot().FillWidth().Height(40).Draw(func(d *ui.DrawContext) {
			paintSegmentBar(d, r, tv)
		})

		if tv != nil {
			upStr := "—"
			if tv.Up > 0 {
				upStr = formatSpeed(tv.Up, t)
			}
			ratioStr := fmt.Sprintf("%.2f", tv.Ratio)
			if tv.StopRatio > 0 {
				ratioStr = fmt.Sprintf("%.2f / %.2f", tv.Ratio, tv.StopRatio)
			}
			shortHash := tv.Hash
			if len(shortHash) > 16 {
				shortHash = shortHash[:16] + "…"
			}
			if cap(m.DetailDescItems) < 4 {
				m.DetailDescItems = make([]descriptions.Item, 4)
			} else {
				m.DetailDescItems = m.DetailDescItems[:4]
			}
			m.DetailDescItems[0] = descriptions.Item{Label: t.TorUploadLabel, Value: upStr}
			m.DetailDescItems[1] = descriptions.Item{Label: t.TorUploadedLabel, Value: formatBytes(tv.Uploaded, t)}
			m.DetailDescItems[2] = descriptions.Item{Label: t.TorRatioLabel, Value: ratioStr}
			m.DetailDescItems[3] = descriptions.Item{Label: t.TorHashLabel, Value: shortHash}
			descriptions.View("Torrent metrics", descriptions.Spec{
				Items:    m.DetailDescItems,
				Columns:  4,
				Vertical: true,
				Bordered: true,
				Size:     descriptions.Small,
			}).FillWidth()

			ui.Flow().FillWidth().Gap(12).Children(func() {
				seq := tv.Seq
				if ui.Checkbox(&seq, t.TorSequential).Changed() && m.Manager != nil {
					nextSeq := seq
					ui.After(func() {
						_ = m.Manager.SetTorrentPick(dlID, nil, &nextSeq, nil)
						m.refreshDetailTorrent()
					})
				}
				ends := tv.Ends
				if ui.Checkbox(&ends, t.TorFirstLast).Changed() && m.Manager != nil {
					nextEnds := ends
					ui.After(func() {
						_ = m.Manager.SetTorrentPick(dlID, nil, nil, &nextEnds)
						m.refreshDetailTorrent()
					})
				}
			})

			ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
				if tv.Magnet != "" {
					if ui.Button(t.TorCopyMagnet).Icon(iconLink).Outline().XSmall().Clicked() {
						mag := tv.Magnet
						ui.After(func() {
							_ = copyClipboardText(mag)
							m.ShowToast(t.TorCopiedMagnet)
						})
					}
				}
				if ui.Button(t.TorRecheck).Icon(iconRefresh).Outline().XSmall().Disabled(tv.Checking || m.Manager == nil).Clicked() {
					if m.Manager != nil {
						go m.Manager.CheckTorrents([]string{dlID})
					}
				}
			})
		}
	})
}

func (m *Model) paintTorrentFilesTab(r RowVM, tv *engine.TorrentView) {
	t := m.T()
	theme := ui.PageTheme()
	dlID := r.View.ID

	if tv == nil || tv.NeedMeta || len(tv.Files) == 0 {
		msg := t.SegUnavailable
		if tv != nil && tv.NeedMeta {
			msg = t.TorNeedMetaWait
		}
		ui.Column().Grow(1).FillWidth().Center().Children(func() {
			ui.Text(msg).FontSize(12).Muted()
		})
		return
	}

	selCount := 0
	var selBytes int64
	for _, f := range tv.Files {
		if !f.Skip {
			selCount++
			selBytes += f.Size
		}
	}

	ui.Column().Grow(1).FillWidth().Gap(6).PadY(4).Children(func() {
		ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
			ui.Text(fmt.Sprintf(t.TorFilesSummaryFmt, selCount, len(tv.Files), formatBytes(selBytes, t))).
				FontSize(12).Bold().Grow(1)
		})

		ui.Scroll().Scrollbars().Grow(1).FillWidth().Gap(3).Children(func() {
			totalLen := max(tv.Count, len(tv.Files))
			for _, f := range tv.Files {
				if f.Index+1 > totalLen {
					totalLen = f.Index + 1
				}
			}
			for _, f := range tv.Files {
				f := f
				checked := !f.Skip
				ui.KeyInt(f.Index)
				ui.Row().
					FillWidth().
					Height(28).
					PadX(8).
					Gap(8).
					Radius(5).
					Background(theme.Background).
					Items(ui.Center).
					Children(func() {
						if ui.Checkbox(&checked, "").Label(f.Path).Changed() && m.Manager != nil {
							nextSkip := make([]bool, totalLen)
							for _, item := range tv.Files {
								if item.Index < totalLen {
									nextSkip[item.Index] = item.Skip
								}
							}
							if f.Index < totalLen {
								nextSkip[f.Index] = !checked
							}
							// Ensure at least one file stays selected.
							anyWant := false
							for _, item := range tv.Files {
								if item.Index < totalLen && !nextSkip[item.Index] {
									anyWant = true
									break
								}
							}
							if anyWant {
								ui.After(func() {
									_ = m.Manager.SetTorrentFiles(dlID, nextSkip)
									m.refreshDetailTorrent()
								})
							}
						}

						nameCol := theme.Foreground
						if f.Skip {
							nameCol = theme.MutedForeground
						}
						ui.Text(f.Path).FontSize(12).Color(nameCol).Grow(1).Ellipsis()

						if !f.Skip {
							pBtn := ui.Button(torrentPrioLabel(t, f.Prio)).Ghost().XSmall()
							if pBtn.Clicked() && m.Manager != nil {
								nextPrio := make([]int8, totalLen)
								for _, item := range tv.Files {
									if item.Index < totalLen {
										nextPrio[item.Index] = item.Prio
									}
								}
								if f.Index < totalLen {
									nextPrio[f.Index] = cycleTorrentPrio(f.Prio)
								}
								ui.After(func() {
									_ = m.Manager.SetTorrentPick(dlID, nextPrio, nil, nil)
									m.refreshDetailTorrent()
								})
							}
						} else {
							ui.Text(t.TorSkip).FontSize(10).Muted().PadX(6)
						}

						prog := ui.Progress(float32(min(max(f.Done, 0), 1))).Width(64).Height(5)
						if f.Done >= 0.999 && !f.Skip {
							prog.Status(ui.StatusSuccess)
						}
						ui.Text(fmt.Sprintf("%.0f%%", f.Done*100)).FontSize(11).Mono().Muted().Width(36).TextEnd()
						ui.Text(formatBytes(f.Size, t)).FontSize(11).Mono().Muted().Width(68).TextEnd()
					})
			}
		})
	})
}

func (m *Model) paintTorrentPeersTab(tv *engine.TorrentView) {
	t := m.T()
	theme := ui.PageTheme()

	ui.Scroll().Scrollbars().Grow(1).FillWidth().Gap(8).PadY(4).Children(func() {
		trCount := 0
		if tv != nil {
			trCount = len(tv.Trackers)
		}
		ui.Text(fmt.Sprintf("%s (%d)", t.TorTrackersHeader, trCount)).FontSize(12).Bold()
		if tv == nil || len(tv.Trackers) == 0 {
			ui.Text(t.TorNoTrackers).FontSize(11).Muted()
		} else {
			for i, tr := range tv.Trackers {
				statusText := tr.Status
				if tr.Warning != "" {
					statusText += " — " + tr.Warning
				}
				statusCol := theme.MutedForeground
				if tr.Peers > 0 || tr.Seeders > 0 {
					statusCol = theme.Success
				} else if tr.Fails > 0 {
					statusCol = theme.Danger
				}
				ui.KeyInt(1000 + i)
				ui.Row().
					FillWidth().
					Height(24).
					PadX(8).
					Gap(8).
					Radius(4).
					Background(theme.Background).
					Items(ui.Center).
					Children(func() {
						ui.KeyInt(1000 + i)
						trStatus := ui.StatusDefault
						if tr.Peers > 0 || tr.Seeders > 0 {
							trStatus = ui.StatusSuccess
						} else if tr.Fails > 0 {
							trStatus = ui.StatusDanger
						}
						_ = tag.View(fmt.Sprintf("T%d", tr.Tier+1), tag.Spec{Size: tag.Small, Status: trStatus})
						ui.Text(tr.URL).FontSize(11).Mono().Grow(1).Ellipsis()
						ui.Text(fmt.Sprintf("%d/%d", tr.Seeders, tr.Peers)).FontSize(11).Mono().Muted().Width(48).TextEnd()
						ui.Text(statusText).FontSize(11).Color(statusCol).MaxWidth(210).Ellipsis()
					})
			}
		}

		ui.Divider().MarginY(2)
		peerCount := 0
		if tv != nil {
			peerCount = len(tv.PeerList)
		}
		ui.Text(fmt.Sprintf("%s (%d)", t.TorPeersHeader, peerCount)).FontSize(12).Bold()
		if tv == nil || len(tv.PeerList) == 0 {
			ui.Text(t.TorNoPeers).FontSize(11).Muted()
		} else {
			for i, p := range tv.PeerList {
				client := p.Client
				if client == "" {
					client = "BitTorrent"
				}
				ui.KeyInt(i)
				ui.Row().
					FillWidth().
					Height(24).
					PadX(8).
					Gap(8).
					Radius(4).
					Background(theme.Background).
					Items(ui.Center).
					Children(func() {
						ui.Text(p.Addr).FontSize(11).Mono().Width(155).Ellipsis()
						ui.Text(client).FontSize(11).Grow(1).Ellipsis()
						if p.Marks != "" {
							ui.Text(strings.ToUpper(p.Marks)).FontSize(10).Mono().Color(theme.Primary)
						}
						ui.Text(fmt.Sprintf("%.0f%%", p.Have*100)).FontSize(11).Mono().Muted().Width(36).TextEnd()
						ui.Text("↓ " + formatSpeed(p.Down, t)).FontSize(11).Mono().Color(theme.Success).Width(84).TextEnd()
						ui.Text("↑ " + formatSpeed(p.Up, t)).FontSize(11).Mono().Color(theme.Primary).Width(84).TextEnd()
					})
			}
		}
	})
}

func paintSegmentBar(d *ui.DrawContext, r RowVM, tv *engine.TorrentView) {
	theme := *d.Theme
	rect := d.Rect
	canvas := d.Canvas
	if rect.Width <= 4 || rect.Height <= 4 {
		return
	}
	canvas.RoundedBorder(rect, 8, 1, d.Fade(theme.Border), d.Fade(theme.Background))
	inner := ui.Rect{X: rect.X + 4, Y: rect.Y + 4, Width: max(rect.Width-8, 1), Height: max(rect.Height-8, 1)}

	if tv != nil && len(tv.Map) > 0 {
		n := len(tv.Map)
		bw := inner.Width / float32(n)
		gap := float32(0)
		if bw > 3 {
			gap = 0.8
		}
		for i, pct := range tv.Map {
			x := inner.X + float32(i)*bw
			w := max(bw-gap, 1)
			var col gfx.Color
			switch {
			case pct == 255:
				col = theme.Muted.WithAlpha(0.35)
			case pct >= 100:
				col = theme.Success
			case pct > 0:
				col = theme.Muted.Mix(theme.Primary, max(float32(pct)/100, 0.25))
			default:
				col = theme.Muted
			}
			canvas.Fill(ui.Rect{X: x, Y: inner.Y, Width: w, Height: inner.Height}, d.Fade(col))
		}
		return
	}

	totalSize := r.View.Size
	if totalSize <= 0 || len(r.View.Segs) == 0 {
		fillW := inner.Width * r.Progress
		if fillW > 0 {
			col := theme.Primary
			if r.View.Status == engine.StCompleted {
				col = theme.Success
			}
			canvas.Rounded(ui.Rect{X: inner.X, Y: inner.Y, Width: fillW, Height: inner.Height}, 5, d.Fade(col))
		}
		return
	}

	for i, seg := range r.View.Segs {
		sStart := toInt64(seg[0])
		sEnd := toInt64(seg[1])
		sPos := toInt64(seg[2])
		sState, _ := seg[3].(string)
		if sEnd < sStart {
			continue
		}
		x0 := inner.X + float32(float64(sStart)/float64(totalSize)*float64(inner.Width))
		x1 := inner.X + float32(float64(sEnd+1)/float64(totalSize)*float64(inner.Width))
		segW := max(x1-x0-1, 1.5)

		canvas.Fill(ui.Rect{X: x0, Y: inner.Y, Width: segW, Height: inner.Height}, d.Fade(theme.Muted))

		segLen := float64(sEnd - sStart + 1)
		done := float64(min(max(sPos-sStart, 0), sEnd-sStart+1))
		doneW := float32(done/segLen) * segW
		if doneW > 0 {
			col := theme.Success
			if sState == "receiving" || sState == "connecting" {
				col = theme.Primary.Mix(theme.Success, 0.45)
			}
			canvas.Fill(ui.Rect{X: x0, Y: inner.Y, Width: doneW, Height: inner.Height}, d.Fade(col))
		}

		if sState == "receiving" || sState == "connecting" || sState == "retry" {
			headCol := theme.Primary
			if sState == "retry" {
				headCol = theme.Danger
			}
			headX := min(x0+doneW, x0+segW-3)
			canvas.Fill(ui.Rect{X: headX, Y: inner.Y, Width: 3, Height: inner.Height}, d.Fade(headCol))
		}

		if i > 0 && x0 > inner.X+1 {
			canvas.Fill(ui.Rect{X: x0 - 0.5, Y: inner.Y, Width: 1, Height: inner.Height}, d.Fade(theme.Background))
		}
	}
}

func toInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	default:
		return 0
	}
}

func (m *Model) inspectorPage() {
	theme := ui.PageTheme()
	ui.Column().Fill().Background(theme.Background).Children(func() {
		m.paintDetailPanel(&m.InspTab, &m.InspChartView, true)
	})
}

// OpenInspectorWindow opens an independent native window for the selected download using desktop.OpenWindow.
func (m *Model) OpenInspectorWindow() {
	if m.App == nil || m.SelectedID == "" {
		return
	}
	if m.InspectorWindow != nil && !m.InspectorWindow.Closed() {
		m.InspectorWindow.Show()
		if m.InspInvalidator != nil {
			m.InspInvalidator.Invalidate()
		}
		return
	}
	cfg := app.Config{
		Title:       m.T().InspectorTitle,
		Icon:        m.AppWindowIcon(),
		Width:       820,
		Height:      520,
		MinWidth:    560,
		MinHeight:   380,
		Invalidator: m.InspInvalidator,
	}
	w, err := desktop.OpenWindow(m.App, cfg, ui.PageConfig{
		View:        m.inspectorPage,
		Theme:       &m.ThemeVal,
		Invalidator: m.InspInvalidator,
	})
	if err == nil {
		m.InspectorWindow = w
	}
}
