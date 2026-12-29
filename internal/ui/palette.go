package ui

import (
	"fmt"
	"strings"

	"github.com/vivaui/viva/gfx"
	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/alert"
	"github.com/vivaui/viva/ui/command"
	"github.com/vivaui/viva/ui/inputnumber"
	"github.com/vivaui/viva/ui/inputtag"
	"github.com/vivaui/viva/ui/popconfirm"
	"github.com/vivaui/viva/ui/skeleton"
	"github.com/vivaui/viva/ui/statistic"
	"github.com/vivaui/viva/ui/togglegroup"
	"github.com/vivaui/viva/ui/validate"

	"vivazipline/internal/engine"
)

func (m *Model) initExtraControls() {
	m.SpeedStat = statistic.New()
	m.DeletePop = popconfirm.New()
	m.ChangelogSkel1 = skeleton.New()
	m.ChangelogSkel2 = skeleton.New()
	m.Add.Alert = alert.New()
	m.Add.Skel1 = skeleton.New()
	m.Add.Skel2 = skeleton.New()
	m.Grab.Alert = alert.New()
	m.Grab.Skel1 = skeleton.New()
	m.Grab.Skel2 = skeleton.New()
	m.Grab.ScopeGroup = togglegroup.New()
	m.Grab.Depth = 1
	m.Grab.DepthInput = inputnumber.New().Min(0).Max(6).Step(1).Precision(0)
	m.Grab.MaxPages = 150
	m.Grab.MaxPgInput = inputnumber.New().Min(1).Max(5000).Step(10).Precision(0)
	m.Settings.SkipSitesInput = inputtag.New()
	m.DetailConnsInput = inputnumber.New().Min(1).Max(32).Step(1).Precision(0)
	m.DetailConnsVal = 16

	m.URLRules = []validate.Rule{
		func(v string) string {
			s := strings.TrimSpace(v)
			if s == "" {
				return m.T().AddErrEmptyURL
			}
			low := strings.ToLower(s)
			if strings.HasPrefix(low, "magnet:?") || strings.HasPrefix(low, "torrent:") {
				return ""
			}
			if _, ok := engine.ParseHTTPURL(s); !ok {
				return m.T().AddErrInvalidURL
			}
			return ""
		},
	}

	m.Palette.Cmd = command.State{
		Filter: func(query string) {
			m.rebuildPalette(query)
		},
		Choose: func(idx int) {
			if idx >= 0 && idx < len(m.Palette.Entries) {
				act := m.Palette.Entries[idx].Action
				m.Palette.Open = false
				if act != nil {
					vivaui.After(act)
				}
			}
		},
	}
}

// OpenPalette opens the Command Palette (Ctrl+K / Cmd+K) populated with actions, profiles, and downloads.
func (m *Model) OpenPalette() {
	m.Palette.Open = true
	m.Palette.Cmd.Query = ""
	m.Palette.Cmd.Selected = 0
	m.rebuildPalette("")
}

func (m *Model) rebuildPalette(query string) {
	t := m.T()
	q := strings.ToLower(strings.TrimSpace(query))
	cmd := &m.Palette.Cmd
	cmd.Clear()
	cmd.Options = command.Options{
		Placeholder: t.CmdPaletteHint,
		Hint:        t.CmdPaletteEmpty,
		Layer:       24,
	}.Dialog()
	m.Palette.Entries = m.Palette.Entries[:0]

	addEntry := func(group, label, shortcut string, act func()) {
		if q != "" && !strings.Contains(strings.ToLower(label), q) && !strings.Contains(strings.ToLower(group), q) {
			return
		}
		m.Palette.Entries = append(m.Palette.Entries, PaletteEntry{
			Group:    group,
			Label:    label,
			Shortcut: shortcut,
			Action:   act,
		})
	}

	addEntry(t.CmdGroupActions, t.AddLink, shortcutLabel("N"), func() { m.OpenAddModal("", "", "") })
	addEntry(t.CmdGroupActions, t.AddPickTorrent, "", func() { m.pickTorrentFile() })
	addEntry(t.CmdGroupActions, t.GrabSiteTitle, "", func() { m.OpenGrabModal("") })
	addEntry(t.CmdGroupActions, t.CtxImport, "", func() { m.importLinksDialog() })
	addEntry(t.CmdGroupActions, t.CtxExportJSON, "", func() { m.exportDownloadsDialog("json") })
	addEntry(t.CmdGroupActions, t.CtxExportLinks, "", func() { m.exportDownloadsDialog("txt") })
	addEntry(t.CmdGroupActions, t.CtxResumeAll, "", func() {
		if m.Manager != nil {
			go m.Manager.ResumeAll()
		}
	})
	addEntry(t.CmdGroupActions, t.CtxPauseAll, "", func() {
		if m.Manager != nil {
			go m.Manager.PauseAll()
		}
	})
	addEntry(t.CmdGroupActions, t.QueueStartAll, "", func() {
		if m.Manager != nil {
			go m.Manager.StartAllQueues()
		}
	})
	addEntry(t.CmdGroupActions, t.CtxClearCompleted, "", func() {
		if m.Manager != nil {
			n := m.Manager.ClearCompleted()
			m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
			if n > 0 {
				m.ShowToast(fmt.Sprintf("%s (%d)", t.CtxClearCompleted, n))
			}
		}
	})
	themeToggleLbl := t.ThemeDark
	if m.Dark {
		themeToggleLbl = t.ThemeLight
	}
	addEntry(t.CmdGroupActions, themeToggleLbl, "", func() { m.ToggleTheme() })
	addEntry(t.CmdGroupActions, t.Settings, shortcutLabel(","), func() { m.OpenSettingsModal(0) })
	addEntry(t.CmdGroupActions, t.CheckUpdates, "", func() { m.TriggerUpdateCheck(); m.UpdateModalOpen = true })
	addEntry(t.CmdGroupActions, t.AboutTitle, "F1", func() { m.OpenAboutModal() })

	if m.Manager != nil {
		st := m.Manager.SettingsSnapshot()
		addEntry(t.CmdGroupProfiles, t.ProfileHeader+": "+t.ProfileAuto, "", func() { m.setProfilePref("") })
		for _, p := range st.Traffic.Profiles {
			pid, pname := p.ID, p.Name
			if pid == "" || pname == "" {
				continue
			}
			addEntry(t.CmdGroupProfiles, t.ProfileHeader+": "+pname, "", func() { m.setProfilePref(pid) })
		}
	}

	limit := 0
	for _, r := range m.AllRows {
		if limit >= 12 {
			break
		}
		id, name := r.View.ID, r.View.Name
		if name == "" {
			name = r.View.URL
		}
		if q != "" && !strings.Contains(strings.ToLower(name), q) && !strings.Contains(strings.ToLower(r.View.URL), q) {
			continue
		}
		limit++
		addEntry(t.CmdGroupDownloads, name, r.StatusText, func() {
			m.SelectedID = id
			m.DetailOpen = true
			m.ApplyFilter()
			m.refreshDetailTorrent()
		})
	}

	lastGroup := ""
	itemIdx := 0
	for _, e := range m.Palette.Entries {
		if e.Group != lastGroup {
			cmd.Group(e.Group)
			lastGroup = e.Group
		}
		cmd.Results = append(cmd.Results, command.Result{
			ID:       gfx.Item(itemIdx + 100),
			Label:    e.Label,
			Shortcut: e.Shortcut,
		})
		itemIdx++
	}
	if len(m.Palette.Entries) == 0 {
		cmd.Empty(t.CmdPaletteEmpty)
	}
}

func (m *Model) paintPaletteModal() {
	if !m.Palette.Open {
		return
	}
	t := m.T()
	w := min(float32(560), max(vivaui.PageBounds().Width-32, 340))
	h := min(float32(430), max(vivaui.PageBounds().Height-64, 260))
	bodyH := max(h-92, 200)

	vivaui.Modal(&m.Palette.Open, t.CmdPaletteTitle, vivaui.ModalSpec{
		Width:        w,
		Height:       h,
		InitialFocus: m.Palette.Cmd.InputID(),
	}, func() {
		m.Palette.Cmd.View(t.CmdPaletteTitle).FillWidth().Height(bodyH)
	}, nil)
}
