package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/vivaui/viva/app"
	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/alert"
	"github.com/vivaui/viva/ui/skeleton"
	"github.com/vivaui/viva/ui/tag"
	"github.com/vivaui/viva/ui/validate"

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
	a.Cloud = nil
	a.CloudSel = nil
	a.URLField = vivaui.FormFieldState{}
	if a.Alert != nil {
		a.Alert.Reopen()
	}

	if m.Manager != nil {
		st := m.Manager.SettingsSnapshot()
		if initialDir == "" {
			initialDir = st.DownloadDir
		}
		a.Conns = vivaui.SliderState{Value: float32(min(max(st.Conns, 1), 32))}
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
		a.Conns = vivaui.SliderState{Value: 16}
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
			m.Add.Cloud = res.Cloud
			if res.Cloud != nil && len(res.Cloud.Files) > 0 {
				m.Add.CloudSel = make([]bool, len(res.Cloud.Files))
				for i := range m.Add.CloudSel {
					m.Add.CloudSel[i] = true
				}
				m.Add.StatusNote = fmt.Sprintf(pt.AddCloudHeaderFmt, res.Cloud.Service, len(res.Cloud.Files))
				return
			}
			m.Add.CloudSel = nil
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
	theme := vivaui.PageTheme()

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
	isCloud := m.Add.Cloud != nil && len(m.Add.Cloud.Files) > 0

	spec := vivaui.ModalSpec{
		Description: t.AddDesc,
		Width:       580,
	}
	if (isTor && m.Add.Torrent != nil && !m.Add.Torrent.NeedMeta && len(m.Add.Torrent.Files) > 0) || isCloud {
		spec.Width = 640
		spec.Height = min(float32(680), max(vivaui.PageBounds().Height-36, 360))
	} else if isTor {
		spec.Width = 600
	}

	vivaui.Modal(&m.Add.Open, t.AddTitle, spec, func() {
		paintBody := func() {
			vivaui.Column().FillWidth().Gap(10).Children(func() {
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					vivaui.Text(t.AddURLLabel).FontSize(12).Bold().Grow(1)
					pickBtn := vivaui.Button(t.AddPickTorrent).Icon(iconFolder).Outline().XSmall().Tooltip(t.AddPickTorrentDlg)
					if hoverScaleIcon(pickBtn, 0.12).Clicked() {
						vivaui.After(func() { m.pickTorrentFile() })
					}
				})
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					urlField := vivaui.TextField(&m.Add.URL, t.AddURLLabel, t.AddURLPlaceholder).
						Invalid(m.Add.URLField.Invalid).
						AutoFocus().
						Grow(1)
					if urlField.Changed() && m.Add.URLField.Invalid && len(m.URLRules) > 0 {
						validate.Apply(&m.Add.URLField, m.Add.URL, m.URLRules)
					}
					if urlField.Submitted() {
						m.startProbe(m.Add.URL)
					}
					if vivaui.Button(t.AddProbe).Outline().Small().Loading(m.Add.Probing).Disabled(m.Add.Probing).Clicked() {
						m.startProbe(m.Add.URL)
					}
				})
				if m.Add.URLField.Invalid && m.Add.URLField.Error != "" {
					vivaui.Text(m.Add.URLField.Error).FontSize(11).Color(theme.Danger)
				}

				if m.Add.Probing {
					vivaui.Row().Gap(8).Items(vivaui.Center).Children(func() {
						vivaui.Spinner()
						vivaui.Text(t.AddProbing).FontSize(12).Muted()
					})
					if m.Add.Skel1 != nil && m.Add.Skel2 != nil {
						m.Add.Skel1.Reset().Text().Size(260, 12).Radius(4)
						skeleton.View("Probe placeholder 1", m.Add.Skel1)
						m.Add.Skel2.Reset().Text().Size(190, 12).Radius(4)
						skeleton.View("Probe placeholder 2", m.Add.Skel2)
					}
				} else if m.Add.ProbeErr != "" {
					if m.Add.Alert != nil {
						if m.Add.Alert.Closed() {
							m.Add.Alert.Reopen()
						}
						m.Add.Alert.View(alert.Spec{
							Status:      vivaui.StatusDanger,
							Description: m.Add.ProbeErr,
						}).FillWidth()
					} else {
						vivaui.Text(m.Add.ProbeErr).FontSize(12).Color(theme.Danger)
					}
				} else if m.Add.StatusNote != "" {
					vivaui.Text(m.Add.StatusNote).FontSize(12).Color(theme.Primary)
				}

				if isCloud {
					cf := m.Add.Cloud
					selCount := 0
					var selBytes int64
					for i, f := range cf.Files {
						if i < len(m.Add.CloudSel) && m.Add.CloudSel[i] {
							selCount++
							if f.Size > 0 {
								selBytes += f.Size
							}
						}
					}
					vivaui.Column().
						FillWidth().
						Pad(10).
						Gap(8).
						Radius(9).
						Background(theme.Muted.WithAlpha(0.45)).
						Border(1, theme.Border).
						Children(func() {
							vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
								vivaui.Text(fmt.Sprintf(t.TorFilesSummaryFmt, selCount, len(cf.Files), formatBytes(selBytes, t))).
									FontSize(11).Bold().Grow(1)
								if vivaui.Button(t.TorSelectAll).Ghost().XSmall().Clicked() {
									for i := range m.Add.CloudSel {
										m.Add.CloudSel[i] = true
									}
								}
								if vivaui.Button(t.TorSelectNone).Ghost().XSmall().Clicked() {
									for i := range m.Add.CloudSel {
										m.Add.CloudSel[i] = false
									}
								}
							})
							if cf.More {
								vivaui.Text(t.AddCloudMoreNote).FontSize(11).Color(theme.Chart[2])
							}
							vivaui.Column().
								FillWidth().
								Radius(7).
								Background(theme.Background).
								Border(1, theme.Border).
								Pad(6).
								Gap(4).
								Children(func() {
									for i, f := range cf.Files {
										if i >= 200 || i >= len(m.Add.CloudSel) {
											break
										}
										checked := m.Add.CloudSel[i]
										vivaui.KeyInt(i)
										vivaui.Row().
											FillWidth().
											MinHeight(26).
											Shrink(0).
											PadX(6).
											Gap(8).
											Radius(5).
											Items(vivaui.Center).
											Children(func() {
												if vivaui.Checkbox(&checked, "").Label(f.Name).Shrink(0).Changed() {
													m.Add.CloudSel[i] = checked
												}
												vivaui.Text(f.Name).FontSize(11).Color(theme.Foreground).Grow(1).Ellipsis()
												sizeTxt := "—"
												if f.Size >= 0 {
													sizeTxt = formatBytes(f.Size, t)
												}
												vivaui.Text(sizeTxt).FontSize(11).Mono().Muted().Width(68).Shrink(0).TextEnd()
											})
									}
								})
						})
				}

				if isTor && m.Add.Torrent != nil {
					info := m.Add.Torrent
					vivaui.Column().
						FillWidth().
						Pad(10).
						Gap(8).
						Radius(9).
						Background(theme.Muted.WithAlpha(0.45)).
						Border(1, theme.Border).
						Children(func() {
							vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
								vivaui.Icon(iconLayers).Size(14, 14).Color(theme.Primary)
								vivaui.Text(t.TorMetaTitle).FontSize(12).Bold().Grow(1)
								if info.Pieces > 0 && info.PieceLen > 0 {
									vivaui.Text(fmt.Sprintf(t.TorPiecesFmt, info.Pieces, formatBytes(info.PieceLen, t))).
										FontSize(11).
										Mono().
										Muted()
								}
								if info.Trackers > 0 {
									_ = tag.View(fmt.Sprintf(t.TorTrackersFmt, info.Trackers), tag.Spec{
										Size:     tag.Small,
										Outlined: true,
									})
								}
								if info.Private {
									_ = tag.View(t.TorPrivate, tag.Spec{
										Size:   tag.Small,
										Status: vivaui.StatusWarning,
									})
								}
							})

							if info.ExistsName != "" {
								vivaui.Text(fmt.Sprintf(t.TorAlreadyExistsFmt, info.ExistsName)).
									FontSize(11).
									Bold().
									Color(theme.Danger)
							}
							if info.Comment != "" {
								vivaui.Text(info.Comment).FontSize(11).Muted().Ellipsis()
							}

							if info.NeedMeta {
								vivaui.Text(t.TorNeedMetaWait).FontSize(11).Muted()
							} else if len(info.Files) > 0 {
								selCount := 0
								var selBytes int64
								for _, f := range info.Files {
									if f.Index < len(m.Add.TorSkip) && !m.Add.TorSkip[f.Index] {
										selCount++
										selBytes += f.Size
									}
								}
								vivaui.Row().FillWidth().Gap(6).Items(vivaui.Center).Children(func() {
									vivaui.Text(fmt.Sprintf(t.TorFilesSummaryFmt, selCount, len(info.Files), formatBytes(selBytes, t))).
										FontSize(11).
										Bold().
										Grow(1)
									if vivaui.Button(t.TorSelectAll).Ghost().XSmall().Clicked() {
										for _, f := range info.Files {
											if f.Index < len(m.Add.TorSkip) {
												m.Add.TorSkip[f.Index] = false
											}
										}
									}
									if vivaui.Button(t.TorSelectNone).Ghost().XSmall().Clicked() {
										for _, f := range info.Files {
											if f.Index < len(m.Add.TorSkip) {
												m.Add.TorSkip[f.Index] = true
											}
										}
									}
								})

								vivaui.Column().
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
											vivaui.KeyInt(f.Index)
											vivaui.Row().
												FillWidth().
												MinHeight(26).
												Shrink(0).
												PadX(6).
												Gap(8).
												Radius(5).
												Items(vivaui.Center).
												Hover(vivaui.Look{}.Background(theme.Hover)).
												Children(func() {
													if vivaui.Checkbox(&checked, "").Label(f.Path).Shrink(0).Changed() {
														m.Add.TorSkip[f.Index] = !checked
													}
													vivaui.Text(middleEllipsisExt(f.Path, 38)).FontSize(11).Color(theme.Foreground).Grow(1).Ellipsis()
													if checked && f.Index < len(m.Add.TorPrio) {
														vivaui.Key("prio")
														prio := m.Add.TorPrio[f.Index]
														if vivaui.Button(torrentPrioLabel(t, prio)).Ghost().XSmall().Shrink(0).Clicked() {
															m.Add.TorPrio[f.Index] = cycleTorrentPrio(prio)
														}
													} else {
														vivaui.Key("skip")
														vivaui.Row().Shrink(0).Children(func() {
															vivaui.Text(t.TorSkip).FontSize(10).Muted().PadX(6)
														})
													}
													vivaui.Text(formatBytes(f.Size, t)).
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

							vivaui.Column().FillWidth().Gap(6).Children(func() {
								vivaui.Checkbox(&m.Add.TorSeq, t.TorSequential)
								vivaui.Checkbox(&m.Add.TorEnds, t.TorFirstLast)
							})
						})
				}

				vivaui.Text(t.AddNameLabel).FontSize(12).Bold()
				vivaui.TextField(&m.Add.Name, t.AddNameLabel, t.AddNameHolder).FillWidth()

				vivaui.Text(t.AddDirLabel).FontSize(12).Bold()
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					vivaui.TextField(&m.Add.Dir, t.AddDirLabel, "Downloads").Grow(1)
					browseBtn := vivaui.Button(t.AddBrowse).Icon(iconFolder).Outline().Small()
					if hoverScaleIcon(browseBtn, 0.12).Clicked() {
						vivaui.After(func() {
							if dir, err := app.OpenDirectory(app.OpenDirectoryOptions{Title: t.AddDirTitle}); err == nil && dir != "" {
								m.Add.Dir = dir
							}
						})
					}
				})

				if len(m.Add.VarIndices) > 0 {
					vivaui.Text(t.AddQualityLabel).FontSize(12).Bold()
					vivaui.Select(&m.Add.QualityIdx, m.Add.VarIndices, varLabelFn).
						Placeholder(t.AddQualityAuto).
						Label(t.AddQualityLabel).
						FillWidth().
						ListMaxHeight(260)
				}

				vivaui.Row().FillWidth().Gap(14).Items(vivaui.Center).Children(func() {
					vivaui.Column().Grow(1).Gap(4).Children(func() {
						vivaui.Text(t.AddQueueLabel).FontSize(12).Bold()
						vivaui.Select(&m.Add.QueueIdx, m.Add.QueueIndices, queueLabelFn).
							Label(t.AddQueueLabel).
							FillWidth().
							ListMaxHeight(220)
					})
					if !isTor {
						vivaui.Column().Width(196).Gap(4).Children(func() {
							vivaui.Text(fmt.Sprintf(t.AddThreadsFmt, int(m.Add.Conns.Value))).FontSize(12).Bold()
							vivaui.Slider(&m.Add.Conns).Range(1, 32).Step(1).Label(t.AddThreadsLabel).FillWidth()
						})
					}
				})
			})
		}

		if spec.Height > 0 {
			vivaui.Scroll().Scrollbars().Fill().PadSides(0, 10, 4, 0).Children(paintBody)
		} else {
			paintBody()
		}
	}, func() {
		if vivaui.Button(t.Cancel).Outline().Clicked() {
			m.Add.Open = false
			return
		}
		if vivaui.Button(t.AddToQueue).Outline().Clicked() {
			m.submitAddModal(false)
			return
		}
		dlNowBtn := vivaui.Button(t.DownloadNow).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Transition()
		if hoverScaleIcon(dlNowBtn, 0.12).Clicked() {
			m.submitAddModal(true)
			return
		}
	})
}

func (m *Model) submitAddModal(startNow bool) {
	u := strings.TrimSpace(m.Add.URL)
	if len(m.URLRules) > 0 && !validate.Apply(&m.Add.URLField, u, m.URLRules) {
		m.Add.ProbeErr = m.Add.URLField.Error
		return
	}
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
		if m.Add.Cloud != nil && len(m.Add.Cloud.Files) > 0 {
			var idx []int
			for i, sel := range m.Add.CloudSel {
				if sel {
					idx = append(idx, i)
				}
			}
			if len(idx) == 0 {
				m.Add.ProbeErr = m.T().GrabErrNoSelection
				return
			}
			req := engine.AddReq{
				URL:     u,
				Name:    name,
				Dir:     dir,
				Start:   startNow,
				QueueID: qID,
			}
			if len(idx) == len(m.Add.Cloud.Files) {
				idx = nil
			}
			go func() {
				dls, err := m.Manager.AddCloudFolderSelection(context.Background(), u, req, idx)
				m.Post(func() {
					if err != nil {
						m.ShowErrorToast(err.Error())
						return
					}
					if len(dls) > 0 && dls[0] != nil {
						m.SelectedID = dls[0].ID
						m.DetailOpen = true
					}
					m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
				})
			}()
			m.Add.Open = false
			return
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
