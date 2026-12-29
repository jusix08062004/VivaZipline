package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/vivaui/viva/app"
	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/alert"
	"github.com/vivaui/viva/ui/skeleton"
	"github.com/vivaui/viva/ui/tag"

	"vivazipline/internal/engine"
)

// OpenGrabModal opens the Site Grabber dialog with optional initial URL.
func (m *Model) OpenGrabModal(initialURL string) {
	t := m.T()
	g := &m.Grab
	g.Open = true
	g.FromPage = false
	g.ShowAdvanced = false
	g.Title = t.GrabSiteTitle
	g.URL = strings.TrimSpace(initialURL)
	if g.URL == "" {
		if clip, err := app.ClipboardText(); err == nil {
			if parsed, ok := engine.ParseHTTPURL(clip); ok && !engine.IsMagnet(parsed) {
				g.URL = parsed
			}
		}
	}
	g.Dir = m.Add.Dir
	if m.Manager != nil {
		st := m.Manager.SettingsSnapshot()
		if g.Dir == "" {
			g.Dir = st.DownloadDir
		}
		g.Projects = m.Manager.GrabProjects()
	}
	g.SessionID = ""
	g.JobID = ""
	g.Job = nil
	g.Error = ""
	g.Search = ""
	g.CatFilter = 0
	g.Selected = map[string]bool{}
	if g.MaxPages < 1 {
		g.MaxPages = 150
	}
	if len(g.Exts) == 0 {
		g.Exts = ""
	}
	g.Robots = true
	if g.Alert != nil {
		g.Alert.Reopen()
	}
}

// OpenGrabFromJob opens the grabber dialog bound to an existing page-links or crawl job.
func (m *Model) OpenGrabFromJob(jobID, pageURL, title string, fromPage bool) {
	t := m.T()
	m.OpenGrabModal(pageURL)
	g := &m.Grab
	g.FromPage = fromPage
	if strings.TrimSpace(title) != "" {
		g.Title = title
	} else if fromPage {
		g.Title = t.GrabLinksTitle
	}
	g.JobID = jobID
	m.refreshGrabJob(true)
}

// OpenGrabFromSession opens the Site Grabber pre-bound to a browser sign-in session.
func (m *Model) OpenGrabFromSession(pageURL, title, sessionID string) {
	m.OpenGrabModal(pageURL)
	g := &m.Grab
	if strings.TrimSpace(title) != "" {
		g.Title = title
	}
	g.SessionID = sessionID
}

func (m *Model) refreshGrabJob(selectAllNew bool) {
	g := &m.Grab
	if m.Manager == nil || g.JobID == "" {
		return
	}
	jv, ok := m.Manager.GrabJobSnapshot(g.JobID)
	if !ok || jv == nil {
		return
	}
	prevCount := 0
	if g.Job != nil {
		prevCount = len(g.Job.Files)
	}
	g.Job = jv
	g.LastPoll = time.Now()
	if g.Selected == nil {
		g.Selected = map[string]bool{}
	}
	if selectAllNew || len(jv.Files) > prevCount {
		for _, f := range jv.Files {
			if _, exists := g.Selected[f.URL]; !exists {
				g.Selected[f.URL] = true
			}
		}
	}
}

func (m *Model) startGrabScan() {
	g := &m.Grab
	t := m.T()
	u := strings.TrimSpace(g.URL)
	if _, ok := engine.ParseHTTPURL(u); !ok || engine.IsMagnet(u) {
		g.Error = t.AddErrInvalidURL
		if g.Alert != nil {
			g.Alert.Reopen()
		}
		return
	}
	if m.Manager == nil {
		return
	}
	scope := "site"
	switch g.ScopeIdx {
	case 1:
		scope = "domain"
	case 2:
		scope = "folder"
	}
	opts := engine.GrabOptions{
		URL:      u,
		Depth:    min(max(int(g.Depth), 0), 6),
		Scope:    scope,
		Exts:     strings.TrimSpace(g.Exts),
		Robots:   g.Robots,
		Sitemap:  g.Sitemap,
		MaxPages: min(max(int(g.MaxPages), 1), 5000),
		Session:  g.SessionID,
	}
	jv, err := m.Manager.StartGrab(opts, "")
	if err != nil {
		g.Error = err.Error()
		if g.Alert != nil {
			g.Alert.Reopen()
		}
		return
	}
	g.Error = ""
	g.FromPage = false
	g.JobID = jv.ID
	g.Job = jv
	g.Selected = map[string]bool{}
}

func grabMatchesCategory(cat string, filterIdx int) bool {
	if filterIdx <= 0 {
		return true
	}
	c := strings.ToLower(cat)
	switch filterIdx {
	case 1:
		return strings.Contains(c, "video")
	case 2:
		return strings.Contains(c, "audio") || strings.Contains(c, "music")
	case 3:
		return strings.Contains(c, "image") || strings.Contains(c, "picture")
	case 4:
		return strings.Contains(c, "archive") || strings.Contains(c, "compress")
	case 5:
		return strings.Contains(c, "doc")
	case 6:
		return strings.Contains(c, "program") || strings.Contains(c, "app")
	default:
		return true
	}
}

func (m *Model) filteredGrabFiles() []engine.GrabFile {
	g := &m.Grab
	if g.Job == nil {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(g.Search))
	out := make([]engine.GrabFile, 0, len(g.Job.Files))
	for _, f := range g.Job.Files {
		if !grabMatchesCategory(f.Category, g.CatFilter) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(f.Name), q) &&
			!strings.Contains(strings.ToLower(f.URL), q) &&
			!strings.Contains(strings.ToLower(f.Text), q) {
			continue
		}
		out = append(out, f)
	}
	return out
}

func (m *Model) paintGrabModal() {
	if !m.Grab.Open {
		return
	}
	t := m.T()
	g := &m.Grab
	theme := vivaui.PageTheme()

	// Refresh job live while scanning and request periodic redraws so found files stream in.
	if g.JobID != "" && m.Manager != nil {
		m.refreshGrabJob(false)
		if g.Job != nil && g.Job.State == "running" {
			if c := vivaui.Canvas(); c != nil {
				c.RequestFrame()
			}
		}
	}

	isRunning := g.Job != nil && g.Job.State == "running"
	filtered := m.filteredGrabFiles()
	selURLs := make([]string, 0, len(filtered))
	for _, f := range filtered {
		if g.Selected[f.URL] {
			selURLs = append(selURLs, f.URL)
		}
	}

	catLabel := func(i int) string {
		switch i {
		case 0:
			return t.GrabCatAll
		case 1:
			return t.CatVideo
		case 2:
			return t.GrabCatMusic
		case 3:
			return t.GrabCatImages
		case 4:
			return t.GrabCatArchives
		case 5:
			return t.GrabCatDocs
		case 6:
			return t.GrabCatPrograms
		default:
			return ""
		}
	}

	catPresetExts := func(i int) string {
		switch i {
		case 1:
			return "mp4,mkv,webm,avi,mov"
		case 2:
			return "mp3,flac,wav,aac,ogg,m4a"
		case 3:
			return "jpg,jpeg,png,webp,gif,svg"
		case 4:
			return "zip,rar,7z,tar,gz,xz"
		case 5:
			return "pdf,docx,xlsx,pptx,epub,txt"
		case 6:
			return "exe,msi,dmg,pkg,deb,rpm,apk,AppImage"
		default:
			return ""
		}
	}

	modalW := min(float32(720), max(vivaui.PageBounds().Width-32, 360))
	modalH := min(float32(660), max(vivaui.PageBounds().Height-36, 360))
	title := g.Title
	if title == "" {
		title = t.GrabSiteTitle
	}

	vivaui.Modal(&g.Open, title, vivaui.ModalSpec{
		Description: t.GrabSiteDesc,
		Width:       modalW,
		Height:      modalH,
	}, func() {
		vivaui.Column().Fill().Gap(10).Children(func() {
			if g.Error != "" && g.Alert != nil {
				if g.Alert.Closed() {
					g.Alert.Reopen()
				}
				g.Alert.View(alert.Spec{
					Status:      vivaui.StatusDanger,
					Title:       t.StatusError,
					Description: g.Error,
					Closable:    true,
				}).FillWidth()
			}

			if !g.FromPage {
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					uField := vivaui.TextField(&g.URL, t.AddURLLabel, g.URLPlaceholder()).Grow(1)
					if uField.Submitted() && !isRunning {
						m.startGrabScan()
					}
					if isRunning {
						if vivaui.Button(t.GrabStopScan).Icon(iconPause).DangerOutline().Small().Clicked() && m.Manager != nil {
							m.Manager.StopGrab(g.JobID)
						}
					} else {
						if vivaui.Button(t.GrabStartScan).Icon(iconGlobe).ButtonRecipe(softPrimaryButtonRecipe).Small().Clicked() {
							m.startGrabScan()
						}
					}
				})

				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					vivaui.TextField(&g.Exts, t.GrabExtsLabel, t.GrabExtsHolder).Grow(1)
					advLbl := t.GrabAdvancedOpts
					advBtn := vivaui.Button(advLbl).Icon(iconSettings).Outline().Small()
					if g.ShowAdvanced {
						advBtn = vivaui.Button(advLbl).Icon(iconSettings).ButtonRecipe(softPrimaryButtonRecipe).Small()
					}
					if advBtn.Clicked() {
						g.ShowAdvanced = !g.ShowAdvanced
					}
				})

				vivaui.Flow().FillWidth().Gap(6).Children(func() {
					for i := 0; i <= 6; i++ {
						i := i
						lbl := catLabel(i)
						btn := vivaui.Button(lbl).Outline().XSmall()
						if g.CatFilter == i {
							btn = vivaui.Button(lbl).ButtonRecipe(softPrimaryButtonRecipe).XSmall()
						}
						if btn.Clicked() {
							g.CatFilter = i
							if g.Job == nil {
								g.Exts = catPresetExts(i)
							}
						}
					}
				})

				if g.ShowAdvanced {
					vivaui.Column().FillWidth().Pad(10).Gap(8).Radius(8).Background(theme.Muted.WithAlpha(0.35)).Border(1, theme.Border).Children(func() {
						vivaui.Row().FillWidth().Gap(10).Items(vivaui.Center).Children(func() {
							if g.ScopeGroup != nil {
								g.ScopeGroup.Items(t.GrabScopeSite, t.GrabScopeDomain, t.GrabScopeFolder).Single(&g.ScopeIdx).Small().SizeToFit()
								g.ScopeGroup.View(t.GrabScopeSite)
							}
							if g.DepthInput != nil {
								vivaui.Text(t.GrabDepthLabel + ":").FontSize(11).Muted()
								g.DepthInput.View(t.GrabDepthLabel, &g.Depth).Width(124)
							}
							if g.MaxPgInput != nil {
								vivaui.Text(t.GrabMaxPagesLabel + ":").FontSize(11).Muted()
								g.MaxPgInput.View(t.GrabMaxPagesLabel, &g.MaxPages).Width(144)
							}
						})
						vivaui.Flow().FillWidth().Gap(12).Children(func() {
							vivaui.Checkbox(&g.Robots, t.GrabRobots)
							vivaui.Checkbox(&g.Sitemap, t.GrabSitemap)
							vivaui.Checkbox(&g.KeepDirs, t.GrabKeepDirs)
						})
					})
				}
			}

			vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
				vivaui.TextField(&g.Search, t.SearchLabel, t.GrabFilterSearch).Icon(iconSearch).Grow(1)
				vivaui.Select(&g.CatFilter, []int{0, 1, 2, 3, 4, 5, 6}, catLabel).Width(170).Label(t.Categories)
			})

			vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
				if g.Job != nil {
					vivaui.Text(fmt.Sprintf(t.GrabStatsFmt, g.Job.Pages, len(g.Job.Files), g.Job.Queued)).
						FontSize(11).
						Bold().
						Color(theme.Primary).
						Grow(1)
				} else {
					vivaui.Spacer()
				}
				if vivaui.Button(t.TorSelectAll).Ghost().XSmall().Disabled(len(filtered) == 0).Clicked() {
					for _, f := range filtered {
						g.Selected[f.URL] = true
					}
				}
				if vivaui.Button(t.TorSelectNone).Ghost().XSmall().Disabled(len(filtered) == 0).Clicked() {
					for _, f := range filtered {
						g.Selected[f.URL] = false
					}
				}
			})

			vivaui.Scroll().
				Scrollbars().
				Grow(1).
				FillWidth().
				Radius(8).
				Background(theme.Background).
				Border(1, theme.Border).
				Pad(8).
				Gap(4).
				Children(func() {
					if isRunning && len(filtered) == 0 {
						if g.Skel1 != nil && g.Skel2 != nil {
							g.Skel1.Reset().Text().Size(280, 16).Radius(4)
							skeleton.View("Grabber loading line 1", g.Skel1)
							g.Skel2.Reset().Text().Size(210, 14).Radius(4)
							skeleton.View("Grabber loading line 2", g.Skel2)
						}
						return
					}
					if len(filtered) == 0 {
						if g.Job == nil {
							vivaui.Column().FillWidth().Pad(12).Gap(6).Radius(8).Background(theme.Card).Border(1, theme.Border).Children(func() {
								vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
									vivaui.Icon(iconInfo).Size(15, 15).Color(theme.Primary)
									vivaui.Text(t.GrabIntroTitle).FontSize(12).Bold().Color(theme.Foreground)
								})
								vivaui.Paragraph(t.GrabStepGuide, 3).FontSize(11).Muted().FillWidth()
							})
						}
						if len(g.Projects) > 0 && g.Job == nil {
							vivaui.Text(t.GrabProjectsHeader).FontSize(12).Bold().Color(theme.Foreground)
							for i, p := range g.Projects {
								p := p
								vivaui.KeyInt(i)
								vivaui.Row().FillWidth().Gap(8).Pad(6).Radius(6).Background(theme.Card).Border(1, theme.Border).Items(vivaui.Center).Children(func() {
									vivaui.Column().Grow(1).Gap(2).Children(func() {
										vivaui.Text(p.Name).FontSize(12).Bold().Ellipsis()
										vivaui.Text(p.Opts.URL).FontSize(11).Mono().Muted().Ellipsis()
									})
									if vivaui.Button(t.GrabRunProject).Icon(iconPlay).Outline().XSmall().Clicked() && m.Manager != nil {
										if jv, err := m.Manager.RunGrabProject(p.ID); err == nil && jv != nil {
											g.JobID = jv.ID
											g.Job = jv
										}
									}
									if vivaui.Button(t.Delete).Icon(iconTrash).Ghost().XSmall().Clicked() && m.Manager != nil {
										m.Manager.DeleteGrabProject(p.ID)
										g.Projects = m.Manager.GrabProjects()
									}
								})
							}
							return
						}
						if g.Job != nil {
							vivaui.Text(t.GrabNoFilesFound).FontSize(12).Muted()
						}
						return
					}

					for i, f := range filtered {
						if i >= 400 {
							break
						}
						f := f
						checked := g.Selected[f.URL]
						vivaui.Key(f.URL)
						vivaui.Row().
							FillWidth().
							MinHeight(28).
							PadX(6).
							Gap(8).
							Radius(5).
							Background(theme.Card).
							Items(vivaui.Center).
							Children(func() {
								if vivaui.Checkbox(&checked, "").Label(f.Name).Shrink(0).Changed() {
									g.Selected[f.URL] = checked
								}
								vivaui.Text(middleEllipsisExt(f.Name, 44)).FontSize(12).Color(theme.Foreground).Grow(1).Ellipsis()
								if f.Category != "" {
									_ = tag.View(f.Category, tag.Spec{Size: tag.Small, Outlined: true})
								}
								if f.Ext != "" {
									vivaui.Text("." + f.Ext).FontSize(10).Mono().Muted().Width(48).TextEnd()
								}
							})
					}
				})
		})
	}, func() {
		if !g.FromPage && g.Job != nil && m.Manager != nil {
			if vivaui.Button(t.GrabSaveProject).Icon(iconArchive).Outline().Small().Clicked() {
				p := engine.GrabProject{
					Name: g.Title,
					Opts: g.Job.Opts,
					Dir:  g.Dir,
					Keep: g.KeepDirs,
				}
				if saved, err := m.Manager.SaveGrabProject(p, g.JobID); err == nil && saved != nil {
					g.Projects = m.Manager.GrabProjects()
					m.ShowSuccessToast(saved.Name)
				}
			}
		}
		vivaui.Spacer()
		if vivaui.Button(t.Cancel).Outline().Clicked() {
			g.Open = false
		}
		dlBtn := vivaui.Button(fmt.Sprintf(t.GrabDownloadSelFmt, len(selURLs))).
			Icon(iconDownload).
			ButtonRecipe(softPrimaryButtonRecipe).
			Disabled(len(selURLs) == 0 || g.JobID == "" || m.Manager == nil)
		if dlBtn.Clicked() && m.Manager != nil && len(selURLs) > 0 {
			n, err := m.Manager.AddGrabFiles(engine.GrabAddReq{
				JobID:   g.JobID,
				URLs:    selURLs,
				Dir:     g.Dir,
				Keep:    g.KeepDirs,
				QueueID: "main",
				Start:   true,
			})
			if err != nil {
				g.Error = err.Error()
				return
			}
			g.Open = false
			m.ShowSuccessToast(fmt.Sprintf(t.ImportSuccessFmt, n, t.GrabSiteTitle))
		}
	})
}

func (g *GrabDialogState) URLPlaceholder() string {
	return "https://example.com/files/"
}
