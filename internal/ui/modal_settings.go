package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/inputtag"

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
	s.LangOpen = false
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
	s.Conns = vivaui.SliderState{Value: float32(min(max(st.Conns, 1), 32))}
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

	s.StartPaused = st.StartPaused
	s.EarlyStart = st.EarlyStart
	s.Checksums = st.Checksums
	s.AutoRefresh = st.AutoRefresh
	s.UnpackOn = st.Unpack.On
	s.UnpackDelete = st.Unpack.Delete
	s.ScanOn = st.Scan.On
	s.ScanProgram = st.Scan.Program
	s.ScanArgs = st.Scan.Args
	s.SoundsOn = st.Sounds.On
	s.SkipSites = append([]string(nil), st.SkipSites...)
	s.PlanFreeOn = st.Plan.On
	s.PlanStart = st.Plan.Start
	if s.PlanStart == "" {
		s.PlanStart = "00:00"
	}
	s.PlanEnd = st.Plan.End
	if s.PlanEnd == "" {
		s.PlanEnd = "07:00"
	}
	s.PlanMetered = st.Plan.Metered
	var qMB int64
	if len(st.Quota.Rules) > 0 {
		qMB = st.Quota.Rules[0].MB
	}
	s.QuotaLimitMB = strconv.FormatInt(qMB, 10)
	if st.Multi.On {
		s.MultiNetIdx = 1
	} else {
		s.MultiNetIdx = 0
	}
	s.KeyBypass = st.Keys.Browser
	if s.KeyBypass == "" {
		s.KeyBypass = "alt"
	}
	s.ProfileIDs = []string{""}
	s.ProfileNames = []string{m.T().ProfileAuto}
	s.ProfileIndices = []int{0}
	s.ProfileIdx = 0
	for i, p := range st.Traffic.Profiles {
		if p.ID == "" {
			continue
		}
		s.ProfileIDs = append(s.ProfileIDs, p.ID)
		name := p.Name
		if name == "" {
			name = p.ID
		}
		s.ProfileNames = append(s.ProfileNames, name)
		s.ProfileIndices = append(s.ProfileIndices, i+1)
		if st.Traffic.Override == p.ID {
			s.ProfileIdx = len(s.ProfileIDs) - 1
		}
	}
	s.Queues = append([]engine.Queue(nil), st.Queues...)
	s.NewQueueName = ""
}

func (m *Model) paintSettingsModal() {
	t := m.T()
	theme := vivaui.PageTheme()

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
	profileLabel := func(i int) string {
		if i < 0 || i >= len(m.Settings.ProfileNames) {
			return t.ProfileAuto
		}
		return m.Settings.ProfileNames[i]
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

	modalH := min(float32(680), max(vivaui.PageBounds().Height-36, 340))
	modalW := min(float32(740), max(vivaui.PageBounds().Width-32, 360))
	vivaui.Modal(&m.Settings.Open, t.SettingsTitle, vivaui.ModalSpec{
		Description: t.SettingsDesc,
		Width:       modalW,
		Height:      modalH,
	}, func() {
		vivaui.Column().Fill().Gap(10).Children(func() {
			vivaui.Tabs(&m.Settings.Tab, tabIndices5, tabLabel).Line()

			if m.Settings.Error != "" {
				vivaui.Text(m.Settings.Error).FontSize(12).Color(theme.Danger)
			}

			vivaui.Scroll().
				Scrollbars().
				Grow(1).
				FillWidth().
				PadSides(2, 12, 8, 2).
				Gap(6).
				Children(func() {
					switch m.Settings.Tab {
					case 0:
						vivaui.Row().FillWidth().Gap(10).Items(vivaui.Center).Children(func() {
							vivaui.Column().Grow(1).Gap(4).Children(func() {
								vivaui.Text(t.SettingsLanguage).FontSize(12).Bold()
								curIdx := min(max(m.Settings.LangIdx, 0), len(SupportedLanguages)-1)
								curLang := SupportedLanguages[curIdx]
								langBtn := vivaui.Row().
									FillWidth().
									Height(34).
									PadX(10).
									Gap(8).
									Radius(theme.Metrics.RadiusControl).
									Background(theme.Card).
									Border(1, theme.Border).
									Items(vivaui.Center).
									Transition().
									Hover(vivaui.Look{}.Background(theme.Hover).Border(theme.Primary.WithAlpha(0.55))).
									Focus(vivaui.Look{}.Ring(2, theme.Ring)).
									HitWith(vivaui.ID(), t.SettingsLanguage, gfx.HitOptions{
										Role:     gfx.RoleButton,
										Expanded: m.Settings.LangOpen,
										Cursor:   gfx.PointerCursorHand,
									})
								langBtn.Children(func() {
									code := curLang.Code
									vivaui.Slot().Size(24, 16).Shrink(0).Draw(func(d *vivaui.DrawContext) {
										paintLangFlagSlot(d, code)
									})
									vivaui.Text(curLang.NativeName).FontSize(12).Color(theme.Foreground).Grow(1).Ellipsis()
									vivaui.Icon(iconChevronDown).Size(14, 14).Shrink(0).Color(theme.MutedForeground)
								})
								if langBtn.Clicked() {
									m.Settings.LangOpen = !m.Settings.LangOpen
								}
								vivaui.Popover(langBtn, &m.Settings.LangOpen, vivaui.PopoverSpec{
									Width: 260,
									Align: vivaui.Start,
								}, func() {
									vivaui.Scroll().Scrollbars().FillWidth().Height(290).Pad(4).Gap(2).Children(func() {
										for idx, info := range SupportedLanguages {
											idx := idx
											info := info
											selected := idx == curIdx
											rowBg := gfx.Color{}
											rowFg := theme.Foreground
											if selected {
												rowBg = theme.Accent
												rowFg = theme.AccentForeground
											}
											vivaui.Key("lang-opt-" + info.Code)
											optRow := vivaui.Row().
												FillWidth().
												Height(32).
												PadX(8).
												Gap(8).
												Radius(theme.Metrics.RadiusControl).
												Background(rowBg).
												Items(vivaui.Center).
												Hover(vivaui.Look{}.Background(theme.Hover)).
												HitWith(vivaui.ID(), info.NativeName, gfx.HitOptions{
													Role:     gfx.RoleOption,
													Selected: selected,
													Cursor:   gfx.PointerCursorHand,
												})
											optRow.Children(func() {
												code := info.Code
												vivaui.Slot().Size(24, 16).Shrink(0).Draw(func(d *vivaui.DrawContext) {
													paintLangFlagSlot(d, code)
												})
												vivaui.Text(info.NativeName).FontSize(12).Color(rowFg).Grow(1).Ellipsis()
												vivaui.Text(info.ShortCode).FontSize(10).Mono().Muted().Shrink(0)
												if selected {
													vivaui.Icon(iconCheck).Size(13, 13).Shrink(0).Color(theme.Primary)
												}
											})
											if optRow.Clicked() {
												m.Settings.LangIdx = idx
												m.Settings.LangOpen = false
												m.SetLanguage(info.Code)
											}
										}
									})
								})
							})
							vivaui.Column().Grow(1).Gap(4).Children(func() {
								vivaui.Text(t.ThemeLabel).FontSize(12).Bold()
								if vivaui.Select(&m.Settings.ThemeIdx, themeIndices, themeLabel).
									Label(t.ThemeLabel).
									FillWidth().
									ListMaxHeight(260).
									Changed() {
									m.ApplyTheme(SupportedThemes[m.Settings.ThemeIdx].ID)
								}
							})
							vivaui.Column().Grow(1).Gap(4).Children(func() {
								vivaui.Text(t.FontLabel).FontSize(12).Bold()
								if vivaui.Select(&m.Settings.FontIdx, fontIndices, fontLabel).
									Label(t.FontLabel).
									FillWidth().
									ListMaxHeight(240).
									Changed() {
									m.ApplyFont(SupportedFonts[m.Settings.FontIdx].ID)
								}
							})
						})

						vivaui.Column().FillWidth().Gap(4).Children(func() {
							vivaui.Text(t.IconLabel).FontSize(12).Bold()
							vivaui.Row().FillWidth().Gap(6).Items(vivaui.Center).Children(func() {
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
									vivaui.Key("icon-" + preset)
									chip := vivaui.Row().
										Size(32, 32).
										Radius(7).
										Background(bgCol).
										Border(1.5, borderCol).
										Center().
										Transition().
										Hover(vivaui.Look{}.Background(theme.Hover).Border(theme.Primary)).
										HitWith(vivaui.ID(), lbl, gfx.HitOptions{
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
										vivaui.Image(AppIconBitmapForPreset(preset, previewDark)).Size(22, 22).Radius(4)
									})
									if chip.Clicked() {
										m.Settings.IconIdx = idx
										m.ApplyAppIcon(preset)
									}
								}
								vivaui.Text(iconPresetName(activeIcon)).
									FontSize(12).
									Color(theme.Foreground.WithAlpha(0.82)).
									PadX(6).
									Grow(1).
									Ellipsis()
							})
						})

						vivaui.Text(t.SettingsDefaultDir).FontSize(12).Bold()
						vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
							vivaui.TextField(&m.Settings.Dir, t.SettingsDefaultDir, "Downloads").AutoFocus().Grow(1)
							browseBtn := vivaui.Button(t.AddBrowse).Icon(iconFolder).Outline().Small()
							if hoverScaleIcon(browseBtn, 0.12).Clicked() {
								vivaui.After(func() {
									if dir, err := app.OpenDirectory(app.OpenDirectoryOptions{Title: t.SettingsDefaultDirDlg}); err == nil && dir != "" {
										m.Settings.Dir = dir
									}
								})
							}
						})

						vivaui.Row().FillWidth().Gap(16).Items(vivaui.Center).Children(func() {
							vivaui.Column().Grow(1).Gap(4).Children(func() {
								vivaui.Text(fmt.Sprintf(t.SettingsDefaultConns, int(m.Settings.Conns.Value))).FontSize(12).Bold()
								vivaui.Slider(&m.Settings.Conns).Range(1, 32).Step(1).Label(t.AddThreadsLabel).FillWidth()
							})
							vivaui.Column().Width(150).Gap(4).Children(func() {
								vivaui.Text(t.SettingsMaxActive).FontSize(12).Bold()
								vivaui.TextField(&m.Settings.MaxActive, t.SettingsMaxActive, "6").FillWidth()
							})
						})

						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsKeepAwake).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.KeepAwake, "").Label(t.SettingsKeepAwake).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsTray).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.Tray, "").Label(t.SettingsTray).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsClipMon).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.ClipMonitor, "").Label(t.SettingsClipMon).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.UpdateAutoCheck).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.AutoUpdate, "").Label(t.UpdateAutoCheck).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsAutostart).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.Autostart, "").Label(t.SettingsAutostart).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsAutoGroup).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.CategoryFolders, "").Label(t.SettingsAutoGroup).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsStartPaused).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.StartPaused, "").Label(t.SettingsStartPaused).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsEarlyStart).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.EarlyStart, "").Label(t.SettingsEarlyStart).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsChecksums).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.Checksums, "").Label(t.SettingsChecksums).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsAutoRefresh).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.AutoRefresh, "").Label(t.SettingsAutoRefresh).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsSoundsOn).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.SoundsOn, "").Label(t.SettingsSoundsOn).Small()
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
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsSpeedLimitOn).FontSize(12).Bold().Grow(1)
							vivaui.Switch(&m.Settings.SpeedOn, "").Label(t.SettingsSpeedLimitOn).Small()
						})
						vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsSpeedLimitKB).FontSize(12).Width(140)
							vivaui.TextField(&m.Settings.SpeedKB, t.SettingsSpeedLimitKB, "1024").Width(140)
						})

						vivaui.Divider().MarginY(4)
						vivaui.Text(t.SettingsProxyHeader).FontSize(12).Bold()
						vivaui.Choice(&m.Settings.ProxyMode, tabIndices3, proxyLabel)

						if m.Settings.ProxyMode == 2 {
							vivaui.TextField(&m.Settings.ProxyURL, t.ProxyAddr, "http://127.0.0.1:8080").FillWidth()
							vivaui.Row().FillWidth().Gap(8).Children(func() {
								vivaui.TextField(&m.Settings.ProxyUser, t.ProxyUser, t.ProxyUser).Grow(1)
								vivaui.TextField(&m.Settings.ProxyPass, t.ProxyPass, t.ProxyPass).Secure().Grow(1)
							})
						}

						vivaui.Divider().MarginY(4)
						vivaui.Text(t.ProfileHeader).FontSize(12).Bold()
						if len(m.Settings.ProfileIndices) > 0 {
							vivaui.Select(&m.Settings.ProfileIdx, m.Settings.ProfileIndices, profileLabel).
								Label(t.ProfileHeader).
								FillWidth().
								ListMaxHeight(220)
						}

						vivaui.Divider().MarginY(4)
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsPlanFreeOn).FontSize(12).Bold().Grow(1)
							vivaui.Switch(&m.Settings.PlanFreeOn, "").Label(t.SettingsPlanFreeOn).Small()
						})
						if m.Settings.PlanFreeOn {
							vivaui.Row().FillWidth().Gap(10).Children(func() {
								vivaui.Column().Grow(1).Gap(4).Children(func() {
									vivaui.Text(t.SettingsPlanStart).FontSize(11).Muted()
									vivaui.TextField(&m.Settings.PlanStart, t.SettingsPlanStart, "00:00").FillWidth()
								})
								vivaui.Column().Grow(1).Gap(4).Children(func() {
									vivaui.Text(t.SettingsPlanEnd).FontSize(11).Muted()
									vivaui.TextField(&m.Settings.PlanEnd, t.SettingsPlanEnd, "07:00").FillWidth()
								})
							})
						}
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsPlanMetered).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.PlanMetered, "").Label(t.SettingsPlanMetered).Small()
						})
						vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsQuotaLimitMB).FontSize(12).Grow(1)
							vivaui.TextField(&m.Settings.QuotaLimitMB, t.SettingsQuotaLimitMB, "0").Width(120)
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							multiOn := m.Settings.MultiNetIdx == 1
							vivaui.Text(t.SettingsMultiNetMode).FontSize(12).Grow(1)
							if vivaui.Switch(&multiOn, "").Label(t.SettingsMultiNetMode).Small().Changed() {
								if multiOn {
									m.Settings.MultiNetIdx = 1
								} else {
									m.Settings.MultiNetIdx = 0
								}
							}
						})

					case 2:
						statusTxt, statusKind := m.bridgeIndicatorState()
						dotCol := theme.MutedForeground
						switch statusKind {
						case bridgeStateConnected:
							dotCol = theme.Success
						case bridgeStateWarning:
							dotCol = theme.Danger
						}
						vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
							vivaui.Row().Size(8, 8).Radius(4).Background(dotCol)
							vivaui.Text(t.BrowserBridgeStatus + ": " + statusTxt).FontSize(12).Bold()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.BrowserExtEnabled).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.ExtEnabled, "").Label(t.BrowserExtEnabled).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.BrowserAutoStart).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.ExtAutoStart, "").Label(t.BrowserAutoStart).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.BrowserTakeover).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.ExtTakeover, "").Label(t.BrowserTakeover).Small()
						})
						vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
							vivaui.Text(t.BrowserMinKB).FontSize(12).Width(185)
							vivaui.TextField(&m.Settings.ExtMinKB, t.BrowserMinKB, "256").Width(120)
						})
						vivaui.Paragraph(t.BrowserHint, 3).FontSize(11).Muted()

						vivaui.Divider().MarginY(4)
						vivaui.Text(t.SettingsSkipSites).FontSize(12).Bold()
						if m.Settings.SkipSitesInput != nil {
							m.Settings.SkipSitesInput.View(t.SettingsSkipSites, m.Settings.SkipSites, inputtag.Spec{
								Placeholder: t.SettingsSkipSitesHint,
							}).FillWidth()
							if val, ok := m.Settings.SkipSitesInput.Added(); ok {
								m.Settings.SkipSites = append(m.Settings.SkipSites, strings.TrimSpace(val))
							}
							if idx, ok := m.Settings.SkipSitesInput.Removed(); ok && idx >= 0 && idx < len(m.Settings.SkipSites) {
								m.Settings.SkipSites = append(m.Settings.SkipSites[:idx], m.Settings.SkipSites[idx+1:]...)
							}
						}
						vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsKeyBypass).FontSize(12).Width(200)
							vivaui.TextField(&m.Settings.KeyBypass, t.SettingsKeyBypass, "alt").Width(120)
						})

					case 3:
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsAutoGroup).FontSize(12).Bold().Grow(1)
							vivaui.Switch(&m.Settings.CategoryFolders, "").Label(t.SettingsAutoGroup).Small()
						})
						vivaui.Paragraph(t.SettingsAutoGroupHint, 3).FontSize(11).Muted()
						vivaui.Divider().MarginY(4)
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsGroupFolders).FontSize(12).Bold().Grow(1)
							resetBtn := vivaui.Button(t.SettingsResetGroups).Icon(iconRefresh).Outline().XSmall()
							if hoverScaleIcon(resetBtn, 0.14).Clicked() {
								m.Settings.CatRows = categoryRuleVMs(engine.DefaultCategories())
							}
						})
						for i := range m.Settings.CatRows {
							row := &m.Settings.CatRows[i]
							vivaui.KeyInt(i)
							vivaui.Row().FillWidth().Gap(8).Items(vivaui.Start).Children(func() {
								vivaui.TextField(&row.Name, fmt.Sprintf("Folder %d", i+1), "Folder").Width(140)
								vivaui.TextArea(&row.Exts, fmt.Sprintf("Extensions %d", i+1), "zip rar 7z").Grow(1).Height(48)
							})
						}

						vivaui.Divider().MarginY(4)
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsUnpackOn).FontSize(12).Bold().Grow(1)
							vivaui.Switch(&m.Settings.UnpackOn, "").Label(t.SettingsUnpackOn).Small()
						})
						if m.Settings.UnpackOn {
							vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
								vivaui.Text(t.SettingsUnpackDelete).FontSize(12).Grow(1)
								vivaui.Switch(&m.Settings.UnpackDelete, "").Label(t.SettingsUnpackDelete).Small()
							})
						}
						vivaui.Divider().MarginY(4)
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsScanOn).FontSize(12).Bold().Grow(1)
							vivaui.Switch(&m.Settings.ScanOn, "").Label(t.SettingsScanOn).Small()
						})
						if m.Settings.ScanOn {
							vivaui.Row().FillWidth().Gap(8).Children(func() {
								vivaui.TextField(&m.Settings.ScanProgram, t.SettingsScanProgram, "MpCmdRun.exe / clamscan").Grow(1)
								vivaui.TextField(&m.Settings.ScanArgs, t.SettingsScanArgs, "-Scan -File {file}").Width(180)
							})
						}

						vivaui.Divider().MarginY(4)
						vivaui.Text(t.QueuesHeader).FontSize(12).Bold()
						vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
							vivaui.TextField(&m.Settings.NewQueueName, t.QueueNewTitle, t.QueueNewPlaceholder).Grow(1)
							if vivaui.Button(t.QueueCreateBtn).Icon(iconPlus).Outline().Small().Disabled(strings.TrimSpace(m.Settings.NewQueueName) == "").Clicked() {
								name := strings.TrimSpace(m.Settings.NewQueueName)
								qid := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
								if qid != "" {
									m.Settings.Queues = append(m.Settings.Queues, engine.Queue{
										ID:            qid,
										Name:          name,
										MaxConcurrent: 2,
									})
									m.Settings.NewQueueName = ""
								}
							}
						})
						for i := range m.Settings.Queues {
							q := &m.Settings.Queues[i]
							vivaui.Key(q.ID)
							vivaui.Row().FillWidth().Gap(8).Pad(8).Radius(7).Background(theme.Card).Border(1, theme.Border).Items(vivaui.Center).Children(func() {
								vivaui.Text(m.localizedQueueName(q.ID, q.Name)).FontSize(12).Bold().Grow(1)
								vivaui.Checkbox(&q.Sched.Enabled, "Sched")
								if q.Sched.Enabled {
									vivaui.TextField(&q.Sched.Start, "Start", "02:00").Width(72)
								}
								if q.ID != "main" {
									if vivaui.Button(t.Delete).Icon(iconTrash).Ghost().XSmall().IconOnly().Clicked() {
										m.Settings.Queues = append(m.Settings.Queues[:i], m.Settings.Queues[i+1:]...)
									}
								}
							})
						}
						vivaui.Divider().MarginY(4)
						vivaui.Flow().FillWidth().Gap(8).Children(func() {
							if vivaui.Button(t.GrabSiteTitle).Icon(iconGlobe).Outline().Small().Clicked() {
								m.Settings.Open = false
								vivaui.After(func() { m.OpenGrabModal("") })
							}
							if vivaui.Button(t.CtxImport).Icon(iconDownload).Outline().Small().Clicked() {
								vivaui.After(func() { m.importLinksDialog() })
							}
							if vivaui.Button(t.CtxExportJSON).Icon(iconUpload).Outline().Small().Clicked() {
								vivaui.After(func() { m.exportDownloadsDialog("json") })
							}
						})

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
						vivaui.Row().FillWidth().Gap(10).Items(vivaui.Center).Children(func() {
							vivaui.Column().Grow(1).Gap(4).Children(func() {
								vivaui.Text(t.SettingsTorPort).FontSize(12).Bold()
								vivaui.TextField(&m.Settings.TorPort, t.SettingsTorPort, "0").FillWidth()
							})
							vivaui.Column().Grow(1).Gap(4).Children(func() {
								vivaui.Text(t.SettingsTorMaxPeers).FontSize(12).Bold()
								vivaui.TextField(&m.Settings.TorMaxPeers, t.SettingsTorMaxPeers, "60").FillWidth()
							})
						})
						vivaui.Row().FillWidth().Gap(10).Items(vivaui.Center).Children(func() {
							vivaui.Column().Grow(1).Gap(4).Children(func() {
								vivaui.Text(t.SettingsTorUpLimit).FontSize(12).Bold()
								vivaui.TextField(&m.Settings.TorUpKB, t.SettingsTorUpLimit, "0").FillWidth()
							})
							vivaui.Column().Grow(1).Gap(4).Children(func() {
								vivaui.Text(t.SettingsTorSeedRat).FontSize(12).Bold()
								vivaui.TextField(&m.Settings.TorSeedRatio, t.SettingsTorSeedRat, "1.0").FillWidth()
							})
							vivaui.Column().Grow(1).Gap(4).Children(func() {
								vivaui.Text(t.SettingsTorSeedMin).FontSize(12).Bold()
								vivaui.TextField(&m.Settings.TorSeedMins, t.SettingsTorSeedMin, "120").FillWidth()
							})
						})
						vivaui.Text(t.SettingsTorEnc).FontSize(12).Bold()
						vivaui.Choice(&m.Settings.TorEncIdx, tabIndices3, encLabel)
						vivaui.Divider().MarginY(4)
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsTorDHT).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.TorDHT, "").Label(t.SettingsTorDHT).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsTorPortMap).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.TorPortMap, "").Label(t.SettingsTorPortMap).Small()
						})
						vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
							vivaui.Text(t.SettingsTorChkDone).FontSize(12).Grow(1)
							vivaui.Switch(&m.Settings.TorCheckDone, "").Label(t.SettingsTorChkDone).Small()
						})
						if m.Settings.TorAssocSupport {
							vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
								vivaui.Text(t.SettingsTorAssoc).FontSize(12).Grow(1)
								vivaui.Switch(&m.Settings.TorAssoc, "").Label(t.SettingsTorAssoc).Small()
							})
						}
					}
				})
		})
	}, func() {
		if vivaui.Button(t.Cancel).Outline().Clicked() {
			m.Settings.Open = false
			return
		}
		if vivaui.Button(t.Save).ButtonRecipe(softPrimaryButtonRecipe).Transition().Clicked() {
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

	st.StartPaused = m.Settings.StartPaused
	st.EarlyStart = m.Settings.EarlyStart
	st.Checksums = m.Settings.Checksums
	st.AutoRefresh = m.Settings.AutoRefresh
	st.Unpack.On = m.Settings.UnpackOn
	st.Unpack.Delete = m.Settings.UnpackDelete
	st.Scan.On = m.Settings.ScanOn
	st.Scan.Program = strings.TrimSpace(m.Settings.ScanProgram)
	st.Scan.Args = strings.TrimSpace(m.Settings.ScanArgs)
	st.Sounds.On = m.Settings.SoundsOn
	if st.Sounds.On && !st.Sounds.Done && !st.Sounds.Failed && !st.Sounds.Queue {
		st.Sounds.Done = true
		st.Sounds.Failed = true
		st.Sounds.Queue = true
	}
	st.SkipSites = append([]string(nil), m.Settings.SkipSites...)
	st.Plan.On = m.Settings.PlanFreeOn
	if strings.TrimSpace(m.Settings.PlanStart) != "" {
		st.Plan.Start = strings.TrimSpace(m.Settings.PlanStart)
	}
	if strings.TrimSpace(m.Settings.PlanEnd) != "" {
		st.Plan.End = strings.TrimSpace(m.Settings.PlanEnd)
	}
	st.Plan.Metered = m.Settings.PlanMetered
	if mb, err := strconv.ParseInt(strings.TrimSpace(m.Settings.QuotaLimitMB), 10, 64); err == nil {
		if mb > 0 {
			if len(st.Quota.Rules) == 0 {
				st.Quota.Rules = []engine.Quota{{ID: "default", On: true, Period: "month", ResetDay: 1, MB: mb}}
			} else {
				st.Quota.Rules[0].MB = mb
				st.Quota.Rules[0].On = true
			}
		} else if len(st.Quota.Rules) > 0 {
			st.Quota.Rules = nil
		}
	}
	st.Multi.On = m.Settings.MultiNetIdx == 1
	if strings.TrimSpace(m.Settings.KeyBypass) != "" {
		st.Keys.Browser = strings.TrimSpace(m.Settings.KeyBypass)
	}
	if len(m.Settings.Queues) > 0 {
		st.Queues = append([]engine.Queue(nil), m.Settings.Queues...)
	}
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
	if m.Settings.ProfileIdx >= 0 && m.Settings.ProfileIdx < len(m.Settings.ProfileIDs) {
		_ = m.Manager.SetProfile(m.Settings.ProfileIDs[m.Settings.ProfileIdx])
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
