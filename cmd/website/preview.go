package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/chart"

	"vivazipline/internal/branding"
)

type demoDownload struct {
	ID        int
	Name      string
	Kind      string // "http", "torrent", "hls"
	Status    string // "downloading", "paused", "completed"
	TotalMB   float32
	DoneMB    float32
	SpeedMBps float32
	BaseSpeed float32
	Conns     int
	SegFill   [16]float32
	Selected  bool
}

func initialDemoDownloads() []demoDownload {
	return []demoDownload{
		{
			ID:        1,
			Name:      "ubuntu-24.04.1-desktop-amd64.iso",
			Kind:      "http",
			Status:    "downloading",
			TotalMB:   5840,
			DoneMB:    3420,
			SpeedMBps: 42.6,
			BaseSpeed: 42.6,
			Conns:     16,
			SegFill:   [16]float32{1, 1, 0.85, 0.72, 1, 0.64, 0.48, 0.91, 1, 0.52, 0.35, 0.78, 0.94, 0.40, 0.61, 0.19},
		},
		{
			ID:        2,
			Name:      "VivaZipline-" + siteVersion + "-android-arm64-v8a.apk",
			Kind:      "http",
			Status:    "completed",
			TotalMB:   20.9,
			DoneMB:    20.9,
			SpeedMBps: 0,
			BaseSpeed: 18.4,
			Conns:     8,
			SegFill:   [16]float32{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		},
		{
			ID:        3,
			Name:      "archlinux-2026.12.01-x86_64.iso.torrent",
			Kind:      "torrent",
			Status:    "downloading",
			TotalMB:   1180,
			DoneMB:    792,
			SpeedMBps: 24.3,
			BaseSpeed: 24.3,
			Conns:     24,
			SegFill:   [16]float32{1, 0.92, 0.81, 1, 0.55, 0.44, 0.96, 0.70, 0.38, 0.88, 0.66, 0.72, 0.25, 0.91, 0.59, 0.49},
		},
		{
			ID:        4,
			Name:      "conference-keynote-4k-hdr.m3u8",
			Kind:      "hls",
			Status:    "paused",
			TotalMB:   1860,
			DoneMB:    820,
			SpeedMBps: 0,
			BaseSpeed: 31.2,
			Conns:     12,
			SegFill:   [16]float32{1, 1, 1, 1, 1, 0.82, 0.65, 0.40, 0.20, 0, 0, 0, 0, 0, 0, 0},
		},
	}
}

func (m *SiteModel) stepDemo(now time.Duration) {
	if m.lastTick == 0 {
		m.lastTick = now
		return
	}
	dt := float32((now - m.lastTick).Seconds())
	if dt < 0.08 {
		return
	}
	if dt > 0.5 {
		dt = 0.5
	}
	m.lastTick = now
	m.tickPhase += dt

	var totalSpeed float32
	anyRunning := false
	for i := range m.demoItems {
		it := &m.demoItems[i]
		if it.Status != "downloading" {
			it.SpeedMBps = 0
			continue
		}
		anyRunning = true
		wave := float32(1.0 + 0.14*((float64(i%3)+1.0)*0.35)*float64(fastSin(m.tickPhase*2.2+float32(i))))
		it.SpeedMBps = it.BaseSpeed * wave
		it.DoneMB += it.SpeedMBps * dt * 1.4
		totalSpeed += it.SpeedMBps
		if it.DoneMB >= it.TotalMB {
			it.DoneMB = it.TotalMB
			it.SpeedMBps = 0
			it.Status = "completed"
			for s := range it.SegFill {
				it.SegFill[s] = 1
			}
			continue
		}
		frac := it.DoneMB / max(it.TotalMB, 1)
		for s := range it.SegFill {
			offset := float32(s%4) * 0.06
			it.SegFill[s] = clamp01(frac*1.12 + offset)
		}
	}

	if anyRunning {
		if len(m.chartSamples) >= 32 {
			copy(m.chartSamples, m.chartSamples[1:])
			m.chartSamples[len(m.chartSamples)-1] = totalSpeed
		} else {
			m.chartSamples = append(m.chartSamples, totalSpeed)
		}
		m.chartVersion++
	}
}

func (m *SiteModel) hasRunningDemo() bool {
	for _, it := range m.demoItems {
		if it.Status == "downloading" {
			return true
		}
	}
	return false
}

func (m *SiteModel) addDemoItem() {
	m.nextDemoID++
	samples := []struct {
		name  string
		kind  string
		size  float32
		speed float32
		conns int
	}{
		{"blender-4.3.2-linux-x64.tar.xz", "http", 365, 29.8, 16},
		{"debian-12.8.0-amd64-netinst.iso.torrent", "torrent", 660, 21.5, 24},
		{"go-1.26.0.windows-amd64.msi", "http", 158, 36.2, 16},
		{"viva-showcase-reel-1080p.m3u8", "hls", 490, 27.4, 12},
	}
	pick := samples[m.nextDemoID%len(samples)]
	item := demoDownload{
		ID:        m.nextDemoID,
		Name:      pick.name,
		Kind:      pick.kind,
		Status:    "downloading",
		TotalMB:   pick.size,
		DoneMB:    pick.size * 0.08,
		SpeedMBps: pick.speed,
		BaseSpeed: pick.speed,
		Conns:     pick.conns,
		SegFill:   [16]float32{0.35, 0.22, 0.12, 0.05, 0.18, 0.09, 0.04, 0, 0.14, 0.07, 0, 0, 0.08, 0, 0, 0},
	}
	m.demoItems = append([]demoDownload{item}, m.demoItems...)
	m.selectedDemoID = item.ID
	m.toaster.Show(m.S().DemoAddedToast, pick.name, ui.ToastSuccess)
}

func (m *SiteModel) paintLiveDemo(c ui.C, wide bool) {
	s := m.S()
	theme := c.Theme()
	chrome := branding.ChromeSurfaceColor(*theme)

	allCount := len(m.demoItems)
	runCount, doneCount, torCount, vidCount := 0, 0, 0, 0
	var aggSpeed float32
	for _, it := range m.demoItems {
		switch it.Status {
		case "downloading":
			runCount++
			aggSpeed += it.SpeedMBps
		case "completed":
			doneCount++
		}
		if it.Kind == "torrent" {
			torCount++
		}
		if it.Kind == "hls" {
			vidCount++
		}
	}

	if m.hasRunningDemo() {
		m.stepDemo(c.Canvas().Now())
		c.Canvas().RequestFrame()
	}

	// Window Frame Container matching desktop VivaZipline chrome
	ui.Column(c).
		FillWidth().
		Radius(14).
		Background(theme.Card).
		Border(1, theme.Border).
		Shadow(gfx.ShadowMD).
		Clip().
		Children(func() {
			// Window Titlebar / Toolbar
			ui.Row(c).
				FillWidth().
				MinHeight(48).
				PadX(14).
				PadY(8).
				Background(chrome).
				Border(1, theme.Border).
				Gap(10).
				Items(ui.Center).
				Children(func() {
					ui.Image(c, branding.UILogoBitmap()).Size(20, 20)
					ui.Text(c, "VivaZipline "+siteVersion).FontSize(13).Bold().Color(theme.Foreground)
					if aggSpeed > 0 {
						ui.Text(c, fmt.Sprintf("%.1f MB/s", aggSpeed)).
							FontSize(11).
							Mono().
							Bold().
							Color(theme.Primary).
							Background(theme.Primary.WithAlpha(0.14)).
							Radius(999).
							PadX(9).
							PadY(3)
					}
					ui.Spacer(c)
					if wide {
						ui.TextField(c, &m.demoQuery, s.DemoSearchHint, s.DemoSearchHint).
							Width(190).
							Small()
					}
					if ui.Button(c, s.DemoAddBtn).Icon(branding.IconPlus).Small().Clicked() {
						c.After(func() { m.addDemoItem() })
					}
					if runCount > 0 {
						if ui.Button(c, s.DemoPauseAll).Icon(branding.IconPause).Outline().Small().Clicked() {
							c.After(func() {
								for i := range m.demoItems {
									if m.demoItems[i].Status == "downloading" {
										m.demoItems[i].Status = "paused"
									}
								}
							})
						}
					} else {
						if ui.Button(c, s.DemoResumeAll).Icon(branding.IconPlay).Outline().Small().Clicked() {
							c.After(func() {
								for i := range m.demoItems {
									if m.demoItems[i].Status == "paused" {
										m.demoItems[i].Status = "downloading"
									}
								}
							})
						}
					}
				})

			// Theme selector strip inside preview so users can preview every app palette
			ui.Row(c).
				FillWidth().
				PadX(14).
				PadY(8).
				Background(theme.Background.Mix(theme.Muted, 0.35)).
				Border(1, theme.Border).
				Gap(8).
				Items(ui.Center).
				Children(func() {
					ui.Text(c, s.DemoActiveTheme+":").FontSize(12).Bold().Muted()
					ui.Flow(c).Grow(1).Gap(6).Children(func() {
						for _, th := range branding.SupportedThemes {
							active := m.ThemeID == th.ID
							label := themeDisplayName(th.ID, m.lang)
							btn := ui.Button(c.Key("demo-th-"+th.ID), label).XSmall()
							if !active {
								btn = btn.Outline()
							}
							if btn.Clicked() {
								next := th.ID
								c.After(func() { m.setTheme(next) })
							}
						}
					})
				})

			// Workspace Body (Sidebar + List/Inspector)
			catNames := []string{s.DemoAll, s.DemoDownloading, s.DemoCompleted, s.DemoTorrents, s.DemoVideo}
			catCounts := []int{allCount, runCount, doneCount, torCount, vidCount}

			buildSidebar := func() {
				for i, label := range catNames {
					idx := i
					active := m.demoCat == idx
					btn := ui.Row(c.Key("cat-"+label)).
						FillWidth().
						Height(32).
						PadX(10).
						Radius(8).
						Items(ui.Center).
						Hit(ui.ID(c), label)
					if active {
						btn = btn.Background(theme.Primary.WithAlpha(0.16))
					}
					btn.Children(func() {
						fg := theme.MutedForeground
						if active {
							fg = theme.Primary
						}
						ui.Text(c, label).FontSize(12).Bold().Color(fg).Grow(1)
						ui.Text(c, fmt.Sprintf("%d", catCounts[idx])).
							FontSize(11).
							Mono().
							Color(fg).
							Background(theme.Muted).
							Radius(999).
							PadX(7).
							PadY(2)
					})
					if btn.Clicked() {
						m.demoCat = idx
					}
				}
			}

			paintRowsAndInspector := func() {
				filtered := m.filteredDemoItems()
				ui.Column(c).FillWidth().Pad(12).Gap(8).Children(func() {
					for i := range filtered {
						it := filtered[i]
						m.paintDemoRow(c, it)
					}
					ui.Divider(c)
					m.paintDemoInspector(c)
				})
			}

			if wide {
				ui.Row(c).FillWidth().Children(func() {
					ui.Column(c).
						Width(196).
						Pad(10).
						Gap(4).
						Background(chrome).
						Border(1, theme.Border).
						Children(buildSidebar)
					ui.Column(c).Grow(1).Children(paintRowsAndInspector)
				})
			} else {
				ui.Column(c).FillWidth().Children(func() {
					ui.Flow(c).FillWidth().Pad(10).Gap(6).Children(func() {
						for i, label := range catNames {
							idx := i
							active := m.demoCat == idx
							btn := ui.Button(c.Key("mcat-"+label), fmt.Sprintf("%s (%d)", label, catCounts[idx])).XSmall()
							if !active {
								btn = btn.Outline()
							}
							if btn.Clicked() {
								m.demoCat = idx
							}
						}
					})
					paintRowsAndInspector()
				})
			}
		})
}

func (m *SiteModel) filteredDemoItems() []demoDownload {
	q := strings.ToLower(strings.TrimSpace(m.demoQuery))
	out := make([]demoDownload, 0, len(m.demoItems))
	for _, it := range m.demoItems {
		matchCat := true
		switch m.demoCat {
		case 1:
			matchCat = it.Status == "downloading"
		case 2:
			matchCat = it.Status == "completed"
		case 3:
			matchCat = it.Kind == "torrent"
		case 4:
			matchCat = it.Kind == "hls"
		}
		if !matchCat {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(it.Name), q) {
			continue
		}
		out = append(out, it)
	}
	return out
}

func (m *SiteModel) paintDemoRow(c ui.C, it demoDownload) {
	s := m.S()
	theme := c.Theme()
	selected := m.selectedDemoID == it.ID

	bg := theme.Background
	borderCol := theme.Border
	if selected {
		bg = theme.Selection.Mix(theme.Card, 0.55)
		borderCol = theme.Primary.WithAlpha(0.7)
	}

	frac := clamp01(it.DoneMB / max(it.TotalMB, 1))
	statusText := s.DemoStatusPause
	statusCol := theme.MutedForeground
	switch it.Status {
	case "downloading":
		statusText = s.DemoStatusRun
		statusCol = theme.Primary
	case "completed":
		statusText = s.DemoStatusDone
		statusCol = theme.Success
	}

	rowBox := ui.Column(c.KeyInt(it.ID)).
		FillWidth().
		Pad(10).
		Gap(6).
		Radius(10).
		Background(bg).
		Border(1, borderCol).
		Hit(ui.ID(c), it.Name)

	rowBox.Children(func() {
		ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
			badge := strings.ToUpper(it.Kind)
			ui.Text(c, badge).
				FontSize(10).
				Mono().
				Bold().
				Color(statusCol).
				Background(statusCol.WithAlpha(0.14)).
				Radius(5).
				PadX(6).
				PadY(2)
			ui.Text(c, it.Name).FontSize(13).Bold().Color(theme.Foreground).Ellipsis().Grow(1)
			ui.Text(c, fmt.Sprintf("%.1f%%", frac*100)).FontSize(12).Mono().Bold().Color(statusCol)

			if it.Status != "completed" {
				ic := branding.IconPlay
				if it.Status == "downloading" {
					ic = branding.IconPause
				}
				if ui.Button(c.Part("toggle"), "").Icon(ic).IconOnly().Outline().XSmall().Clicked() {
					id := it.ID
					c.After(func() {
						for idx := range m.demoItems {
							if m.demoItems[idx].ID == id {
								if m.demoItems[idx].Status == "downloading" {
									m.demoItems[idx].Status = "paused"
								} else if m.demoItems[idx].Status == "paused" {
									m.demoItems[idx].Status = "downloading"
								}
								break
							}
						}
					})
				}
			}
		})

		bar := ui.Progress(c, frac).FillWidth().Height(6)
		if it.Status == "completed" {
			bar = bar.Status(ui.StatusSuccess)
		}

		ui.Row(c).FillWidth().Gap(10).Items(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf("%.1f / %.1f MB", it.DoneMB, it.TotalMB)).FontSize(11).Mono().Muted()
			ui.Text(c, "•").FontSize(11).Muted()
			ui.Text(c, statusText).FontSize(11).Color(statusCol).Bold()
			ui.Spacer(c)
			if it.Status == "downloading" && it.SpeedMBps > 0 {
				remSec := int((it.TotalMB - it.DoneMB) / max(it.SpeedMBps*1.4, 0.1))
				ui.Text(c, fmt.Sprintf("%.1f MB/s • %02d:%02d • %d thr", it.SpeedMBps, remSec/60, remSec%60, it.Conns)).
					FontSize(11).
					Mono().
					Color(theme.Primary)
			} else if it.Status == "completed" {
				ui.Text(c, s.DemoEtaDone).FontSize(11).Color(theme.Success).Bold()
			}
		})
	})

	if rowBox.Clicked() {
		m.selectedDemoID = it.ID
	}
}

func (m *SiteModel) paintDemoInspector(c ui.C) {
	s := m.S()
	theme := c.Theme()

	var sel *demoDownload
	for i := range m.demoItems {
		if m.demoItems[i].ID == m.selectedDemoID {
			sel = &m.demoItems[i]
			break
		}
	}
	if sel == nil && len(m.demoItems) > 0 {
		sel = &m.demoItems[0]
	}
	if sel == nil {
		return
	}

	tabNames := []string{s.DemoTabSegments, s.DemoTabChart, s.DemoTabSpecs}
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Row(c).FillWidth().Gap(10).Items(ui.Center).Children(func() {
			ui.Tabs(c, &m.demoTab, []int{0, 1, 2}, func(i int) string { return tabNames[i] }).Line()
			ui.Spacer(c)
			ui.Text(c, sel.Name).FontSize(11).Mono().Muted().Ellipsis()
		})

		switch m.demoTab {
		case 0:
			ui.Flow(c).FillWidth().Gap(4).Children(func() {
				for i, fill := range sel.SegFill {
					col := theme.Muted
					if fill >= 0.99 {
						col = theme.Success
					} else if fill > 0.05 {
						col = theme.Primary.WithAlpha(0.35 + fill*0.65)
					}
					ui.Column(c.KeyInt(i)).
						Width(48).
						Pad(6).
						Gap(4).
						Radius(6).
						Background(theme.Background).
						Border(1, theme.Border).
						Children(func() {
							ui.Text(c, fmt.Sprintf("#%02d", i+1)).FontSize(10).Mono().Muted()
							ui.Row(c).FillWidth().Height(6).Radius(3).Background(col)
						})
				}
			})

		case 1:
			m.chartView.Chart.Series = []chart.Series{{
				Key:   "speed",
				Label: "Speed (MB/s)",
				Color: theme.Chart[0],
			}}
			m.chartView.Chart.Values = [][]float32{m.chartSamples}
			m.chartView.Chart.Version = m.chartVersion
			chart.View(c, s.DemoTabChart, &m.chartView).FillWidth().Height(140)

		default:
			ui.Flow(c).FillWidth().Gap(10).Children(func() {
				chips := []string{
					fmt.Sprintf("Connections: %d", sel.Conns),
					fmt.Sprintf("Protocol: %s", strings.ToUpper(sel.Kind)),
					"Resumable: Range 206",
					"Hash Check: SHA-256",
				}
				for _, ch := range chips {
					ui.Text(c, ch).
						FontSize(11).
						Mono().
						Color(theme.Foreground).
						Background(theme.Background).
						Border(1, theme.Border).
						Radius(6).
						PadX(10).
						PadY(5)
				}
			})
		}
	})
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func fastSin(x float32) float32 {
	// Periodic triangle/sine-like wave for WebAssembly animation without extra imports
	const twoPi = 6.2831853
	for x > 3.14159265 {
		x -= twoPi
	}
	for x < -3.14159265 {
		x += twoPi
	}
	x2 := x * x
	return x * (1 - x2/6 + (x2*x2)/120)
}
