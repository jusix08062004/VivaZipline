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
		m.startProbe(initialURL)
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
			if res.Name != "" {
				m.Add.Name = res.Name
			}
			if res.Dir != "" {
				m.Add.Dir = res.Dir
			}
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

func (m *Model) paintAddModal(c ui.C) {
	t := m.T()
	theme := c.Theme()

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

	ui.Modal(c, &m.Add.Open, t.AddTitle, ui.ModalSpec{
		Description: t.AddDesc,
		Width:       540,
	}, func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			ui.Text(c, t.AddURLLabel).FontSize(12).Bold()
			ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
				urlField := ui.TextField(c, &m.Add.URL, t.AddURLLabel, t.AddURLPlaceholder).
					AutoFocus().
					Grow(1)
				if urlField.Submitted() {
					m.startProbe(m.Add.URL)
				}
				if ui.Button(c, t.AddProbe).Outline().Small().Loading(m.Add.Probing).Disabled(m.Add.Probing).Clicked() {
					m.startProbe(m.Add.URL)
				}
			})

			if m.Add.Probing {
				ui.Row(c).Gap(8).Items(ui.Center).Children(func() {
					ui.Spinner(c)
					ui.Text(c, t.AddProbing).FontSize(12).Muted()
				})
			} else if m.Add.ProbeErr != "" {
				ui.Text(c, m.Add.ProbeErr).FontSize(12).Color(theme.Danger)
			} else if m.Add.StatusNote != "" {
				ui.Text(c, m.Add.StatusNote).FontSize(12).Color(theme.Primary)
			}

			ui.Text(c, t.AddNameLabel).FontSize(12).Bold()
			ui.TextField(c, &m.Add.Name, t.AddNameLabel, t.AddNameHolder).FillWidth()

			ui.Text(c, t.AddDirLabel).FontSize(12).Bold()
			ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
				ui.TextField(c, &m.Add.Dir, t.AddDirLabel, "Downloads").Grow(1)
				browseBtn := ui.Button(c, t.AddBrowse).Icon(iconFolder).Outline().Small()
				if hoverScaleIcon(c, browseBtn, 0.12).Clicked() {
					c.After(func() {
						if dir, err := app.OpenDirectory(app.OpenDirectoryOptions{Title: t.AddDirTitle}); err == nil && dir != "" {
							m.Add.Dir = dir
						}
					})
				}
			})

			if len(m.Add.VarIndices) > 0 {
				ui.Text(c, t.AddQualityLabel).FontSize(12).Bold()
				ui.Select(c, &m.Add.QualityIdx, m.Add.VarIndices, varLabelFn).
					Placeholder(t.AddQualityAuto).
					Label(t.AddQualityLabel).
					FillWidth().
					ListMaxHeight(260)
			}

			ui.Row(c).FillWidth().Gap(14).Items(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(4).Children(func() {
					ui.Text(c, t.AddQueueLabel).FontSize(12).Bold()
					ui.Select(c, &m.Add.QueueIdx, m.Add.QueueIndices, queueLabelFn).
						Label(t.AddQueueLabel).
						FillWidth().
						ListMaxHeight(220)
				})
				ui.Column(c).Width(196).Gap(4).Children(func() {
					ui.Text(c, fmt.Sprintf(t.AddThreadsFmt, int(m.Add.Conns.Value))).FontSize(12).Bold()
					ui.Slider(c, &m.Add.Conns).Range(1, 32).Step(1).Label(t.AddThreadsLabel).FillWidth()
				})
			})
		})
	}, func() {
		if ui.Button(c, t.Cancel).Outline().Clicked() {
			m.Add.Open = false
			return
		}
		if ui.Button(c, t.AddToQueue).Outline().Clicked() {
			m.submitAddModal(false)
			return
		}
		dlNowBtn := ui.Button(c, t.DownloadNow).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Transition()
		if hoverScaleIcon(c, dlNowBtn, 0.12).Clicked() {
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
			}
			if strings.HasPrefix(u, "torrent:") {
				req.Hash = strings.TrimPrefix(u, "torrent:")
			} else {
				req.Magnet = u
			}
			if _, err := m.Manager.AddTorrent(req); err != nil {
				m.Add.ProbeErr = err.Error()
				return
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
