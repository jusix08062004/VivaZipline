package ui

import (
	"fmt"
	"strings"

	"github.com/vivaui/viva/gfx"
	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/alert"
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
}

// OpenPalette opens the Command Palette (Ctrl+K / Cmd+K) populated with actions, profiles, and downloads.
func (m *Model) OpenPalette() {
	m.Palette.Open = true
	m.Palette.Query = ""
	m.Palette.lastQuery = ""
	m.Palette.Selected = 0
	m.rebuildPalette("")
}

func (m *Model) runPaletteEntry(idx int) {
	if idx < 0 || idx >= len(m.Palette.Entries) {
		return
	}
	act := m.Palette.Entries[idx].Action
	m.Palette.Open = false
	if act != nil {
		vivaui.After(act)
	}
}

func (m *Model) rebuildPalette(query string) {
	t := m.T()
	q := strings.ToLower(strings.TrimSpace(query))
	m.Palette.Entries = m.Palette.Entries[:0]

	addEntry := func(group, label, shortcut string, icon gfx.Icon, act func()) {
		if q != "" && !strings.Contains(strings.ToLower(label), q) && !strings.Contains(strings.ToLower(group), q) {
			return
		}
		m.Palette.Entries = append(m.Palette.Entries, PaletteEntry{
			Group:    group,
			Label:    label,
			Shortcut: shortcut,
			Icon:     icon,
			Action:   act,
		})
	}

	addEntry(t.CmdGroupActions, t.AddLink, shortcutLabel("N"), iconPlus, func() { m.OpenAddModal("", "", "") })
	addEntry(t.CmdGroupActions, t.AddPickTorrent, "", iconLayers, func() { m.pickTorrentFile() })
	addEntry(t.CmdGroupActions, t.GrabSiteTitle, "", iconGlobe, func() { m.OpenGrabModal("") })
	addEntry(t.CmdGroupActions, t.CtxImport, "", iconDownload, func() { m.importLinksDialog() })
	addEntry(t.CmdGroupActions, t.CtxExportJSON, "", iconArchive, func() { m.exportDownloadsDialog("json") })
	addEntry(t.CmdGroupActions, t.CtxExportLinks, "", iconLink, func() { m.exportDownloadsDialog("txt") })
	addEntry(t.CmdGroupActions, t.CtxResumeAll, "", iconPlay, func() {
		if m.Manager != nil {
			go m.Manager.ResumeAll()
		}
	})
	addEntry(t.CmdGroupActions, t.CtxPauseAll, "", iconPause, func() {
		if m.Manager != nil {
			go m.Manager.PauseAll()
		}
	})
	addEntry(t.CmdGroupActions, t.QueueStartAll, "", iconClock, func() {
		if m.Manager != nil {
			go m.Manager.StartAllQueues()
		}
	})
	addEntry(t.CmdGroupActions, t.CtxClearCompleted, "", iconCheckCircle, func() {
		if m.Manager != nil {
			n := m.Manager.ClearCompleted()
			m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
			if n > 0 {
				m.ShowToast(fmt.Sprintf("%s (%d)", t.CtxClearCompleted, n))
			}
		}
	})
	themeToggleLbl := t.ThemeDark
	themeIcon := iconMoon
	if m.Dark {
		themeToggleLbl = t.ThemeLight
		themeIcon = iconSun
	}
	addEntry(t.CmdGroupActions, themeToggleLbl, "", themeIcon, func() { m.ToggleTheme() })
	addEntry(t.CmdGroupActions, t.Settings, shortcutLabel(","), iconSettings, func() { m.OpenSettingsModal(0) })
	addEntry(t.CmdGroupActions, t.CheckUpdates, "", iconRefresh, func() { m.TriggerUpdateCheck(); m.UpdateModalOpen = true })
	addEntry(t.CmdGroupActions, t.AboutTitle, "F1", iconInfo, func() { m.OpenAboutModal() })

	if m.Manager != nil {
		st := m.Manager.SettingsSnapshot()
		addEntry(t.CmdGroupProfiles, t.ProfileHeader+": "+t.ProfileAuto, "", iconActivity, func() { m.setProfilePref("") })
		for _, p := range st.Traffic.Profiles {
			pid, pname := p.ID, p.Name
			if pid == "" || pname == "" {
				continue
			}
			addEntry(t.CmdGroupProfiles, t.ProfileHeader+": "+pname, "", iconActivity, func() { m.setProfilePref(pid) })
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
		addEntry(t.CmdGroupDownloads, name, r.StatusText, iconDownload, func() {
			m.SelectedID = id
			m.DetailOpen = true
			m.ApplyFilter()
			m.refreshDetailTorrent()
		})
	}
	if m.Palette.Selected >= len(m.Palette.Entries) {
		m.Palette.Selected = 0
	}
}

func (m *Model) paintPaletteModal() {
	if !m.Palette.Open {
		return
	}
	t := m.T()
	theme := vivaui.PageTheme()
	w := min(float32(560), max(vivaui.PageBounds().Width-32, 340))
	h := min(float32(460), max(vivaui.PageBounds().Height-64, 280))

	if m.Palette.Query != m.Palette.lastQuery {
		m.Palette.lastQuery = m.Palette.Query
		m.Palette.Selected = 0
		m.rebuildPalette(m.Palette.Query)
	}

	n := len(m.Palette.Entries)
	if n > 0 {
		if vivaui.Shortcut(0, "down") {
			m.Palette.Selected = (m.Palette.Selected + 1) % n
		}
		if vivaui.Shortcut(0, "up") {
			m.Palette.Selected = (m.Palette.Selected - 1 + n) % n
		}
		if vivaui.Shortcut(0, "enter") {
			m.runPaletteEntry(m.Palette.Selected)
			return
		}
	}

	vivaui.Modal(&m.Palette.Open, t.CmdPaletteTitle, vivaui.ModalSpec{
		Width:  w,
		Height: h,
	}, func() {
		vivaui.Column().Fill().Gap(10).Children(func() {
			field := vivaui.TextField(&m.Palette.Query, t.CmdPaletteTitle, t.CmdPaletteHint).
				Icon(iconSearch).
				AutoFocus().
				FillWidth()
			if field.Submitted() && len(m.Palette.Entries) > 0 {
				m.runPaletteEntry(m.Palette.Selected)
				return
			}

			vivaui.Scroll().
				Scrollbars().
				Basis(0).
				Grow(1).
				FillWidth().
				Radius(8).
				Background(theme.Background).
				Border(1, theme.Border).
				Pad(6).
				Gap(2).
				Children(func() {
					if len(m.Palette.Entries) == 0 {
						vivaui.Column().Fill().Center().PadY(24).Children(func() {
							vivaui.Text(t.CmdPaletteEmpty).FontSize(13).Muted()
						})
						return
					}

					lastGroup := ""
					for idx, e := range m.Palette.Entries {
						idx := idx
						e := e
						if e.Group != lastGroup {
							if lastGroup != "" {
								vivaui.Divider().MarginY(3)
							}
							vivaui.Text(e.Group).
								FontSize(11).
								Bold().
								Muted().
								PadX(8).
								PadY(4)
							lastGroup = e.Group
						}

						selected := idx == m.Palette.Selected
						rowBg := gfx.Color{}
						rowFg := theme.Foreground
						iconCol := theme.MutedForeground
						if selected {
							rowBg = theme.Accent
							rowFg = theme.AccentForeground
							iconCol = theme.Primary
						}
						vivaui.KeyInt(idx)
						row := vivaui.Row().
							FillWidth().
							Height(34).
							PadX(8).
							Gap(8).
							Radius(theme.Metrics.RadiusControl).
							Background(rowBg).
							Items(vivaui.Center).
							Transition().
							Hover(vivaui.Look{}.Background(theme.Hover)).
							Pressed(vivaui.Look{}.Background(theme.Muted)).
							Focus(vivaui.Look{}.Ring(2, theme.Ring)).
							HitWith(vivaui.ID(), e.Label, gfx.HitOptions{
								Role:     gfx.RoleOption,
								Selected: selected,
								Cursor:   gfx.PointerCursorHand,
							})
						row.Children(func() {
							vivaui.Icon(e.Icon).Size(15, 15).Shrink(0).Color(iconCol)
							vivaui.Text(e.Label).FontSize(13).Color(rowFg).Grow(1).Ellipsis()
							if e.Shortcut != "" {
								vivaui.Text(e.Shortcut).
									FontSize(11).
									Mono().
									Muted().
									Background(theme.Muted).
									Radius(4).
									PadX(6).
									PadY(2).
									Shrink(0)
							}
						})
						if row.Clicked() {
							m.runPaletteEntry(idx)
						}
					}
				})
		})
	}, nil)
}
