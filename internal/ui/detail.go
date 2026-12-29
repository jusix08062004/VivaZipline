package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/chart"
	"github.com/vivaui/viva/ui/descriptions"
	"github.com/vivaui/viva/ui/desktop"
	"github.com/vivaui/viva/ui/statistic"
	"github.com/vivaui/viva/ui/tag"

	"vivazipline/internal/engine"
)

func (m *Model) paintDetailPanel(tabIdx *int, chartView *chart.AreaChartView, detached bool) {
	t := m.T()
	theme := vivaui.PageTheme()
	r, ok := m.SelectedRow()
	if !ok {
		vivaui.Column().Grow(1).FillHeight().Background(theme.Card).Pad(16).Center().Children(func() {
			vivaui.Text(t.DetailSelectPrompt).FontSize(13).Muted()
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
					if !vivaui.AtLeast(vivaui.Width(760)) && t.TabTorPeersShort != "" {
						label = t.TabTorPeersShort
					}
					return fmt.Sprintf("%s (%d)", label, tv.Peers)
				}
				if !vivaui.AtLeast(vivaui.Width(760)) && t.TabTorPeersShort != "" {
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

	vivaui.Column().Fill().Background(theme.Card).Pad(12).Gap(8).Children(func() {
		vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
			vivaui.Column().Grow(1).Gap(2).Children(func() {
				vivaui.Text(r.View.Name).FontSize(14).Bold().Ellipsis()
				metaLine := fmt.Sprintf("%s • %s • %s • %s", r.StatusText, r.SizeText, r.SpeedText, r.ThreadText)
				if isTor && tv != nil {
					upText := "—"
					if tv.Up > 0 {
						upText = formatSpeed(tv.Up, t)
					}
					metaLine = fmt.Sprintf("%s • %s • ↓ %s • ↑ %s • %s %.2f",
						r.StatusText, r.SizeText, r.SpeedText, upText, t.TorRatioLabel, tv.Ratio)
				}
				vivaui.Text(metaLine).
					FontSize(12).
					Color(theme.Foreground.WithAlpha(0.82)).
					Ellipsis()
			})
			if !isTor && r.View.Status != engine.StCompleted {
				refreshBtn := vivaui.Button(t.CtxUpdateLink).Icon(iconRefresh).Outline().XSmall()
				if hoverRotateIcon(refreshBtn, 180).Clicked() {
					dl := r.View
					det := detached
					vivaui.After(func() {
						m.OpenRefreshLinkModalIn(dl, det)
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
				qrBtn := vivaui.Button(t.QRModalTitle).Icon(iconQR).Outline().XSmall().IconOnly().Tooltip(t.CtxShowQR)
				if hoverScaleIcon(qrBtn, 0.14).Clicked() {
					name, target, det := r.View.Name, qrTarget, detached
					vivaui.After(func() {
						m.OpenQRModalIn(name, target, det)
					})
				}
			}
			if !detached {
				inWinBtn := vivaui.Button(t.DetailInWindow).Icon(iconExternal).Outline().XSmall()
				if hoverScaleIcon(inWinBtn, 0.14).Clicked() {
					vivaui.After(func() {
						m.OpenInspectorWindow()
					})
				}
				hideBtn := vivaui.Button(t.DetailHide).Icon(iconCross).Ghost().XSmall().Tooltip(t.DetailHide + shortcutHint("I"))
				if hoverRotateIcon(hideBtn, 90).Clicked() {
					m.DetailOpen = false
				}
			}
		})

		vivaui.Tabs(tabIdx, tabs, tabLabel).Line()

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
				m.paintTorrentPeersTab(r.View.ID, tv)
				return
			case 3:
				effectiveTab = 1
			case 4:
				effectiveTab = 2
			}
		}

		switch effectiveTab {
		case 0:
			vivaui.Column().Grow(1).FillWidth().Gap(8).PadY(4).Children(func() {
				vivaui.Flow().FillWidth().Gap(10).Children(func() {
					vivaui.Text(fmt.Sprintf("%s: %s", t.ThreadsPrefix, r.ThreadText)).FontSize(12).Bold()
					vivaui.Row().Size(10, 10).Radius(3).Background(theme.Success)
					vivaui.Text(t.SegDownloaded).FontSize(11).Muted()
					vivaui.Row().Size(10, 10).Radius(3).Background(theme.Primary)
					vivaui.Text(t.SegActive).FontSize(11).Muted()
					vivaui.Row().Size(10, 10).Radius(3).Background(theme.Muted)
					vivaui.Text(t.SegWaiting).FontSize(11).Muted()
					vivaui.Text(fmt.Sprintf(t.SegCountFmt, len(r.View.Segs))).FontSize(11).Mono().Muted()
				})
				if m.Manager != nil {
					vivaui.Flow().FillWidth().Gap(8).Children(func() {
						if m.DetailConnsInput != nil && r.View.Status != engine.StCompleted {
							if m.DetailConnsID != r.View.ID {
								m.DetailConnsID = r.View.ID
								m.DetailConnsVal = float64(min(max(r.View.Conns, 1), 32))
							}
							vivaui.Text(t.DetailConnsLabel + ":").FontSize(11).Muted()
							m.DetailConnsInput.View(t.DetailConnsLabel, &m.DetailConnsVal).Width(136)
							if m.DetailConnsInput.Changed() {
								conns := int(m.DetailConnsVal)
								id := r.View.ID
								vivaui.After(func() {
									m.Manager.SetDownloadConns(id, conns)
								})
							}
						}
						if r.View.Status == engine.StCompleted {
							if isArchiveFileName(r.View.Name) {
								if vivaui.Button(t.CtxUnpackNow).Icon(iconArchive).Outline().XSmall().Clicked() {
									id := r.View.ID
									vivaui.After(func() { m.unpackDownloadNow(id) })
								}
							}
							if vivaui.Button(t.CtxScanNow).Icon(iconShield).Outline().XSmall().Clicked() {
								id := r.View.ID
								vivaui.After(func() { m.scanDownloadNow(id) })
							}
							if vivaui.Button(t.CtxMoveFolder).Icon(iconFolder).Outline().XSmall().Clicked() {
								id := r.View.ID
								vivaui.After(func() { m.moveDownloadFolderDialog(id) })
							}
						}
					})
				}

				vivaui.Slot().FillWidth().Height(48).Draw(func(d *vivaui.DrawContext) {
					paintSegmentBar(d, r, tv)
				})

				vivaui.Scroll().Scrollbars().Grow(1).FillWidth().Gap(4).Children(func() {
					if len(r.View.Segs) == 0 {
						if r.View.Kind == "hls" {
							vivaui.Text(fmt.Sprintf(t.SegHLSFmt, r.View.PartsDone, r.View.Parts)).FontSize(12)
						} else {
							vivaui.Text(t.SegUnavailable).FontSize(12).Muted()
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
						vivaui.KeyInt(i)
						vivaui.Row().
							FillWidth().
							Height(24).
							PadX(8).
							Radius(4).
							Background(theme.Background).
							Gap(10).
							Items(vivaui.Center).
							Children(func() {
								vivaui.Text(fmt.Sprintf("#%02d", i+1)).FontSize(11).Mono().Bold().Width(34)
								vivaui.Text(sState).FontSize(11).Mono().Width(88).Color(theme.Primary)
								vivaui.Text(fmt.Sprintf("%s / %s", formatBytes(done, t), formatBytes(total, t))).FontSize(11).Mono().Muted().Grow(1)
								vivaui.Text(fmt.Sprintf("%.1f%%", pct)).FontSize(11).Mono().Width(48).TextEnd()
							})
					}
				})
			})

		case 1:
			vivaui.Column().Grow(1).FillWidth().Gap(6).PadY(4).Children(func() {
				vivaui.Row().FillWidth().Items(vivaui.Center).Gap(8).Children(func() {
					vivaui.Text(t.SpeedChartTitle).FontSize(12).Bold()
					vivaui.Spacer()
					if m.SpeedStat != nil {
						m.SpeedStat.View(statistic.Spec{
							Value:     r.View.Speed / (1024 * 1024),
							Precision: 2,
							Suffix:    " " + t.UnitMBps,
							Status:    vivaui.StatusDefault,
							ValueSize: 13,
						})
					} else {
						vivaui.Text(t.SpeedCurrent + ": " + r.SpeedText).FontSize(12).Mono().Color(theme.Primary)
					}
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
			vivaui.Scroll().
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
						vivaui.Text(t.LogsEmpty).FontSize(12).Muted()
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
						vivaui.KeyInt(i)
						vivaui.Row().FillWidth().Gap(8).Children(func() {
							vivaui.Text(entry.Time.Format("15:04:05")).FontSize(11).Mono().Muted()
							vivaui.Text(entry.Message).FontSize(11).Mono().Color(col).Grow(1)
						})
					}
				})
		}
	})
}

func (m *Model) paintTorrentOverviewTab(r RowVM, tv *engine.TorrentView) {
	t := m.T()
	theme := vivaui.PageTheme()
	dlID := r.View.ID

	vivaui.Scroll().Scrollbars().Grow(1).FillWidth().Gap(8).PadY(4).Children(func() {
		vivaui.Row().FillWidth().Gap(12).Items(vivaui.Center).Children(func() {
			if tv != nil {
				vivaui.Text(fmt.Sprintf(t.TorPeersSeedsFmt, tv.Peers, tv.Seeds, tv.Known)).FontSize(12).Bold()
			} else {
				vivaui.Text(r.ThreadText).FontSize(12).Bold()
			}
			vivaui.Row().Size(10, 10).Radius(3).Background(theme.Success)
			vivaui.Text(t.SegDownloaded).FontSize(11).Muted()
			vivaui.Row().Size(10, 10).Radius(3).Background(theme.Primary)
			vivaui.Text(t.SegActive).FontSize(11).Muted()
			vivaui.Row().Size(10, 10).Radius(3).Background(theme.Muted)
			vivaui.Text(t.SegWaiting).FontSize(11).Muted()
			vivaui.Spacer()
			if tv != nil && tv.Private {
				_ = tag.View(t.TorPrivate, tag.Spec{Size: tag.Small, Status: vivaui.StatusWarning})
			}
		})

		vivaui.Slot().FillWidth().Height(40).Draw(func(d *vivaui.DrawContext) {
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

			vivaui.Flow().FillWidth().Gap(12).Children(func() {
				seq := tv.Seq
				if vivaui.Checkbox(&seq, t.TorSequential).Changed() && m.Manager != nil {
					nextSeq := seq
					vivaui.After(func() {
						_ = m.Manager.SetTorrentPick(dlID, nil, &nextSeq, nil)
						m.refreshDetailTorrent()
					})
				}
				ends := tv.Ends
				if vivaui.Checkbox(&ends, t.TorFirstLast).Changed() && m.Manager != nil {
					nextEnds := ends
					vivaui.After(func() {
						_ = m.Manager.SetTorrentPick(dlID, nil, nil, &nextEnds)
						m.refreshDetailTorrent()
					})
				}
			})

			vivaui.Flow().FillWidth().Gap(8).Children(func() {
				if tv.Magnet != "" {
					if vivaui.Button(t.TorCopyMagnet).Icon(iconLink).Outline().XSmall().Clicked() {
						mag := tv.Magnet
						vivaui.After(func() {
							_ = copyClipboardText(mag)
							m.ShowToast(t.TorCopiedMagnet)
						})
					}
				}
				if vivaui.Button(t.TorRecheck).Icon(iconRefresh).Outline().XSmall().Disabled(tv.Checking || m.Manager == nil).Clicked() {
					if m.Manager != nil {
						go m.Manager.CheckTorrents([]string{dlID})
					}
				}
				if r.View.Status == engine.StCompleted && m.Manager != nil {
					shareLbl := t.TorShareAgain
					if tv.Seeding {
						shareLbl = t.TorStopSharing
					}
					if vivaui.Button(shareLbl).Icon(iconUpload).Outline().XSmall().Clicked() {
						seeding := tv.Seeding
						vivaui.After(func() { m.toggleTorrentShare(dlID, seeding) })
					}
				}
				if m.Manager != nil {
					if vivaui.Button(t.TorCustomLimits).Icon(iconSettings).Outline().XSmall().Clicked() {
						if m.TorLimitsID != dlID {
							m.TorLimitsID = dlID
							m.TorLimitUpKB = strconv.Itoa(max(tv.UpKB, 0))
							m.TorLimitRatio = fmt.Sprintf("%.2f", max(tv.SeedRatio, 0))
							m.TorLimitMins = strconv.Itoa(max(tv.SeedMins, 0))
							m.TorLimitsOpen = true
						} else {
							m.TorLimitsOpen = !m.TorLimitsOpen
						}
					}
				}
			})

			if m.TorLimitsOpen && m.TorLimitsID == dlID && m.Manager != nil {
				vivaui.Row().FillWidth().Gap(8).Pad(8).Radius(7).Background(theme.Background).Border(1, theme.Border).Items(vivaui.Center).Children(func() {
					vivaui.Text(t.SettingsTorUpLimit).FontSize(11).Muted()
					vivaui.TextField(&m.TorLimitUpKB, t.SettingsTorUpLimit, "0").Width(72)
					vivaui.Text(t.SettingsTorSeedRat).FontSize(11).Muted()
					vivaui.TextField(&m.TorLimitRatio, t.SettingsTorSeedRat, "1.0").Width(64)
					vivaui.Text(t.SettingsTorSeedMin).FontSize(11).Muted()
					vivaui.TextField(&m.TorLimitMins, t.SettingsTorSeedMin, "0").Width(64)
					if vivaui.Button(t.Save).ButtonRecipe(softPrimaryButtonRecipe).XSmall().Clicked() {
						upKB, _ := strconv.Atoi(strings.TrimSpace(m.TorLimitUpKB))
						rat, _ := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(m.TorLimitRatio), ",", "."), 64)
						mins, _ := strconv.Atoi(strings.TrimSpace(m.TorLimitMins))
						seedMode := ""
						if rat > 0 || mins > 0 {
							seedMode = "custom"
						}
						vivaui.After(func() {
							if err := m.Manager.SetTorrentLimits(dlID, max(upKB, 0), seedMode, max(rat, 0), max(mins, 0)); err != nil {
								m.ShowErrorToast(err.Error())
							} else {
								m.TorLimitsOpen = false
								m.refreshDetailTorrent()
								m.ShowSuccessToast(t.SettingsSaved)
							}
						})
					}
				})
			}
		}
	})
}

func (m *Model) paintTorrentFilesTab(r RowVM, tv *engine.TorrentView) {
	t := m.T()
	theme := vivaui.PageTheme()
	dlID := r.View.ID

	if tv == nil || tv.NeedMeta || len(tv.Files) == 0 {
		msg := t.SegUnavailable
		if tv != nil && tv.NeedMeta {
			msg = t.TorNeedMetaWait
		}
		vivaui.Column().Grow(1).FillWidth().Center().Children(func() {
			vivaui.Text(msg).FontSize(12).Muted()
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

	vivaui.Column().Grow(1).FillWidth().Gap(6).PadY(4).Children(func() {
		vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
			vivaui.Text(fmt.Sprintf(t.TorFilesSummaryFmt, selCount, len(tv.Files), formatBytes(selBytes, t))).
				FontSize(12).Bold().Grow(1)
		})

		vivaui.Scroll().Scrollbars().Grow(1).FillWidth().Gap(3).Children(func() {
			totalLen := max(tv.Count, len(tv.Files))
			for _, f := range tv.Files {
				if f.Index+1 > totalLen {
					totalLen = f.Index + 1
				}
			}
			for _, f := range tv.Files {
				f := f
				checked := !f.Skip
				vivaui.KeyInt(f.Index)
				vivaui.Row().
					FillWidth().
					Height(28).
					PadX(8).
					Gap(8).
					Radius(5).
					Background(theme.Background).
					Items(vivaui.Center).
					Children(func() {
						if vivaui.Checkbox(&checked, "").Label(f.Path).Changed() && m.Manager != nil {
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
								vivaui.After(func() {
									_ = m.Manager.SetTorrentFiles(dlID, nextSkip)
									m.refreshDetailTorrent()
								})
							}
						}

						nameCol := theme.Foreground
						if f.Skip {
							nameCol = theme.MutedForeground
						}
						maxNameRunes := int(max(vivaui.PageBounds().Width-380, 220) / 7.5)
						dispName := middleEllipsisExt(f.Path, max(maxNameRunes, 24))
						vivaui.Text(dispName).FontSize(12).Color(nameCol).Grow(1).Ellipsis()

						if !f.Skip {
							pBtn := vivaui.Button(torrentPrioLabel(t, f.Prio)).Ghost().XSmall()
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
								vivaui.After(func() {
									_ = m.Manager.SetTorrentPick(dlID, nextPrio, nil, nil)
									m.refreshDetailTorrent()
								})
							}
						} else {
							vivaui.Text(t.TorSkip).FontSize(10).Muted().PadX(6)
						}

						prog := vivaui.Progress(float32(min(max(f.Done, 0), 1))).Width(64).Height(5)
						if f.Done >= 0.999 && !f.Skip {
							prog.Status(vivaui.StatusSuccess)
						}
						vivaui.Text(fmt.Sprintf("%.0f%%", f.Done*100)).FontSize(11).Mono().Muted().Width(36).TextEnd()
						vivaui.Text(formatBytes(f.Size, t)).FontSize(11).Mono().Muted().Width(68).TextEnd()
					})
			}
		})
	})
}

func (m *Model) paintTorrentPeersTab(dlID string, tv *engine.TorrentView) {
	t := m.T()
	theme := vivaui.PageTheme()

	vivaui.Scroll().Scrollbars().Grow(1).FillWidth().Gap(8).PadY(4).Children(func() {
		trCount := 0
		if tv != nil {
			trCount = len(tv.Trackers)
		}
		vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
			vivaui.Text(fmt.Sprintf("%s (%d)", t.TorTrackersHeader, trCount)).FontSize(12).Bold().Grow(1)
			if m.Manager != nil && tv != nil {
				if vivaui.Button(t.TorTrackersEdit).Icon(iconLink).Outline().XSmall().Clicked() {
					if m.TorTrackersOpen && m.TorTrackersID == dlID {
						m.TorTrackersOpen = false
					} else {
						m.TorTrackersID = dlID
						var b strings.Builder
						for ti, tier := range tv.Tiers {
							if ti > 0 {
								b.WriteByte('\n')
							}
							for _, u := range tier {
								b.WriteString(u + "\n")
							}
						}
						m.TorTrackersText = strings.TrimSpace(b.String())
						m.TorTrackersOpen = true
					}
				}
			}
		})
		if m.TorTrackersOpen && m.TorTrackersID == dlID && m.Manager != nil {
			vivaui.Column().FillWidth().Gap(6).Pad(8).Radius(7).Background(theme.Background).Border(1, theme.Border).Children(func() {
				vivaui.TextArea(&m.TorTrackersText, t.TorTrackersEdit, t.TorTrackersPlaceholder).FillWidth().Height(84)
				vivaui.Row().FillWidth().Gap(8).Children(func() {
					vivaui.Spacer()
					if vivaui.Button(t.Cancel).Outline().XSmall().Clicked() {
						m.TorTrackersOpen = false
					}
					if vivaui.Button(t.TorTrackersSave).ButtonRecipe(softPrimaryButtonRecipe).XSmall().Clicked() {
						var tiers [][]string
						var cur []string
						for _, ln := range strings.Split(strings.ReplaceAll(m.TorTrackersText, "\r\n", "\n"), "\n") {
							s := strings.TrimSpace(ln)
							if s == "" {
								if len(cur) > 0 {
									tiers = append(tiers, cur)
									cur = nil
								}
								continue
							}
							cur = append(cur, s)
						}
						if len(cur) > 0 {
							tiers = append(tiers, cur)
						}
						vivaui.After(func() {
							if _, err := m.Manager.SetTorrentTrackers(dlID, tiers); err != nil {
								m.ShowErrorToast(err.Error())
							} else {
								m.TorTrackersOpen = false
								m.refreshDetailTorrent()
								m.ShowSuccessToast(t.TorTrackersSaved)
							}
						})
					}
				})
			})
		}
		if tv == nil || len(tv.Trackers) == 0 {
			vivaui.Text(t.TorNoTrackers).FontSize(11).Muted()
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
				vivaui.KeyInt(1000 + i)
				vivaui.Row().
					FillWidth().
					Height(24).
					PadX(8).
					Gap(8).
					Radius(4).
					Background(theme.Background).
					Items(vivaui.Center).
					Children(func() {
						vivaui.KeyInt(1000 + i)
						trStatus := vivaui.StatusDefault
						if tr.Peers > 0 || tr.Seeders > 0 {
							trStatus = vivaui.StatusSuccess
						} else if tr.Fails > 0 {
							trStatus = vivaui.StatusDanger
						}
						_ = tag.View(fmt.Sprintf("T%d", tr.Tier+1), tag.Spec{Size: tag.Small, Status: trStatus})
						vivaui.Text(tr.URL).FontSize(11).Mono().Grow(1).Ellipsis()
						vivaui.Text(fmt.Sprintf("%d/%d", tr.Seeders, tr.Peers)).FontSize(11).Mono().Muted().Width(48).TextEnd()
						vivaui.Text(statusText).FontSize(11).Color(statusCol).MaxWidth(210).Ellipsis()
					})
			}
		}

		vivaui.Divider().MarginY(2)
		peerCount := 0
		if tv != nil {
			peerCount = len(tv.PeerList)
		}
		vivaui.Text(fmt.Sprintf("%s (%d)", t.TorPeersHeader, peerCount)).FontSize(12).Bold()
		if tv == nil || len(tv.PeerList) == 0 {
			vivaui.Text(t.TorNoPeers).FontSize(11).Muted()
		} else {
			for i, p := range tv.PeerList {
				client := p.Client
				if client == "" {
					client = "BitTorrent"
				}
				vivaui.KeyInt(i)
				vivaui.Row().
					FillWidth().
					Height(24).
					PadX(8).
					Gap(8).
					Radius(4).
					Background(theme.Background).
					Items(vivaui.Center).
					Children(func() {
						vivaui.Text(p.Addr).FontSize(11).Mono().Width(155).Ellipsis()
						vivaui.Text(client).FontSize(11).Grow(1).Ellipsis()
						if p.Marks != "" {
							vivaui.Text(strings.ToUpper(p.Marks)).FontSize(10).Mono().Color(theme.Primary)
						}
						vivaui.Text(fmt.Sprintf("%.0f%%", p.Have*100)).FontSize(11).Mono().Muted().Width(36).TextEnd()
						vivaui.Text("↓ " + formatSpeed(p.Down, t)).FontSize(11).Mono().Color(theme.Success).Width(84).TextEnd()
						vivaui.Text("↑ " + formatSpeed(p.Up, t)).FontSize(11).Mono().Color(theme.Primary).Width(84).TextEnd()
					})
			}
		}
	})
}

func paintSegmentBar(d *vivaui.DrawContext, r RowVM, tv *engine.TorrentView) {
	theme := *d.Theme
	rect := d.Rect
	canvas := d.Canvas
	if rect.Width <= 4 || rect.Height <= 4 {
		return
	}
	canvas.RoundedBorder(rect, 8, 1, d.Fade(theme.Border), d.Fade(theme.Background))
	inner := vivaui.Rect{X: rect.X + 4, Y: rect.Y + 4, Width: max(rect.Width-8, 1), Height: max(rect.Height-8, 1)}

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
			canvas.Fill(vivaui.Rect{X: x, Y: inner.Y, Width: w, Height: inner.Height}, d.Fade(col))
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
			canvas.Rounded(vivaui.Rect{X: inner.X, Y: inner.Y, Width: fillW, Height: inner.Height}, 5, d.Fade(col))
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

		canvas.Fill(vivaui.Rect{X: x0, Y: inner.Y, Width: segW, Height: inner.Height}, d.Fade(theme.Muted))

		segLen := float64(sEnd - sStart + 1)
		done := float64(min(max(sPos-sStart, 0), sEnd-sStart+1))
		doneW := float32(done/segLen) * segW
		if doneW > 0 {
			col := theme.Success
			if sState == "receiving" || sState == "connecting" {
				col = theme.Primary.Mix(theme.Success, 0.45)
			}
			canvas.Fill(vivaui.Rect{X: x0, Y: inner.Y, Width: doneW, Height: inner.Height}, d.Fade(col))
		}

		if sState == "receiving" || sState == "connecting" || sState == "retry" {
			headCol := theme.Primary
			if sState == "retry" {
				headCol = theme.Danger
			}
			headX := min(x0+doneW, x0+segW-3)
			canvas.Fill(vivaui.Rect{X: headX, Y: inner.Y, Width: 3, Height: inner.Height}, d.Fade(headCol))
		}

		if i > 0 && x0 > inner.X+1 {
			canvas.Fill(vivaui.Rect{X: x0 - 0.5, Y: inner.Y, Width: 1, Height: inner.Height}, d.Fade(theme.Background))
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
	theme := vivaui.PageTheme()
	vivaui.Stack().Fill().Background(theme.Background).Children(func() {
		vivaui.Column().Fill().Children(func() {
			m.paintDetailPanel(&m.InspTab, &m.InspChartView, true)
		})

		qrDet := m.QR.Open && m.QR.Detached
		rlDet := m.RefreshLink.Open && m.RefreshLink.Detached
		if qrDet || rlDet {
			scrimCol := gfx.RGBA(15, 23, 42, 0.44)
			if m.Dark {
				scrimCol = gfx.RGBA(4, 7, 14, 0.62)
			}
			vivaui.Overlay(vivaui.OverlaySpec{
				Band:   vivaui.LayerDrag,
				Bounds: vivaui.PageBounds(),
			}).Children(func() {
				vivaui.Row().Fill().Background(scrimCol)
			})
		}
		if rlDet {
			m.paintRefreshLinkModal()
		}
		if qrDet {
			m.paintQRModal()
		}
		vivaui.Toasts(&m.InspToaster)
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
	w, err := desktop.OpenWindow(m.App, cfg, vivaui.PageConfig{
		View:        m.inspectorPage,
		Theme:       &m.ThemeVal,
		Invalidator: m.InspInvalidator,
	})
	if err == nil {
		m.InspectorWindow = w
	}
}
