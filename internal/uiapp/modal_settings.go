package uiapp

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"vivazipline/internal/engine"
)

func categoryRuleVMs(cats []engine.Category) []CategoryRuleVM {
	if len(cats) == 0 {
		cats = engine.DefaultCategories()
	}
	out := make([]CategoryRuleVM, len(cats))
	for i, c := range cats {
		out[i] = CategoryRuleVM{
			Name: c.Name,
			Exts: strings.Join(c.Exts, " "),
		}
	}
	return out
}

// OpenSettingsModal loads current engine settings and opens the Settings dialog.
func (m *Model) OpenSettingsModal(tab int) {
	s := &m.Settings
	s.Open = true
	s.Tab = tab
	s.Error = ""
	s.LangIdx = LangIndex(m.Lang)
	s.ThemeIdx = ThemeIndex(m.ThemeID)
	s.IconIdx = AppIconIndex(m.IconID)
	s.FontIdx = FontIndex(m.FontID)
	if m.Manager == nil {
		return
	}
	st := m.Manager.SettingsSnapshot()
	if st.Lang != "" {
		s.LangIdx = LangIndex(st.Lang)
	}
	if norm := NormalizeThemeID(st.Theme); norm != "" {
		s.ThemeIdx = ThemeIndex(norm)
	}
	if st.Icon != "" {
		s.IconIdx = AppIconIndex(st.Icon)
	}
	if st.Font != "" {
		s.FontIdx = FontIndex(st.Font)
	}
	s.Dir = st.DownloadDir
	s.MaxActive = strconv.Itoa(max(st.MaxActive, 1))
	s.SpeedKB = strconv.Itoa(max(st.SpeedLimitKB, 128))
	s.Conns = ui.SliderState{Value: float32(min(max(st.Conns, 1), 32))}
	s.KeepAwake = st.KeepAwake
	s.ClipMonitor = st.ClipboardMonitor
	s.Tray = st.Tray
	s.Autostart = st.Autostart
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

	s.ExtEnabled = st.Browser.IsEnabled()
	s.ExtAutoStart = st.Browser.IsAutoStart()
	s.ExtTakeover = st.Browser.Takeover
	s.ExtMinKB = strconv.Itoa(st.Browser.MinKB)
	s.CategoryFolders = st.CategoryFolders
	s.CatRows = categoryRuleVMs(st.Categories)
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
		case 3:
			return t.SettingsTabGroups
		default:
			return ""
		}
	}
	themeLabel := func(i int) string {
		if i < 0 || i >= len(SupportedThemes) {
			return ""
		}
		switch SupportedThemes[i].ID {
		case "dark":
			return t.ThemeDark
		case "ocean":
			return t.ThemeOcean
		case "emerald":
			return t.ThemeEmerald
		case "sunset":
			return t.ThemeSunset
		case "nord":
			return t.ThemeNord
		default:
			return t.ThemeLight
		}
	}

	iconPresetName := func(id string) string {
		switch id {
		case "auto":
			return t.IconAuto
		case "light":
			return t.ThemeLight
		case "dark":
			return t.ThemeDark
		case "ocean":
			return t.ThemeOcean
		case "emerald":
			return t.ThemeEmerald
		case "sunset":
			return t.ThemeSunset
		case "classic":
			return t.IconClassic
		default:
			return id
		}
	}

	fontLabel := func(i int) string {
		if i < 0 || i >= len(SupportedFonts) {
			return ""
		}
		if SupportedFonts[i].ID == "system" {
			return t.FontSystem
		}
		return SupportedFonts[i].Label
	}

	modalH := min(float32(640), max(c.Bounds().Height-48, 340))
	ui.Modal(c, &m.Settings.Open, t.SettingsTitle, ui.ModalSpec{
		Description: t.SettingsDesc,
		Width:       580,
		Height:      modalH,
	}, func() {
		ui.Column(c).Fill().Gap(10).Children(func() {
			ui.Tabs(c, &m.Settings.Tab, tabIndices4, tabLabel).Line()

			if m.Settings.Error != "" {
				ui.Text(c, m.Settings.Error).FontSize(12).Color(theme.Danger)
			}

			ui.Scroll(c).
				Scrollbars().
				Grow(1).
				FillWidth().
				PadSides(2, 12, 12, 2).
				Gap(8).
				Children(func() {
					switch m.Settings.Tab {
					case 0:
						ui.Row(c).FillWidth().Gap(10).Items(ui.Center).Children(func() {
							ui.Column(c).Grow(1).Gap(4).Children(func() {
								ui.Text(c, t.SettingsLanguage).FontSize(12).Bold()
								if ui.Select(c, &m.Settings.LangIdx, langIndices, langDisplayLabel).
									Label(t.SettingsLanguage).
									FillWidth().
									ListMaxHeight(320).
									Changed() {
									m.SetLanguage(SupportedLanguages[m.Settings.LangIdx].Code)
								}
							})
							ui.Column(c).Grow(1).Gap(4).Children(func() {
								ui.Text(c, t.ThemeLabel).FontSize(12).Bold()
								if ui.Select(c, &m.Settings.ThemeIdx, themeIndices, themeLabel).
									Label(t.ThemeLabel).
									FillWidth().
									ListMaxHeight(260).
									Changed() {
									m.ApplyTheme(SupportedThemes[m.Settings.ThemeIdx].ID)
								}
							})
							ui.Column(c).Grow(1).Gap(4).Children(func() {
								ui.Text(c, t.FontLabel).FontSize(12).Bold()
								if ui.Select(c, &m.Settings.FontIdx, fontIndices, fontLabel).
									Label(t.FontLabel).
									FillWidth().
									ListMaxHeight(240).
									Changed() {
									m.ApplyFont(SupportedFonts[m.Settings.FontIdx].ID)
								}
							})
						})

						ui.Column(c).FillWidth().Gap(4).Children(func() {
							ui.Text(c, t.IconLabel).FontSize(12).Bold()
							ui.Row(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
								activeIcon := NormalizeAppIconID(m.IconID)
								for idx, preset := range SupportedAppIcons {
									preset := preset
									chosen := activeIcon == preset
									borderCol := theme.Border
									bgCol := theme.Card
									if chosen {
										borderCol = theme.Primary
										bgCol = theme.Accent.WithAlpha(0.55)
									}
									lbl := iconPresetName(preset)
									chip := ui.Row(c.Key("icon-"+preset)).
										Size(32, 32).
										Radius(7).
										Background(bgCol).
										Border(1.5, borderCol).
										Center().
										Transition().
										Hover(ui.Look{}.Background(theme.Hover).Border(theme.Primary)).
										HitWith(ui.ID(c), lbl, gfx.HitOptions{
											Role:     gfx.RoleButton,
											Selected: chosen,
											Cursor:   gfx.PointerCursorHand,
										}).
										Tooltip(lbl)
									chip.Children(func() {
										previewDark := m.Dark
										if preset == "light" {
											previewDark = false
										} else if preset == "dark" {
											previewDark = true
										}
										ui.Image(c, AppIconBitmapForPreset(preset, previewDark)).Size(22, 22).Radius(4)
									})
									if chip.Clicked() {
										m.Settings.IconIdx = idx
										m.ApplyAppIcon(preset)
									}
								}
								ui.Text(c, iconPresetName(activeIcon)).
									FontSize(12).
									Color(theme.Foreground.WithAlpha(0.82)).
									PadX(6).
									Grow(1).
									Ellipsis()
							})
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
						ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
							ui.Text(c, t.SettingsAutostart).FontSize(12).Grow(1)
							ui.Switch(c, &m.Settings.Autostart, "").Label(t.SettingsAutostart).Small()
						})
						ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
							ui.Text(c, t.SettingsAutoGroup).FontSize(12).Grow(1)
							ui.Switch(c, &m.Settings.CategoryFolders, "").Label(t.SettingsAutoGroup).Small()
						})

					case 1:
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
							ui.Text(c, t.BrowserExtEnabled).FontSize(12).Grow(1)
							ui.Switch(c, &m.Settings.ExtEnabled, "").Label(t.BrowserExtEnabled).Small()
						})
						ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
							ui.Text(c, t.BrowserAutoStart).FontSize(12).Grow(1)
							ui.Switch(c, &m.Settings.ExtAutoStart, "").Label(t.BrowserAutoStart).Small()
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

					case 3:
						ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
							ui.Text(c, t.SettingsAutoGroup).FontSize(12).Bold().Grow(1)
							ui.Switch(c, &m.Settings.CategoryFolders, "").Label(t.SettingsAutoGroup).Small()
						})
						ui.Paragraph(c, t.SettingsAutoGroupHint, 3).FontSize(11).Muted()
						ui.Divider(c).MarginY(4)
						ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
							ui.Text(c, t.SettingsGroupFolders).FontSize(12).Bold().Grow(1)
							resetBtn := ui.Button(c, t.SettingsResetGroups).Icon(iconRefresh).Outline().XSmall()
							if hoverScaleIcon(c, resetBtn, 0.14).Clicked() {
								m.Settings.CatRows = categoryRuleVMs(engine.DefaultCategories())
							}
						})
						for i := range m.Settings.CatRows {
							row := &m.Settings.CatRows[i]
							ui.Row(c.KeyInt(i)).FillWidth().Gap(8).Items(ui.Start).Children(func() {
								ui.TextField(c, &row.Name, fmt.Sprintf("Folder %d", i+1), "Folder").Width(140)
								ui.TextArea(c, &row.Exts, fmt.Sprintf("Extensions %d", i+1), "zip rar 7z").Grow(1).Height(48)
							})
						}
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
	prevAutostart := st.Autostart
	prevTray := st.Tray
	st.Lang = code
	if m.Settings.ThemeIdx >= 0 && m.Settings.ThemeIdx < len(SupportedThemes) {
		st.Theme = SupportedThemes[m.Settings.ThemeIdx].ID
	}
	if m.Settings.IconIdx >= 0 && m.Settings.IconIdx < len(SupportedAppIcons) {
		st.Icon = SupportedAppIcons[m.Settings.IconIdx]
	}
	if m.Settings.FontIdx >= 0 && m.Settings.FontIdx < len(SupportedFonts) {
		st.Font = SupportedFonts[m.Settings.FontIdx].ID
	}
	st.DownloadDir = strings.TrimSpace(m.Settings.Dir)
	st.Conns = min(max(int(m.Settings.Conns.Value), 1), 32)
	if v, err := strconv.Atoi(strings.TrimSpace(m.Settings.MaxActive)); err == nil && v > 0 {
		st.MaxActive = v
	}
	st.KeepAwake = m.Settings.KeepAwake
	st.CategoryFolders = m.Settings.CategoryFolders
	if len(m.Settings.CatRows) > 0 {
		cats := make([]engine.Category, 0, len(m.Settings.CatRows))
		for _, r := range m.Settings.CatRows {
			name := strings.TrimSpace(r.Name)
			if name == "" {
				continue
			}
			fields := strings.FieldsFunc(r.Exts, func(ch rune) bool {
				return ch == ' ' || ch == ',' || ch == ';' || ch == '\t'
			})
			exts := make([]string, 0, len(fields))
			for _, f := range fields {
				ext := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(f)), ".")
				if ext != "" {
					exts = append(exts, ext)
				}
			}
			cats = append(cats, engine.Category{Name: name, Exts: exts})
		}
		if len(cats) > 0 {
			st.Categories = cats
		}
	}
	st.ClipboardMonitor = m.Settings.ClipMonitor
	st.Tray = m.Settings.Tray
	st.Autostart = m.Settings.Autostart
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
	extEn := m.Settings.ExtEnabled
	extAuto := m.Settings.ExtAutoStart
	st.Browser.Enabled = &extEn
	st.Browser.AutoStart = &extAuto
	st.Browser.Takeover = m.Settings.ExtTakeover
	if kb, err := strconv.Atoi(strings.TrimSpace(m.Settings.ExtMinKB)); err == nil && kb >= 0 {
		st.Browser.MinKB = kb
	}

	if err := m.Manager.ApplySettings(st); err != nil {
		m.Settings.Error = err.Error()
		return
	}
	if st.Autostart || st.Autostart != prevAutostart || st.Tray != prevTray {
		if err := syncAutostart(st.Autostart, st.Tray); err != nil {
			m.Settings.Error = err.Error()
			return
		}
	}
	m.syncTrayState(true)
	m.syncSleepGuard(m.Counts[CatActive])
	m.Settings.Open = false
	m.ShowSuccessToast(m.T().SettingsSaved)
}
