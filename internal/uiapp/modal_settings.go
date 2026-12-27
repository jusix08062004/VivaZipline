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

	s.TorPort = strconv.Itoa(max(st.Torrent.Port, 0))
	s.TorMaxPeers = strconv.Itoa(max(st.Torrent.MaxPeers, 1))
	s.TorUpKB = strconv.Itoa(max(st.Torrent.UpKB, 0))
	s.TorSeedRatio = fmt.Sprintf("%.2f", max(st.Torrent.SeedRatio, 0))
	s.TorSeedMins = strconv.Itoa(max(st.Torrent.SeedMins, 0))
	switch st.Torrent.Enc {
	case "require":
		s.TorEncIdx = 1
	case "plain":
		s.TorEncIdx = 2
	default:
		s.TorEncIdx = 0
	}
	s.TorDHT = !st.Torrent.NoDHT
	s.TorPortMap = !st.Torrent.NoPortMap
	s.TorCheckDone = st.Torrent.CheckDone
	s.TorAssocSupport, s.TorAssoc = engine.TorrentAssociation()
}

func (m *Model) paintSettingsModal() {
	t := m.T()
	theme := ui.PageTheme()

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
		case 4:
			return t.SettingsTabTorrents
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

	modalH := min(float32(680), max(ui.PageBounds().Height-36, 340))
	modalW := min(float32(740), max(ui.PageBounds().Width-32, 360))
	ui.Modal(&m.Settings.Open, t.SettingsTitle, ui.ModalSpec{
		Description: t.SettingsDesc,
		Width:       modalW,
		Height:      modalH,
	}, func() {
		ui.Column().Fill().Gap(10).Children(func() {
			ui.Tabs(&m.Settings.Tab, tabIndices5, tabLabel).Line()

			if m.Settings.Error != "" {
				ui.Text(m.Settings.Error).FontSize(12).Color(theme.Danger)
			}

			ui.Scroll().
				Scrollbars().
				Grow(1).
				FillWidth().
				PadSides(2, 12, 8, 2).
				Gap(6).
				Children(func() {
					switch m.Settings.Tab {
					case 0:
						ui.Row().FillWidth().Gap(10).Items(ui.Center).Children(func() {
							ui.Column().Grow(1).Gap(4).Children(func() {
								ui.Text(t.SettingsLanguage).FontSize(12).Bold()
								if ui.Select(&m.Settings.LangIdx, langIndices, langDisplayLabel).
									Label(t.SettingsLanguage).
									FillWidth().
									ListMaxHeight(320).
									Changed() {
									m.SetLanguage(SupportedLanguages[m.Settings.LangIdx].Code)
								}
							})
							ui.Column().Grow(1).Gap(4).Children(func() {
								ui.Text(t.ThemeLabel).FontSize(12).Bold()
								if ui.Select(&m.Settings.ThemeIdx, themeIndices, themeLabel).
									Label(t.ThemeLabel).
									FillWidth().
									ListMaxHeight(260).
									Changed() {
									m.ApplyTheme(SupportedThemes[m.Settings.ThemeIdx].ID)
								}
							})
							ui.Column().Grow(1).Gap(4).Children(func() {
								ui.Text(t.FontLabel).FontSize(12).Bold()
								if ui.Select(&m.Settings.FontIdx, fontIndices, fontLabel).
									Label(t.FontLabel).
									FillWidth().
									ListMaxHeight(240).
									Changed() {
									m.ApplyFont(SupportedFonts[m.Settings.FontIdx].ID)
								}
							})
						})

						ui.Column().FillWidth().Gap(4).Children(func() {
							ui.Text(t.IconLabel).FontSize(12).Bold()
							ui.Row().FillWidth().Gap(6).Items(ui.Center).Children(func() {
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
									ui.Key("icon-" + preset)
									chip := ui.Row().
										Size(32, 32).
										Radius(7).
										Background(bgCol).
										Border(1.5, borderCol).
										Center().
										Transition().
										Hover(ui.Look{}.Background(theme.Hover).Border(theme.Primary)).
										HitWith(ui.ID(), lbl, gfx.HitOptions{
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
										ui.Image(AppIconBitmapForPreset(preset, previewDark)).Size(22, 22).Radius(4)
									})
									if chip.Clicked() {
										m.Settings.IconIdx = idx
										m.ApplyAppIcon(preset)
									}
								}
								ui.Text(iconPresetName(activeIcon)).
									FontSize(12).
									Color(theme.Foreground.WithAlpha(0.82)).
									PadX(6).
									Grow(1).
									Ellipsis()
							})
						})

						ui.Text(t.SettingsDefaultDir).FontSize(12).Bold()
						ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
							ui.TextField(&m.Settings.Dir, t.SettingsDefaultDir, "Downloads").AutoFocus().Grow(1)
							browseBtn := ui.Button(t.AddBrowse).Icon(iconFolder).Outline().Small()
							if hoverScaleIcon(browseBtn, 0.12).Clicked() {
								ui.After(func() {
									if dir, err := app.OpenDirectory(app.OpenDirectoryOptions{Title: t.SettingsDefaultDirDlg}); err == nil && dir != "" {
										m.Settings.Dir = dir
									}
								})
							}
						})

						ui.Row().FillWidth().Gap(16).Items(ui.Center).Children(func() {
							ui.Column().Grow(1).Gap(4).Children(func() {
								ui.Text(fmt.Sprintf(t.SettingsDefaultConns, int(m.Settings.Conns.Value))).FontSize(12).Bold()
								ui.Slider(&m.Settings.Conns).Range(1, 32).Step(1).Label(t.AddThreadsLabel).FillWidth()
							})
							ui.Column().Width(150).Gap(4).Children(func() {
								ui.Text(t.SettingsMaxActive).FontSize(12).Bold()
								ui.TextField(&m.Settings.MaxActive, t.SettingsMaxActive, "6").FillWidth()
							})
						})

						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.SettingsKeepAwake).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.KeepAwake, "").Label(t.SettingsKeepAwake).Small()
						})
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.SettingsTray).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.Tray, "").Label(t.SettingsTray).Small()
						})
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.SettingsClipMon).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.ClipMonitor, "").Label(t.SettingsClipMon).Small()
						})
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.UpdateAutoCheck).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.AutoUpdate, "").Label(t.UpdateAutoCheck).Small()
						})
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.SettingsAutostart).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.Autostart, "").Label(t.SettingsAutostart).Small()
						})
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.SettingsAutoGroup).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.CategoryFolders, "").Label(t.SettingsAutoGroup).Small()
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
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.SettingsSpeedLimitOn).FontSize(12).Bold().Grow(1)
							ui.Switch(&m.Settings.SpeedOn, "").Label(t.SettingsSpeedLimitOn).Small()
						})
						ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
							ui.Text(t.SettingsSpeedLimitKB).FontSize(12).Width(140)
							ui.TextField(&m.Settings.SpeedKB, t.SettingsSpeedLimitKB, "1024").Width(140)
						})

						ui.Divider().MarginY(4)
						ui.Text(t.SettingsProxyHeader).FontSize(12).Bold()
						ui.Choice(&m.Settings.ProxyMode, tabIndices3, proxyLabel)

						if m.Settings.ProxyMode == 2 {
							ui.TextField(&m.Settings.ProxyURL, t.ProxyAddr, "http://127.0.0.1:8080").FillWidth()
							ui.Row().FillWidth().Gap(8).Children(func() {
								ui.TextField(&m.Settings.ProxyUser, t.ProxyUser, t.ProxyUser).Grow(1)
								ui.TextField(&m.Settings.ProxyPass, t.ProxyPass, t.ProxyPass).Secure().Grow(1)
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
						ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
							ui.Row().Size(8, 8).Radius(4).Background(dotCol)
							ui.Text(t.BrowserBridgeStatus + ": " + statusTxt).FontSize(12).Bold()
						})
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.BrowserExtEnabled).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.ExtEnabled, "").Label(t.BrowserExtEnabled).Small()
						})
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.BrowserAutoStart).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.ExtAutoStart, "").Label(t.BrowserAutoStart).Small()
						})
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.BrowserTakeover).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.ExtTakeover, "").Label(t.BrowserTakeover).Small()
						})
						ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
							ui.Text(t.BrowserMinKB).FontSize(12).Width(185)
							ui.TextField(&m.Settings.ExtMinKB, t.BrowserMinKB, "256").Width(120)
						})
						ui.Paragraph(t.BrowserHint, 3).FontSize(11).Muted()

					case 3:
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.SettingsAutoGroup).FontSize(12).Bold().Grow(1)
							ui.Switch(&m.Settings.CategoryFolders, "").Label(t.SettingsAutoGroup).Small()
						})
						ui.Paragraph(t.SettingsAutoGroupHint, 3).FontSize(11).Muted()
						ui.Divider().MarginY(4)
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.SettingsGroupFolders).FontSize(12).Bold().Grow(1)
							resetBtn := ui.Button(t.SettingsResetGroups).Icon(iconRefresh).Outline().XSmall()
							if hoverScaleIcon(resetBtn, 0.14).Clicked() {
								m.Settings.CatRows = categoryRuleVMs(engine.DefaultCategories())
							}
						})
						for i := range m.Settings.CatRows {
							row := &m.Settings.CatRows[i]
							ui.KeyInt(i)
							ui.Row().FillWidth().Gap(8).Items(ui.Start).Children(func() {
								ui.TextField(&row.Name, fmt.Sprintf("Folder %d", i+1), "Folder").Width(140)
								ui.TextArea(&row.Exts, fmt.Sprintf("Extensions %d", i+1), "zip rar 7z").Grow(1).Height(48)
							})
						}

					case 4:
						encLabel := func(i int) string {
							switch i {
							case 1:
								return t.SettingsTorEncReq
							case 2:
								return t.SettingsTorEncPlain
							default:
								return t.SettingsTorEncPref
							}
						}
						ui.Row().FillWidth().Gap(10).Items(ui.Center).Children(func() {
							ui.Column().Grow(1).Gap(4).Children(func() {
								ui.Text(t.SettingsTorPort).FontSize(12).Bold()
								ui.TextField(&m.Settings.TorPort, t.SettingsTorPort, "0").FillWidth()
							})
							ui.Column().Grow(1).Gap(4).Children(func() {
								ui.Text(t.SettingsTorMaxPeers).FontSize(12).Bold()
								ui.TextField(&m.Settings.TorMaxPeers, t.SettingsTorMaxPeers, "60").FillWidth()
							})
						})
						ui.Row().FillWidth().Gap(10).Items(ui.Center).Children(func() {
							ui.Column().Grow(1).Gap(4).Children(func() {
								ui.Text(t.SettingsTorUpLimit).FontSize(12).Bold()
								ui.TextField(&m.Settings.TorUpKB, t.SettingsTorUpLimit, "0").FillWidth()
							})
							ui.Column().Grow(1).Gap(4).Children(func() {
								ui.Text(t.SettingsTorSeedRat).FontSize(12).Bold()
								ui.TextField(&m.Settings.TorSeedRatio, t.SettingsTorSeedRat, "1.0").FillWidth()
							})
							ui.Column().Grow(1).Gap(4).Children(func() {
								ui.Text(t.SettingsTorSeedMin).FontSize(12).Bold()
								ui.TextField(&m.Settings.TorSeedMins, t.SettingsTorSeedMin, "120").FillWidth()
							})
						})
						ui.Text(t.SettingsTorEnc).FontSize(12).Bold()
						ui.Choice(&m.Settings.TorEncIdx, tabIndices3, encLabel)
						ui.Divider().MarginY(4)
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.SettingsTorDHT).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.TorDHT, "").Label(t.SettingsTorDHT).Small()
						})
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.SettingsTorPortMap).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.TorPortMap, "").Label(t.SettingsTorPortMap).Small()
						})
						ui.Row().FillWidth().Items(ui.Center).Children(func() {
							ui.Text(t.SettingsTorChkDone).FontSize(12).Grow(1)
							ui.Switch(&m.Settings.TorCheckDone, "").Label(t.SettingsTorChkDone).Small()
						})
						if m.Settings.TorAssocSupport {
							ui.Row().FillWidth().Items(ui.Center).Children(func() {
								ui.Text(t.SettingsTorAssoc).FontSize(12).Grow(1)
								ui.Switch(&m.Settings.TorAssoc, "").Label(t.SettingsTorAssoc).Small()
							})
						}
					}
				})
		})
	}, func() {
		if ui.Button(t.Cancel).Outline().Clicked() {
			m.Settings.Open = false
			return
		}
		if ui.Button(t.Save).ButtonRecipe(softPrimaryButtonRecipe).Transition().Clicked() {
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

	if port, err := strconv.Atoi(strings.TrimSpace(m.Settings.TorPort)); err == nil && port >= 0 && port <= 65535 {
		st.Torrent.Port = port
	}
	if mp, err := strconv.Atoi(strings.TrimSpace(m.Settings.TorMaxPeers)); err == nil && mp > 0 {
		st.Torrent.MaxPeers = mp
	}
	if up, err := strconv.Atoi(strings.TrimSpace(m.Settings.TorUpKB)); err == nil && up >= 0 {
		st.Torrent.UpKB = up
	}
	if rat, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(m.Settings.TorSeedRatio), ",", "."), 64); err == nil && rat >= 0 {
		st.Torrent.SeedRatio = rat
	}
	if mins, err := strconv.Atoi(strings.TrimSpace(m.Settings.TorSeedMins)); err == nil && mins >= 0 {
		st.Torrent.SeedMins = mins
	}
	switch m.Settings.TorEncIdx {
	case 1:
		st.Torrent.Enc = "require"
	case 2:
		st.Torrent.Enc = "plain"
	default:
		st.Torrent.Enc = ""
	}
	st.Torrent.NoDHT = !m.Settings.TorDHT
	st.Torrent.NoPortMap = !m.Settings.TorPortMap
	st.Torrent.CheckDone = m.Settings.TorCheckDone
	if m.Settings.TorAssocSupport {
		_, prevAssoc := engine.TorrentAssociation()
		if m.Settings.TorAssoc != prevAssoc {
			if err := engine.SetTorrentAssociation(m.Settings.TorAssoc); err != nil {
				m.Settings.Error = err.Error()
				return
			}
		}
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
