package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/chart"

	"vivazipline/internal/branding"
)

// SiteModel holds all reactive UI state for the VivaZipline WebAssembly landing & docs app.
type SiteModel struct {
	ThemeID     string
	ThemeVal    ui.Theme
	Invalidator *app.Invalidator

	lang           string
	installTab     int
	demoCat        int
	demoTab        int
	demoQuery      string
	demoItems      []demoDownload
	nextDemoID     int
	selectedDemoID int

	chartView    chart.AreaChartView
	chartSamples []float32
	chartVersion uint32

	lastTick      time.Duration
	tickPhase     float32
	contentTopY   float32
	secOffset     [5]float32
	pendingScroll int

	toaster ui.Toaster
}

// NewSiteModel constructs the landing page state with live simulated downloads and speed chart data.
func NewSiteModel() *SiteModel {
	items := initialDemoDownloads()
	m := &SiteModel{
		ThemeID:        "light",
		ThemeVal:       branding.BuildTheme("light"),
		Invalidator:    &app.Invalidator{},
		lang:           "en",
		installTab:     0,
		demoCat:        0,
		demoTab:        0,
		demoItems:      items,
		nextDemoID:     len(items),
		selectedDemoID: items[0].ID,
		chartSamples:   []float32{34.2, 41.5, 48.0, 55.2, 61.8, 59.4, 63.1, 67.5, 64.0, 68.2, 66.9},
		chartVersion:   1,
		pendingScroll:  -1,
		toaster:        ui.Toaster{Position: ui.ToastBottomRight},
	}
	m.chartView = chart.AreaChartView{
		Chart: chart.AreaChart{
			Series: []chart.Series{{
				Key:   "speed",
				Label: "Speed (MB/s)",
				Color: m.ThemeVal.Chart[0],
			}},
			Values:  [][]float32{m.chartSamples},
			Version: m.chartVersion,
		},
	}
	return m
}

// S returns localized copy strings for the active language ("en" or "ru").
func (m *SiteModel) S() siteStrings {
	return getSiteStrings(m.lang)
}

func (m *SiteModel) setTheme(id string) {
	norm := branding.NormalizeThemeID(id)
	if norm == "" {
		norm = "light"
	}
	m.ThemeID = norm
	m.ThemeVal = branding.BuildTheme(norm)
}

func (m *SiteModel) toggleLightDark() {
	if branding.ThemeIsDark(m.ThemeID) {
		m.setTheme("light")
	} else {
		m.setTheme("dark")
	}
}

func (m *SiteModel) copySnippet(text string) {
	s := m.S()
	_ = app.SetClipboardTextAsync(text, nil)
	preview := text
	if len(preview) > 58 {
		preview = preview[:55] + "..."
	}
	m.toaster.Show(s.CopiedToast, preview, ui.ToastSuccess)
}

func (m *SiteModel) openURL(raw string) {
	_ = app.OpenURL(raw)
}

// NewSiteConfig builds the Viva app.Config + PageConfig shared across WebAssembly, desktop, and headless tests.
func NewSiteConfig(m *SiteModel) app.Config {
	branding.RegisterBundledFonts()
	if fam := branding.FontFamilyForID("inter"); fam != "" {
		app.SetInterfaceFontFamily(fam)
	}

	page := ui.NewPage(ui.PageConfig{
		View:        m.page,
		Theme:       &m.ThemeVal,
		Invalidator: m.Invalidator,
	})
	return ui.Configure(page, app.Config{
		Title:       "VivaZipline — Native Multi-Threaded Download Manager",
		Width:       1240,
		Height:      820,
		MinWidth:    360,
		MinHeight:   480,
		Invalidator: m.Invalidator,
	})
}

func (m *SiteModel) page(c ui.C) {
	theme := c.Theme()
	bounds := c.Bounds()
	wide := bounds.Width >= 860
	padX := float32(28)
	if !wide {
		padX = 16
	}

	ui.Stack(c).Fill().Background(theme.Background).Children(func() {
		ui.Column(c).Fill().Children(func() {
			m.paintHeader(c, wide, padX)

			scrollArea := ui.Scroll(c).Scrollbars().Grow(1).FillWidth()
			if m.pendingScroll >= 0 && m.pendingScroll < len(m.secOffset) {
				target := max(m.secOffset[m.pendingScroll]-16, 0)
				if m.pendingScroll == 0 {
					target = 0
				}
				scrollArea.ScrollState().ScrollTo(target)
				c.After(func() { m.pendingScroll = -1 })
			}

			scrollArea.Children(func() {
				// Anchor at scroll origin for relative section positions.
				ui.Slot(c).Size(1, 0).Draw(func(d *ui.DrawContext) {
					m.contentTopY = d.Rect.Y
				})

				ui.Column(c).FillWidth().Items(ui.Center).PadX(padX).PadY(32).Children(func() {
					ui.Column(c).FillWidth().MaxWidth(1080).Gap(56).Children(func() {
						m.sectionAnchor(c, 0)
						m.paintHero(c, wide)

						m.sectionAnchor(c, 1)
						m.paintDemoSection(c, wide)

						m.sectionAnchor(c, 2)
						m.paintFeaturesSection(c, wide)

						m.sectionAnchor(c, 3)
						m.paintInstallSection(c, wide)

						m.sectionAnchor(c, 4)
						m.paintCLISection(c, wide)

						m.paintFooter(c, wide)
					})
				})
			})
		})

		ui.Toasts(c, &m.toaster)
	})
}

func (m *SiteModel) sectionAnchor(c ui.C, idx int) {
	ui.Slot(c.KeyInt(idx)).Size(1, 0).Draw(func(d *ui.DrawContext) {
		m.secOffset[idx] = d.Rect.Y - m.contentTopY
	})
}

func (m *SiteModel) paintHeader(c ui.C, wide bool, padX float32) {
	s := m.S()
	theme := c.Theme()
	bounds := c.Bounds()
	chrome := branding.ChromeSurfaceColor(*theme)

	ui.Row(c).
		FillWidth().
		Background(chrome).
		Border(1, theme.Border).
		PadX(padX).
		PadY(10).
		Justify(ui.Center).
		Children(func() {
			ui.Row(c).FillWidth().MaxWidth(1080).Gap(10).Items(ui.Center).Children(func() {
				ui.Image(c, branding.UILogoBitmap()).Size(26, 26).Shrink(0)
				ui.Text(c, "VivaZipline").FontSize(16).Bold().Color(theme.Foreground).Shrink(0)
				ui.Text(c, "v"+siteVersion).
					FontSize(11).
					Mono().
					Bold().
					Color(theme.Primary).
					Background(theme.Primary.WithAlpha(0.14)).
					Radius(999).
					PadX(8).
					PadY(2).
					Shrink(0)

				if bounds.Width >= 960 {
					ui.Row(c).PadLeft(8).Gap(2).Items(ui.Center).Shrink(0).Children(func() {
						navItems := []string{s.NavOverview, s.NavDemo, s.NavFeatures, s.NavInstall, s.NavDocs}
						for i, label := range navItems {
							idx := i
							if ui.Button(c.Key("nav-"+label), label).Ghost().XSmall().Clicked() {
								c.After(func() { m.pendingScroll = idx })
							}
						}
					})
				}

				ui.Spacer(c)

				langChoice := m.lang
				ui.Choice(c, &langChoice, []string{"en", "ru"}, func(code string) string {
					return strings.ToUpper(code)
				}).Small().Shrink(0)
				if langChoice != m.lang {
					next := langChoice
					c.After(func() { m.lang = next })
				}

				themeIcon := branding.IconMoon
				if branding.ThemeIsDark(m.ThemeID) {
					themeIcon = branding.IconSun
				}
				if ui.Button(c, "").Icon(themeIcon).IconOnly().Outline().Small().Shrink(0).Tooltip(s.DemoActiveTheme).Clicked() {
					c.After(func() { m.toggleLightDark() })
				}

				if bounds.Width >= 1060 {
					if ui.Button(c, s.GitHubBtn).Icon(branding.IconGitHub).Outline().Small().Shrink(0).Clicked() {
						c.After(func() { m.openURL(repoURL) })
					}
				} else if wide {
					if ui.Button(c, "").Icon(branding.IconGitHub).IconOnly().Outline().Small().Shrink(0).Tooltip("GitHub").Clicked() {
						c.After(func() { m.openURL(repoURL) })
					}
				}
				if ui.Button(c, s.ReleasesBtn).Icon(branding.IconDownload).Small().Shrink(0).Clicked() {
					c.After(func() { m.openURL(latestRelURL) })
				}
			})
		})
}

func (m *SiteModel) paintHero(c ui.C, wide bool) {
	s := m.S()
	theme := c.Theme()

	headlineSize := float32(38)
	if !wide {
		headlineSize = 27
	}

	ui.Column(c).FillWidth().Gap(18).Children(func() {
		ui.Flow(c).FillWidth().Gap(8).Children(func() {
			ui.Text(c, s.HeroBadge).
				FontSize(12).
				Mono().
				Bold().
				Color(theme.Primary).
				Background(theme.Primary.WithAlpha(0.12)).
				Border(1, theme.Primary.WithAlpha(0.28)).
				Radius(999).
				PadX(12).
				PadY(5)
		})

		ui.Wrap(c, s.HeroTitle).FontSize(headlineSize).Bold().Color(theme.Foreground).FillWidth()
		ui.Wrap(c, s.HeroSubtitle).FontSize(16).Color(theme.MutedForeground).FillWidth()

		ui.Flow(c).FillWidth().Gap(10).Children(func() {
			if ui.Button(c, s.HeroCTA).Icon(branding.IconDownload).Large().Clicked() {
				c.After(func() { m.openURL(latestRelURL) })
			}
			if ui.Button(c, s.HeroSecondary).Icon(branding.IconGitHub).Outline().Large().Clicked() {
				c.After(func() { m.openURL(repoURL) })
			}
			if ui.Button(c, s.NavDemo).Icon(branding.IconPlay).Ghost().Large().Clicked() {
				c.After(func() { m.pendingScroll = 1 })
			}
		})

		// Compact quick-clone bar matching motty.page developer style
		ui.Row(c).
			FillWidth().
			PadX(14).
			PadY(10).
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Gap(10).
			Items(ui.Center).
			Children(func() {
				ui.Icon(c, branding.IconTerminal).Size(15, 15).Color(theme.Primary)
				ui.Text(c, "$ "+s.HeroQuickCmd).FontSize(12).Mono().Color(theme.Foreground).Ellipsis().Grow(1)
				if ui.Button(c, s.CopyCmdLabel).Icon(branding.IconCopy).Outline().Small().Clicked() {
					cmd := s.HeroQuickCmd
					c.After(func() { m.copySnippet(cmd) })
				}
			})

		ui.Wrap(c, s.PlatformsLabel).FontSize(12).Muted().FillWidth()
	})
}

func (m *SiteModel) paintDemoSection(c ui.C, wide bool) {
	s := m.S()
	theme := c.Theme()

	ui.Column(c).FillWidth().Gap(14).Children(func() {
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Wrap(c, s.DemoSectionTitle).FontSize(24).Bold().Color(theme.Foreground).FillWidth()
			ui.Wrap(c, s.DemoSectionSub).FontSize(14).Color(theme.MutedForeground).FillWidth()
		})
		m.paintLiveDemo(c, wide)
	})
}

func (m *SiteModel) paintFeaturesSection(c ui.C, wide bool) {
	s := m.S()
	theme := c.Theme()
	feats := getFeatures(m.lang)

	ui.Column(c).FillWidth().Gap(16).Children(func() {
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Wrap(c, s.FeaturesTitle).FontSize(24).Bold().Color(theme.Foreground).FillWidth()
			ui.Wrap(c, s.FeaturesSub).FontSize(14).Color(theme.MutedForeground).FillWidth()
		})

		minCell := float32(310)
		if !wide {
			minCell = 260
		}
		ui.Grid(c, minCell).FillWidth().Gap(14).Children(func() {
			for i, fc := range feats {
				ui.Column(c.KeyInt(i)).
					FillWidth().
					Pad(18).
					Gap(8).
					Radius(12).
					Background(theme.Card).
					Border(1, theme.Border).
					Shadow(gfx.ShadowXS).
					Children(func() {
						ui.Text(c, fc.Badge).
							FontSize(11).
							Mono().
							Bold().
							Color(theme.Primary).
							Background(theme.Primary.WithAlpha(0.12)).
							Radius(6).
							PadX(8).
							PadY(3)
						ui.Wrap(c, fc.Title).FontSize(15).Bold().Color(theme.Foreground).FillWidth()
						ui.Wrap(c, fc.Body).FontSize(13).Color(theme.MutedForeground).FillWidth()
					})
			}
		})
	})
}

func (m *SiteModel) paintInstallSection(c ui.C, wide bool) {
	s := m.S()
	theme := c.Theme()
	guides := getPlatformGuides(m.lang)
	if m.installTab < 0 || m.installTab >= len(guides) {
		m.installTab = 0
	}
	indices := make([]int, len(guides))
	for i := range indices {
		indices[i] = i
	}

	ui.Column(c).FillWidth().Gap(16).Children(func() {
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Wrap(c, s.InstallTitle).FontSize(24).Bold().Color(theme.Foreground).FillWidth()
			ui.Wrap(c, s.InstallSub).FontSize(14).Color(theme.MutedForeground).FillWidth()
		})

		ui.Column(c).
			FillWidth().
			Pad(18).
			Gap(14).
			Radius(14).
			Background(theme.Card).
			Border(1, theme.Border).
			Shadow(gfx.ShadowXS).
			Children(func() {
				ui.Tabs(c, &m.installTab, indices, func(i int) string {
					return guides[i].TabLabel
				}).Line()

				g := guides[m.installTab]
				ui.Column(c).FillWidth().Gap(10).Children(func() {
					ui.Wrap(c, g.Title).FontSize(17).Bold().Color(theme.Foreground).FillWidth()
					ui.Wrap(c, g.Subtitle).FontSize(13).Color(theme.MutedForeground).FillWidth()

					ui.Column(c).
						FillWidth().
						Pad(12).
						Gap(6).
						Radius(8).
						Background(theme.Background).
						Border(1, theme.Border).
						Children(func() {
							for _, a := range g.Assets {
								ui.Wrap(c, a).FontSize(12).Mono().Color(theme.Foreground).FillWidth()
							}
						})

					ui.Row(c).
						FillWidth().
						PadX(12).
						PadY(10).
						Radius(8).
						Background(theme.Muted.WithAlpha(0.55)).
						Border(1, theme.Border).
						Gap(8).
						Items(ui.Center).
						Children(func() {
							ui.Icon(c, branding.IconTerminal).Size(14, 14).Color(theme.Primary)
							ui.Wrap(c, g.Command).FontSize(12).Mono().Color(theme.Foreground).Grow(1)
							if ui.Button(c, s.CopySnippet).Icon(branding.IconCopy).Outline().Small().Clicked() {
								cmd := g.Command
								c.After(func() { m.copySnippet(cmd) })
							}
						})

					ui.Flow(c).FillWidth().Gap(10).Children(func() {
						if ui.Button(c, g.CTA).Icon(branding.IconDownload).Small().Clicked() {
							target := g.AssetURL
							c.After(func() { m.openURL(target) })
						}
						if ui.Button(c, s.OpenRelease).Icon(branding.IconExternal).Outline().Small().Clicked() {
							c.After(func() { m.openURL(releasesURL) })
						}
					})
				})
			})
	})
}

func (m *SiteModel) paintCLISection(c ui.C, wide bool) {
	s := m.S()
	theme := c.Theme()
	cli := getCLIExamples(m.lang)
	mods := getModules(m.lang)

	ui.Column(c).FillWidth().Gap(22).Children(func() {
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Wrap(c, s.CLITitle).FontSize(24).Bold().Color(theme.Foreground).FillWidth()
			ui.Wrap(c, s.CLISub).FontSize(14).Color(theme.MutedForeground).FillWidth()
		})

		minCell := float32(420)
		if !wide {
			minCell = 260
		}
		ui.Grid(c, minCell).FillWidth().Gap(12).Children(func() {
			for i, ex := range cli {
				ui.Column(c.KeyInt(i)).
					FillWidth().
					Pad(14).
					Gap(8).
					Radius(10).
					Background(theme.Card).
					Border(1, theme.Border).
					Children(func() {
						ui.Wrap(c, ex.Title).FontSize(13).Bold().Color(theme.Foreground).FillWidth()
						ui.Row(c).
							FillWidth().
							PadX(10).
							PadY(8).
							Radius(8).
							Background(theme.Background).
							Border(1, theme.Border).
							Gap(8).
							Items(ui.Center).
							Children(func() {
								ui.Wrap(c, ex.Command).FontSize(12).Mono().Color(theme.Primary).Grow(1)
								if ui.Button(c.Key("copy-cli-"+fmt.Sprint(i)), "").Icon(branding.IconCopy).IconOnly().Outline().XSmall().Tooltip(s.CopyCmdLabel).Clicked() {
									cmd := ex.Command
									c.After(func() { m.copySnippet(cmd) })
								}
							})
					})
			}
		})

		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Wrap(c, s.ModulesTitle).FontSize(22).Bold().Color(theme.Foreground).FillWidth()
			ui.Wrap(c, s.ModulesSub).FontSize(14).Color(theme.MutedForeground).FillWidth()
		})

		ui.Column(c).
			FillWidth().
			Pad(14).
			Gap(8).
			Radius(12).
			Background(theme.Card).
			Border(1, theme.Border).
			Children(func() {
				for i, mod := range mods {
					ui.Row(c.KeyInt(i)).
						FillWidth().
						PadX(10).
						PadY(8).
						Radius(8).
						Background(theme.Background).
						Gap(12).
						Items(ui.Center).
						Children(func() {
							ui.Text(c, mod.Pkg).FontSize(12).Mono().Bold().Color(theme.Primary).Width(175)
							ui.Wrap(c, mod.Role).FontSize(13).Color(theme.Foreground).Grow(1)
						})
				}
			})
	})
}

func (m *SiteModel) paintFooter(c ui.C, wide bool) {
	s := m.S()
	theme := c.Theme()

	ui.Column(c).FillWidth().Gap(14).PadTop(12).PadBottom(24).Children(func() {
		ui.Divider(c)
		footerRow := ui.Row(c).FillWidth().Gap(12).Items(ui.Center)
		if !wide {
			footerRow = ui.Column(c).FillWidth().Gap(12)
		}
		footerRow.Children(func() {
			ui.Row(c).Gap(10).Items(ui.Center).Children(func() {
				iconBmp := branding.AppIconLightBitmap()
				if branding.ThemeIsDark(m.ThemeID) {
					iconBmp = branding.AppIconDarkBitmap()
				}
				ui.Image(c, iconBmp).Size(28, 28)
				ui.Column(c).Gap(2).Children(func() {
					ui.Text(c, s.FooterTagline).FontSize(13).Bold().Color(theme.Foreground)
					ui.Text(c, s.FooterBuilt).FontSize(12).Muted()
				})
			})
			if wide {
				ui.Spacer(c)
			}
			ui.Flow(c).Gap(6).Children(func() {
				if ui.Button(c, "GitHub").Icon(branding.IconGitHub).Ghost().Small().Clicked() {
					c.After(func() { m.openURL(repoURL) })
				}
				if ui.Button(c, s.ReleasesBtn).Icon(branding.IconDownload).Ghost().Small().Clicked() {
					c.After(func() { m.openURL(releasesURL) })
				}
				if ui.Button(c, "Viva UI").Icon(branding.IconExternal).Ghost().Small().Clicked() {
					c.After(func() { m.openURL(vivaURL) })
				}
				if ui.Button(c, s.FooterLicense).Ghost().Small().Clicked() {
					c.After(func() { m.openURL(licenseURL) })
				}
				if ui.Button(c, "Issues").Ghost().Small().Clicked() {
					c.After(func() { m.openURL(issuesURL) })
				}
			})
		})
	})
}
