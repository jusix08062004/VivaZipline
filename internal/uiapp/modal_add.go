package uiapp

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"

	"vivazipline/internal/engine"
)

// OpenAddModal opens the "+ Add Link" dialog, auto-filling URL from clipboard when empty.
func (m *Model) OpenAddModal(initialURL, initialName, initialDir string) {
	t := m.T()
	a := &m.Add
	a.Open = true
	a.Probing = false
	a.ProbeErr = ""
	a.StatusNote = ""
	a.Kind = ""
	a.Mime = ""
	a.Size = -1
	a.Variants = nil
	a.VarLabels = nil
	a.VarIndices = nil
	a.QualityIdx = 0
	a.Torrent = nil
	a.TorSkip = nil
	a.TorPrio = nil
	a.TorSeq = false
	a.TorEnds = false

	if m.Manager != nil {
		st := m.Manager.SettingsSnapshot()
		if initialDir == "" {
			initialDir = st.DownloadDir
		}
		a.Conns = ui.SliderState{Value: float32(min(max(st.Conns, 1), 32))}
		a.QueueIDs = []string{""}
		a.QueueNames = []string{t.AddQueueNone}
		a.QueueIndices = []int{0}
		for i, q := range st.Queues {
			a.QueueIDs = append(a.QueueIDs, q.ID)
			a.QueueNames = append(a.QueueNames, m.localizedQueueName(q.ID, q.Name))
			a.QueueIndices = append(a.QueueIndices, i+1)
		}
		a.QueueIdx = 0
	} else {
		a.QueueIDs = []string{""}
		a.QueueNames = []string{t.AddQueueNone}
		a.QueueIndices = []int{0}
		a.Conns = ui.SliderState{Value: 16}
	}

	if initialURL == "" {
		if clip, err := app.ClipboardText(); err == nil {
			if parsed, ok := engine.ParseHTTPURL(clip); ok {
				initialURL = parsed
				a.StatusNote = t.AddClipboardNote
			}
		}
	}
	a.URL = initialURL
	a.Dir = initialDir
	a.Name = initialName

	if initialURL != "" && m.Manager != nil {
		if strings.HasPrefix(initialURL, "torrent:") {
			m.applyTorrentProbe(m.Manager.ProbeTorrentInfo(initialURL), initialName == "")
		} else {
			m.startProbe(initialURL)
		}
	}
}

// OpenLocalTorrentFile parses a local .torrent file and opens the Add modal populated with its file list.
func (m *Model) OpenLocalTorrentFile(filePath string) error {
	if m.Manager == nil {
		return nil
	}
	info, err := m.Manager.OpenTorrentFileInfo(filePath)
	if err != nil {
		return err
	}
	m.OpenAddModal(info.URL, info.Name, info.Dir)
	m.applyTorrentProbe(info, true)
	return nil
}

func (m *Model) pickTorrentFile() {
	t := m.T()
	paths, err := app.OpenFiles(app.OpenFileOptions{
		Title: t.AddPickTorrentDlg,
		Filters: []app.FileFilter{
			{Name: "Torrent (*.torrent)", Pattern: "*.torrent"},
		},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	if !m.Add.Open {
		if err := m.OpenLocalTorrentFile(paths[0]); err != nil {
			m.ShowErrorToast(".torrent: " + err.Error())
		}
		return
	}
	if m.Manager == nil {
		return
	}
	info, oerr := m.Manager.OpenTorrentFileInfo(paths[0])
	if oerr != nil {
		m.Add.ProbeErr = ".torrent: " + oerr.Error()
		return
	}
	m.Add.URL = info.URL
	m.Add.ProbeErr = ""
	m.applyTorrentProbe(info, true)
}

func (m *Model) applyTorrentProbe(info *engine.TorrentProbeInfo, setName bool) {
	if info == nil {
		return
	}
	pt := m.T()
	m.Add.Probing = false
	m.Add.Kind = "torrent"
	if info.Error != "" {
		m.Add.ProbeErr = info.Error
		m.Add.StatusNote = ""
		m.Add.Torrent = nil
		return
	}
	m.Add.ProbeErr = ""
	m.Add.Torrent = info
	m.Add.Size = info.Size
	if (setName || m.Add.Name == "") && info.Name != "" {
		m.Add.Name = info.Name
	}
	if info.Dir != "" {
		m.Add.Dir = info.Dir
	}
	n := info.FileCount
	for _, f := range info.Files {
		if f.Index+1 > n {
			n = f.Index + 1
		}
	}
	m.Add.TorSkip = make([]bool, n)
	m.Add.TorPrio = make([]int8, n)
	for _, f := range info.Files {
		m.Add.TorSkip[f.Index] = f.Skip
		m.Add.TorPrio[f.Index] = f.Prio
	}
	if info.Size > 0 {
		m.Add.StatusNote = fmt.Sprintf(pt.AddSizeFmt, formatBytes(info.Size, pt), "BitTorrent")
	} else {
		m.Add.StatusNote = pt.AddTorrentReady
	}
}

func (m *Model) startProbe(rawURL string) {
	if m.Manager == nil || strings.TrimSpace(rawURL) == "" {
		return
	}
	t := m.T()
	m.Add.Probing = true
	m.Add.ProbeErr = ""
	m.Add.StatusNote = t.AddAnalyzing
	go func(u string) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res := m.Manager.ProbeURL(ctx, u, "", nil)
		m.Post(func() {
			if !m.Add.Open || strings.TrimSpace(m.Add.URL) != strings.TrimSpace(u) {
				return
			}
			pt := m.T()
			m.Add.Probing = false
			if res.Error != "" {
				m.Add.ProbeErr = res.Error
				m.Add.StatusNote = ""
				return
			}
			m.Add.Kind = res.Kind
			m.Add.Mime = res.Mime
			m.Add.Size = res.Size
			if res.URL != "" && res.URL != u {
				m.Add.URL = res.URL
			}
			if res.Name != "" {
				m.Add.Name = res.Name
			}
			if res.Dir != "" {
				m.Add.Dir = res.Dir
			}
			if res.IsTorrent && res.Torrent != nil {
				m.applyTorrentProbe(res.Torrent, true)
				return
			}
			m.Add.Torrent = nil
			m.Add.Variants = res.Variants
			m.Add.VarLabels = make([]string, 0, len(res.Variants))
			m.Add.VarIndices = make([]int, 0, len(res.Variants))
			for i, v := range res.Variants {
				m.Add.VarLabels = append(m.Add.VarLabels, v.Label)
				m.Add.VarIndices = append(m.Add.VarIndices, i)
			}
			m.Add.QualityIdx = 0
			if res.Size > 0 {
				m.Add.StatusNote = fmt.Sprintf(pt.AddSizeFmt, formatBytes(res.Size, pt), res.Mime)
			} else if len(res.Variants) > 0 {
				m.Add.StatusNote = fmt.Sprintf(pt.AddStreamFmt, res.Format, len(res.Variants))
			} else if res.IsTorrent {
				m.Add.StatusNote = pt.AddTorrentReady
			} else {
				m.Add.StatusNote = pt.AddReady
			}
		})
	}(rawURL)
}

func torrentPrioLabel(t *Strings, p int8) string {
	switch {
	case p > 0:
		return t.TorPrioHigh
	case p < 0:
		return t.TorPrioLow
	default:
		return t.TorPrioNormal
	}
}

func cycleTorrentPrio(p int8) int8 {
	switch {
	case p == 0:
		return 1
	case p > 0:
		return -1
	default:
		return 0
	}
}

func (m *Model) paintAddModal() {
	t := m.T()
	theme := ui.PageTheme()

	varLabelFn := func(i int) string {
		if i < 0 || i >= len(m.Add.VarLabels) {
			return ""
		}
		return m.Add.VarLabels[i]
	}
	queueLabelFn := func(i int) string {
		if i < 0 || i >= len(m.Add.QueueNames) {
			return ""
		}
		return m.Add.QueueNames[i]
	}

	rawTrim := strings.TrimSpace(m.Add.URL)
	isTor := m.Add.Torrent != nil || m.Add.Kind == "torrent" || engine.IsMagnet(rawTrim) || strings.HasPrefix(rawTrim, "torrent:")

	spec := ui.ModalSpec{
		Description: t.AddDesc,
		Width:       580,
	}
	if isTor && m.Add.Torrent != nil && !m.Add.Torrent.NeedMeta && len(m.Add.Torrent.Files) > 0 {
		spec.Width = 640
		spec.Height = min(float32(680), max(ui.PageBounds().Height-36, 360))
	} else if isTor {
		spec.Width = 600
	}

	ui.Modal(&m.Add.Open, t.AddTitle, spec, func() {
		paintBody := func() {
			ui.Column().FillWidth().Gap(10).Children(func() {
				ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Text(t.AddURLLabel).FontSize(12).Bold().Grow(1)
					pickBtn := ui.Button(t.AddPickTorrent).Icon(iconFolder).Outline().XSmall().Tooltip(t.AddPickTorrentDlg)
					if hoverScaleIcon(pickBtn, 0.12).Clicked() {
						ui.After(func() { m.pickTorrentFile() })
					}
				})
				ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
					urlField := ui.TextField(&m.Add.URL, t.AddURLLabel, t.AddURLPlaceholder).
						AutoFocus().
						Grow(1)
					if urlField.Submitted() {
						m.startProbe(m.Add.URL)
					}
					if ui.Button(t.AddProbe).Outline().Small().Loading(m.Add.Probing).Disabled(m.Add.Probing).Clicked() {
						m.startProbe(m.Add.URL)
					}
				})

				if m.Add.Probing {
					ui.Row().Gap(8).Items(ui.Center).Children(func() {
						ui.Spinner()
						ui.Text(t.AddProbing).FontSize(12).Muted()
					})
				} else if m.Add.ProbeErr != "" {
					ui.Text(m.Add.ProbeErr).FontSize(12).Color(theme.Danger)
				} else if m.Add.StatusNote != "" {
					ui.Text(m.Add.StatusNote).FontSize(12).Color(theme.Primary)
				}

				if isTor && m.Add.Torrent != nil {
					info := m.Add.Torrent
					ui.Column().
						FillWidth().
						Pad(10).
						Gap(8).
						Radius(9).
						Background(theme.Muted.WithAlpha(0.45)).
						Border(1, theme.Border).
						Children(func() {
							ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
								ui.Icon(iconLayers).Size(14, 14).Color(theme.Primary)
								ui.Text(t.TorMetaTitle).FontSize(12).Bold().Grow(1)
								if info.Pieces > 0 && info.PieceLen > 0 {
									ui.Text(fmt.Sprintf(t.TorPiecesFmt, info.Pieces, formatBytes(info.PieceLen, t))).
										FontSize(11).
										Mono().
										Muted()
								}
								if info.Trackers > 0 {
									ui.Text(fmt.Sprintf(t.TorTrackersFmt, info.Trackers)).
										FontSize(11).
										Color(theme.Foreground.WithAlpha(0.8)).
										Background(theme.Card).
										Border(1, theme.Border).
										Radius(5).
										PadX(6).
										PadY(2)
								}
								if info.Private {
									ui.Text(t.TorPrivate).
										FontSize(10).
										Bold().
										Color(theme.Primary).
										Background(theme.Primary.WithAlpha(0.14)).
										Radius(5).
										PadX(6).
										PadY(2)
								}
							})

							if info.ExistsName != "" {
								ui.Text(fmt.Sprintf(t.TorAlreadyExistsFmt, info.ExistsName)).
									FontSize(11).
									Bold().
									Color(theme.Danger)
							}
							if info.Comment != "" {
								ui.Text(info.Comment).FontSize(11).Muted().Ellipsis()
							}

							if info.NeedMeta {
								ui.Text(t.TorNeedMetaWait).FontSize(11).Muted()
							} else if len(info.Files) > 0 {
								selCount := 0
								var selBytes int64
								for _, f := range info.Files {
									if f.Index < len(m.Add.TorSkip) && !m.Add.TorSkip[f.Index] {
										selCount++
										selBytes += f.Size
									}
								}
								ui.Row().FillWidth().Gap(6).Items(ui.Center).Children(func() {
									ui.Text(fmt.Sprintf(t.TorFilesSummaryFmt, selCount, len(info.Files), formatBytes(selBytes, t))).
										FontSize(11).
										Bold().
										Grow(1)
									if ui.Button(t.TorSelectAll).Ghost().XSmall().Clicked() {
										for _, f := range info.Files {
											if f.Index < len(m.Add.TorSkip) {
												m.Add.TorSkip[f.Index] = false
											}
										}
									}
									if ui.Button(t.TorSelectNone).Ghost().XSmall().Clicked() {
										for _, f := range info.Files {
											if f.Index < len(m.Add.TorSkip) {
												m.Add.TorSkip[f.Index] = true
											}
										}
									}
								})

								ui.Column().
									FillWidth().
									Radius(7).
									Background(theme.Background).
									Border(1, theme.Border).
									Pad(6).
									Gap(4).
									Children(func() {
										for _, f := range info.Files {
											f := f
											if f.Index >= len(m.Add.TorSkip) {
												continue
											}
											checked := !m.Add.TorSkip[f.Index]
											ui.KeyInt(f.Index)
											ui.Row().
												FillWidth().
												MinHeight(26).
												Shrink(0).
												PadX(6).
												Gap(8).
												Radius(5).
												Items(ui.Center).
												Hover(ui.Look{}.Background(theme.Hover)).
												Children(func() {
													if ui.Checkbox(&checked, "").Label(f.Path).Shrink(0).Changed() {
														m.Add.TorSkip[f.Index] = !checked
													}
													ui.Text(f.Path).FontSize(11).Color(theme.Foreground).Grow(1).Ellipsis()
													if checked && f.Index < len(m.Add.TorPrio) {
														ui.Key("prio")
														prio := m.Add.TorPrio[f.Index]
														if ui.Button(torrentPrioLabel(t, prio)).Ghost().XSmall().Shrink(0).Clicked() {
															m.Add.TorPrio[f.Index] = cycleTorrentPrio(prio)
														}
													} else {
														ui.Key("skip")
														ui.Row().Shrink(0).Children(func() {
															ui.Text(t.TorSkip).FontSize(10).Muted().PadX(6)
														})
													}
													ui.Text(formatBytes(f.Size, t)).
														FontSize(11).
														Mono().
														Muted().
														Width(68).
														Shrink(0).
														TextEnd()
												})
										}
									})
							}

							ui.Column().FillWidth().Gap(6).Children(func() {
								ui.Checkbox(&m.Add.TorSeq, t.TorSequential)
								ui.Checkbox(&m.Add.TorEnds, t.TorFirstLast)
							})
						})
				}

				ui.Text(t.AddNameLabel).FontSize(12).Bold()
				ui.TextField(&m.Add.Name, t.AddNameLabel, t.AddNameHolder).FillWidth()

				ui.Text(t.AddDirLabel).FontSize(12).Bold()
				ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.TextField(&m.Add.Dir, t.AddDirLabel, "Downloads").Grow(1)
					browseBtn := ui.Button(t.AddBrowse).Icon(iconFolder).Outline().Small()
					if hoverScaleIcon(browseBtn, 0.12).Clicked() {
						ui.After(func() {
							if dir, err := app.OpenDirectory(app.OpenDirectoryOptions{Title: t.AddDirTitle}); err == nil && dir != "" {
								m.Add.Dir = dir
							}
						})
					}
				})

				if len(m.Add.VarIndices) > 0 {
					ui.Text(t.AddQualityLabel).FontSize(12).Bold()
					ui.Select(&m.Add.QualityIdx, m.Add.VarIndices, varLabelFn).
						Placeholder(t.AddQualityAuto).
						Label(t.AddQualityLabel).
						FillWidth().
						ListMaxHeight(260)
				}

				ui.Row().FillWidth().Gap(14).Items(ui.Center).Children(func() {
					ui.Column().Grow(1).Gap(4).Children(func() {
						ui.Text(t.AddQueueLabel).FontSize(12).Bold()
						ui.Select(&m.Add.QueueIdx, m.Add.QueueIndices, queueLabelFn).
							Label(t.AddQueueLabel).
							FillWidth().
							ListMaxHeight(220)
					})
					if !isTor {
						ui.Column().Width(196).Gap(4).Children(func() {
							ui.Text(fmt.Sprintf(t.AddThreadsFmt, int(m.Add.Conns.Value))).FontSize(12).Bold()
							ui.Slider(&m.Add.Conns).Range(1, 32).Step(1).Label(t.AddThreadsLabel).FillWidth()
						})
					}
				})
			})
		}

		if spec.Height > 0 {
			ui.Scroll().Scrollbars().Fill().PadSides(0, 10, 4, 0).Children(paintBody)
		} else {
			paintBody()
		}
	}, func() {
		if ui.Button(t.Cancel).Outline().Clicked() {
			m.Add.Open = false
			return
		}
		if ui.Button(t.AddToQueue).Outline().Clicked() {
			m.submitAddModal(false)
			return
		}
		dlNowBtn := ui.Button(t.DownloadNow).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Transition()
		if hoverScaleIcon(dlNowBtn, 0.12).Clicked() {
			m.submitAddModal(true)
			return
		}
	})
}

func (m *Model) submitAddModal(startNow bool) {
	u := strings.TrimSpace(m.Add.URL)
	if u == "" {
		m.Add.ProbeErr = m.T().AddErrEmptyURL
		return
	}
	dir := strings.TrimSpace(m.Add.Dir)
	name := strings.TrimSpace(m.Add.Name)
	qID := ""
	if m.Add.QueueIdx >= 0 && m.Add.QueueIdx < len(m.Add.QueueIDs) {
		qID = m.Add.QueueIDs[m.Add.QueueIdx]
	}
	if !startNow && qID == "" {
		qID = "main"
	}
	conns := int(m.Add.Conns.Value)

	if m.Manager != nil {
		st := m.Manager.SettingsSnapshot()
		if dir != "" && st.CategoryFolders && st.DownloadDir != "" && strings.EqualFold(filepath.Clean(dir), filepath.Clean(st.DownloadDir)) {
			dir = ""
		}
		if engine.IsMagnet(u) || strings.HasPrefix(u, "torrent:") {
			req := engine.TorrentAdd{
				Dir:     dir,
				Start:   startNow,
				QueueID: qID,
				Skip:    append([]bool(nil), m.Add.TorSkip...),
				Prio:    append([]int8(nil), m.Add.TorPrio...),
				Seq:     m.Add.TorSeq,
				Ends:    m.Add.TorEnds,
			}
			if strings.HasPrefix(u, "torrent:") {
				req.Hash = strings.TrimPrefix(u, "torrent:")
			} else {
				req.Magnet = u
			}
			d, err := m.Manager.AddTorrent(req)
			if err != nil {
				m.Add.ProbeErr = err.Error()
				return
			}
			if d != nil {
				m.SelectedID = d.ID
				m.DetailOpen = true
				m.refreshDetailTorrent()
			}
		} else {
			req := engine.AddReq{
				URL:     u,
				Name:    name,
				Dir:     dir,
				Start:   startNow,
				QueueID: qID,
			}
			if m.Add.QualityIdx >= 0 && m.Add.QualityIdx < len(m.Add.Variants) {
				v := m.Add.Variants[m.Add.QualityIdx]
				req.Variant = v.Bandwidth
				req.VarRes = v.Resolution
				req.VarCodecs = v.Codecs
				req.VarFPS = v.FrameRate
			}
			d := m.Manager.AddWithConns(req, conns)
			m.SelectedID = d.ID
			m.DetailOpen = true
		}
	}
	m.Add.Open = false
}
