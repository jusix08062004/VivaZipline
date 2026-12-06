package uiapp

import (
	"fmt"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/chart"

	"vivazipline/internal/engine"
)

func (m *Model) paintDetailPanel(c ui.C, tabIdx *int, chartView *chart.AreaChartView, detached bool) {
	t := m.T()
	theme := c.Theme()
	r, ok := m.SelectedRow()
	if !ok {
		ui.Column(c).Grow(1).FillHeight().Background(theme.Card).Pad(16).Center().Children(func() {
			ui.Text(c, t.DetailSelectPrompt).FontSize(13).Muted()
		})
		return
	}

	tabLabel := func(i int) string {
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

	ui.Column(c).Fill().Background(theme.Card).Pad(12).Gap(8).Children(func() {
		ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, r.View.Name).FontSize(14).Bold().Ellipsis()
				ui.Text(c, fmt.Sprintf("%s • %s • %s • %s", r.StatusText, r.SizeText, r.SpeedText, r.ThreadText)).
					FontSize(12).
					Color(theme.Foreground.WithAlpha(0.82)).
					Ellipsis()
			})
			if !detached {
				inWinBtn := ui.Button(c, t.DetailInWindow).Icon(iconExternal).Outline().XSmall()
				if hoverScaleIcon(c, inWinBtn, 0.14).Clicked() {
					c.After(func() {
						m.OpenInspectorWindow()
					})
				}
				hideBtn := ui.Button(c, t.DetailHide).Icon(iconCross).Ghost().XSmall().Tooltip(t.DetailHide + shortcutHint("I"))
				if hoverRotateIcon(c, hideBtn, 90).Clicked() {
					m.DetailOpen = false
				}
			}
		})

		ui.Tabs(c, tabIdx, tabIndices3, tabLabel).Line()

		switch *tabIdx {
		case 0:
			ui.Column(c).Grow(1).FillWidth().Gap(8).PadY(4).Children(func() {
				ui.Row(c).FillWidth().Gap(12).Items(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("%s: %s", t.ThreadsPrefix, r.ThreadText)).FontSize(12).Bold()
					ui.Row(c).Size(10, 10).Radius(3).Background(theme.Success)
					ui.Text(c, t.SegDownloaded).FontSize(11).Muted()
					ui.Row(c).Size(10, 10).Radius(3).Background(theme.Primary)
					ui.Text(c, t.SegActive).FontSize(11).Muted()
					ui.Row(c).Size(10, 10).Radius(3).Background(theme.Muted)
					ui.Text(c, t.SegWaiting).FontSize(11).Muted()
					ui.Spacer(c)
					ui.Text(c, fmt.Sprintf(t.SegCountFmt, len(r.View.Segs))).FontSize(11).Mono().Muted()
				})

				ui.Slot(c).FillWidth().Height(48).Draw(func(d *ui.DrawContext) {
					paintSegmentBar(d, r)
				})

				ui.Scroll(c).Scrollbars().Grow(1).FillWidth().Gap(4).Children(func() {
					if len(r.View.Segs) == 0 {
						if r.View.Torrent != nil {
							ui.Text(c, fmt.Sprintf(t.SegTorrentFmt,
								r.View.Torrent.Peers, r.View.Torrent.Seeds, formatSpeed(r.View.Torrent.Up, t), r.View.Torrent.Ratio)).FontSize(12)
						} else if r.View.Kind == "hls" {
							ui.Text(c, fmt.Sprintf(t.SegHLSFmt, r.View.PartsDone, r.View.Parts)).FontSize(12)
						} else {
							ui.Text(c, t.SegUnavailable).FontSize(12).Muted()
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
						ui.Row(c.KeyInt(i)).
							FillWidth().
							Height(24).
							PadX(8).
							Radius(4).
							Background(theme.Background).
							Gap(10).
							Items(ui.Center).
							Children(func() {
								ui.Text(c, fmt.Sprintf("#%02d", i+1)).FontSize(11).Mono().Bold().Width(34)
								ui.Text(c, sState).FontSize(11).Mono().Width(88).Color(theme.Primary)
								ui.Text(c, fmt.Sprintf("%s / %s", formatBytes(done, t), formatBytes(total, t))).FontSize(11).Mono().Muted().Grow(1)
								ui.Text(c, fmt.Sprintf("%.1f%%", pct)).FontSize(11).Mono().Width(48).TextEnd()
							})
					}
				})
			})

		case 1:
			ui.Column(c).Grow(1).FillWidth().Gap(6).PadY(4).Children(func() {
				ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
					ui.Text(c, t.SpeedChartTitle).FontSize(12).Bold()
					ui.Spacer(c)
					ui.Text(c, t.SpeedCurrent+": "+r.SpeedText).FontSize(12).Mono().Color(theme.Primary)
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
				chart.View(c, t.SpeedChartLabel, chartView).Fill().MarginY(4)
			})

		case 2:
			logs := engine.ConnLogs(r.View.ID)
			ui.Scroll(c).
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
						ui.Text(c, t.LogsEmpty).FontSize(12).Muted()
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
						ui.Row(c.KeyInt(i)).FillWidth().Gap(8).Children(func() {
							ui.Text(c, entry.Time.Format("15:04:05")).FontSize(11).Mono().Muted()
							ui.Text(c, entry.Message).FontSize(11).Mono().Color(col).Grow(1)
						})
					}
				})
		}
	})
}

func paintSegmentBar(d *ui.DrawContext, r RowVM) {
	theme := *d.Theme
	rect := d.Rect
	canvas := d.Canvas
	if rect.Width <= 4 || rect.Height <= 4 {
		return
	}
	canvas.RoundedBorder(rect, 8, 1, d.Fade(theme.Border), d.Fade(theme.Background))
	inner := ui.Rect{X: rect.X + 4, Y: rect.Y + 4, Width: max(rect.Width-8, 1), Height: max(rect.Height-8, 1)}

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

func (m *Model) inspectorPage(c ui.C) {
	theme := c.Theme()
	ui.Column(c).Fill().Background(theme.Background).Children(func() {
		m.paintDetailPanel(c, &m.InspTab, &m.InspChartView, true)
	})
}

// OpenInspectorWindow opens an independent native window for the selected download using ui.OpenWindow.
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
		Width:       700,
		Height:      480,
		MinWidth:    500,
		MinHeight:   360,
		Invalidator: m.InspInvalidator,
	}
	w, err := ui.OpenWindow(m.App, cfg, ui.PageConfig{
		View:        m.inspectorPage,
		Theme:       &m.ThemeVal,
		Invalidator: m.InspInvalidator,
	})
	if err == nil {
		m.InspectorWindow = w
	}
}
