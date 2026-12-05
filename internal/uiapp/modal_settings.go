package uiapp

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
)

// OpenSettingsModal loads current engine settings and opens the Settings dialog.
func (m *Model) OpenSettingsModal(tab int) {
	s := &m.Settings
	s.Open = true
	s.Tab = tab
	s.Error = ""
	s.LangIdx = LangIndex(m.Lang)
	if m.Manager == nil {
		return
	}
	st := m.Manager.SettingsSnapshot()
	if st.Lang != "" {
		s.LangIdx = LangIndex(st.Lang)
	}
	s.Dir = st.DownloadDir
	s.MaxActive = strconv.Itoa(max(st.MaxActive, 1))
	s.SpeedKB = strconv.Itoa(max(st.SpeedLimitKB, 128))
	s.Conns = ui.SliderState{Value: float32(min(max(st.Conns, 1), 32))}
	s.KeepAwake = st.KeepAwake
	s.ClipMonitor = st.ClipboardMonitor
	s.Tray = st.Tray
	s.AutoUpdate = st.Updates.Check != "off"
	s.SpeedOn = st.SpeedLimitOn

	switch st.Proxy.Mode {
	case "none", "direct":
		s.ProxyMode = 1
	case "manual":
		s.ProxyMode = 2
	default:
		s.ProxyMode = 0
	}
	s.ProxyURL = st.Proxy.URL
	s.ProxyUser = st.Proxy.User
	s.ProxyPass = st.Proxy.Pass

	s.ExtTakeover = st.Browser.Takeover
	s.ExtMinKB = strconv.Itoa(st.Browser.MinKB)
}

func (m *Model) paintSettingsModal(c ui.C) {
	t := m.T()
	theme := c.Theme()

	tabLabel := func(i int) string {
		switch i {
		case 0:
			return t.SettingsTabGeneral
		case 1:
			return t.SettingsTabNetwork
		case 2:
			return t.SettingsTabBrowser
		default:
			return ""
		}
	}
	proxyLabel := func(i int) string {
		switch i {
		case 0:
			return t.ProxySystem
		case 1:
			return t.ProxyDirect
		case 2:
			return t.ProxyManual
		default:
			return ""
		}
	}

	modalH := min(float32(550), max(c.Bounds().Height-48, 340))
	ui.Modal(c, &m.Settings.Open, t.SettingsTitle, ui.ModalSpec{
		Description: t.SettingsDesc,
		Width:       560,
		Height:      modalH,
	}, func() {
		ui.Column(c).Fill().Gap(10).Children(func() {
			ui.Tabs(c, &m.Settings.Tab, tabIndices3, tabLabel).Line()

			if m.Settings.Error != "" {
				ui.Text(c, m.Settings.Error).FontSize(12).Color(theme.Danger)
			}

			ui.Scroll(c).
				Scrollbars().
				Grow(1).
				FillWidth().
				PadSides(2, 12, 16, 2).
				Gap(10).
				Children(func() {
					switch m.Settings.Tab {
					case 0:
						ui.Row(c).FillWidth().Gap(12).Items(ui.Center).Children(func() {
							ui.Text(c, t.SettingsLanguage).FontSize(12).Bold().Width(175)
							if ui.Select(c, &m.Settings.LangIdx, langIndices, langDisplayLabel).
								Label(t.SettingsLanguage).
								Grow(1).
								ListMaxHeight(320).
								Changed() {
								m.SetLanguage(SupportedLanguages[m.Settings.LangIdx].Code)
							}
						})

						ui.Text(c, t.SettingsDefaultDir).FontSize(12).Bold()
						ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
							ui.TextField(c, &m.Settings.Dir, t.SettingsDefaultDir, "Downloads").AutoFocus().Grow(1)
							browseBtn := ui.Button(c, t.AddBrowse).Icon(iconFolder).Outline().Small()
							if hoverScaleIcon(c, browseBtn, 0.12).Clicked() {
								c.After(func() {
									if dir, err := app.OpenDirectory(app.OpenDirectoryOptions{Title: t.SettingsDefaultDirDlg}); err == nil && dir != "" {
										m.Settings.Dir = dir
									}
								})
							}
						})

						ui.Row(c).FillWidth().Gap(16).Items(ui.Center).Children(func() {
							ui.Column(c).Grow(1).Gap(4).Children(func() {
								ui.Text(c, fmt.Sprintf(t.SettingsDefaultConns, int(m.Settings.Conns.Value))).FontSize(12).Bold()
								ui.Slider(c, &m.Settings.Conns).Range(1, 32).Step(1).Label(t.AddThreadsLabel).FillWidth()
							})
							ui.Column(c).Width(150).Gap(4).Children(func() {
								ui.Text(c, t.SettingsMaxActive).FontSize(12).Bold()
								ui.TextField(c, &m.Settings.MaxActive, t.SettingsMaxActive, "6").FillWidth()
							})
						})

						ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
							ui.Text(c, t.SettingsKeepAwake).FontSize(12).Grow(1)
							ui.Switch(c, &m.Settings.KeepAwake, "").Label(t.SettingsKeepAwake).Small()
						})
						ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
							ui.Text(c, t.SettingsTray).FontSize(12).Grow(1)
							ui.Switch(c, &m.Settings.Tray, "").Label(t.SettingsTray).Small()
						})
						ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
							ui.Text(c, t.SettingsClipMon).FontSize(12).Grow(1)
							ui.Switch(c, &m.Settings.ClipMonitor, "").Label(t.SettingsClipMon).Small()
						})
						ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
							ui.Text(c, t.UpdateAutoCheck).FontSize(12).Grow(1)
							ui.Switch(c, &m.Settings.AutoUpdate, "").Label(t.UpdateAutoCheck).Small()
						})

					case 1:
						ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
							ui.Text(c, t.SettingsSpeedLimitOn).FontSize(12).Bold().Grow(1)
							ui.Switch(c, &m.Settings.SpeedOn, "").Label(t.SettingsSpeedLimitOn).Small()
						})
						ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
							ui.Text(c, t.SettingsSpeedLimitKB).FontSize(12).Width(140)
							ui.TextField(c, &m.Settings.SpeedKB, t.SettingsSpeedLimitKB, "1024").Width(140)
						})

						ui.Divider(c).MarginY(4)
						ui.Text(c, t.SettingsProxyHeader).FontSize(12).Bold()
						ui.Choice(c, &m.Settings.ProxyMode, tabIndices3, proxyLabel)

						if m.Settings.ProxyMode == 2 {
							ui.TextField(c, &m.Settings.ProxyURL, t.ProxyAddr, "http://127.0.0.1:8080").FillWidth()
							ui.Row(c).FillWidth().Gap(8).Children(func() {
								ui.TextField(c, &m.Settings.ProxyUser, t.ProxyUser, t.ProxyUser).Grow(1)
								ui.TextField(c, &m.Settings.ProxyPass, t.ProxyPass, t.ProxyPass).Secure().Grow(1)
							})
						}

					case 2:
						statusTxt, statusKind := m.bridgeIndicatorState()
						dotCol := theme.MutedForeground
						switch statusKind {
						case bridgeStateConnected:
							dotCol = theme.Success
						case bridgeStateWarning:
							dotCol = theme.Danger
						}
						ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
							ui.Row(c).Size(8, 8).Radius(4).Background(dotCol)
							ui.Text(c, t.BrowserBridgeStatus+": "+statusTxt).FontSize(12).Bold()
						})
						ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
							ui.Text(c, t.BrowserTakeover).FontSize(12).Grow(1)
							ui.Switch(c, &m.Settings.ExtTakeover, "").Label(t.BrowserTakeover).Small()
						})
						ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
							ui.Text(c, t.BrowserMinKB).FontSize(12).Width(185)
							ui.TextField(c, &m.Settings.ExtMinKB, t.BrowserMinKB, "256").Width(120)
						})
						ui.Paragraph(c, t.BrowserHint, 3).FontSize(11).Muted()
					}
				})
		})
	}, func() {
		if ui.Button(c, t.Cancel).Outline().Clicked() {
			m.Settings.Open = false
			return
		}
		if ui.Button(c, t.Save).ButtonRecipe(softPrimaryButtonRecipe).Transition().Clicked() {
			m.saveSettings()
		}
	})
}

func (m *Model) saveSettings() {
	code := SupportedLanguages[min(max(m.Settings.LangIdx, 0), len(SupportedLanguages)-1)].Code
	m.SetLanguage(code)
	if m.Manager == nil {
		m.Settings.Open = false
		return
	}
	st := m.Manager.SettingsSnapshot()
	st.Lang = code
	st.DownloadDir = strings.TrimSpace(m.Settings.Dir)
	st.Conns = min(max(int(m.Settings.Conns.Value), 1), 32)
	if v, err := strconv.Atoi(strings.TrimSpace(m.Settings.MaxActive)); err == nil && v > 0 {
		st.MaxActive = v
	}
	st.KeepAwake = m.Settings.KeepAwake
	st.ClipboardMonitor = m.Settings.ClipMonitor
	st.Tray = m.Settings.Tray
	if m.Settings.AutoUpdate {
		st.Updates.Check = "on"
	} else {
		st.Updates.Check = "off"
	}
	st.SpeedLimitOn = m.Settings.SpeedOn
	if kb, err := strconv.Atoi(strings.TrimSpace(m.Settings.SpeedKB)); err == nil && kb > 0 {
		st.SpeedLimitKB = kb
	}
	switch m.Settings.ProxyMode {
	case 1:
		st.Proxy.Mode = "none"
	case 2:
		st.Proxy.Mode = "manual"
	default:
		st.Proxy.Mode = "system"
	}
	st.Proxy.URL = strings.TrimSpace(m.Settings.ProxyURL)
	st.Proxy.User = strings.TrimSpace(m.Settings.ProxyUser)
	st.Proxy.Pass = m.Settings.ProxyPass
	st.Browser.Takeover = m.Settings.ExtTakeover
	if kb, err := strconv.Atoi(strings.TrimSpace(m.Settings.ExtMinKB)); err == nil && kb >= 0 {
		st.Browser.MinKB = kb
	}

	if err := m.Manager.ApplySettings(st); err != nil {
		m.Settings.Error = err.Error()
		return
	}
	m.syncSleepGuard(m.Counts[CatActive])
	m.Settings.Open = false
	m.ShowSuccessToast(m.T().SettingsSaved)
}
