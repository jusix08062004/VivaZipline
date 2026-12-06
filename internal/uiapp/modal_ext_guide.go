package uiapp

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/vivaui/viva/ui"
)

// extensionsBaseDir resolves the full on-disk path to the bundled extensions directory,
// preferring the packaged extensions/ folder beside the executable before dev build paths.
func (m *Model) extensionsBaseDir() string {
	candidates := []string{}
	exeDir := ""
	if exe, err := os.Executable(); err == nil && exe != "" {
		exeDir = filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "extensions"),
			filepath.Join(exeDir, "..", "Resources", "extensions"),
			filepath.Join(exeDir, "..", "extensions"),
		)
	}
	candidates = append(candidates,
		"/usr/share/VivaZipline/extensions",
		"/usr/local/share/VivaZipline/extensions",
	)
	wd, wdErr := os.Getwd()
	if wdErr == nil && wd != "" {
		candidates = append(candidates,
			filepath.Join(wd, "build", "extensions"),
			filepath.Join(wd, "..", "..", "build", "extensions"),
		)
	}
	if exeDir != "" {
		candidates = append(candidates,
			filepath.Join(exeDir, "build", "extensions"),
			filepath.Join(exeDir, "..", "build", "extensions"),
		)
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			if abs, err := filepath.Abs(p); err == nil {
				return filepath.Clean(abs)
			}
			return filepath.Clean(p)
		}
	}
	fallback := ""
	if exeDir != "" {
		fallback = filepath.Join(exeDir, "extensions")
	} else if wdErr == nil && wd != "" {
		fallback = filepath.Join(wd, "extensions")
	}
	if fallback != "" {
		if abs, err := filepath.Abs(fallback); err == nil {
			return filepath.Clean(abs)
		}
		return filepath.Clean(fallback)
	}
	return "extensions"
}

func (m *Model) extensionBrowserPath(browser string) string {
	return filepath.Join(m.extensionsBaseDir(), browser)
}

func (m *Model) openExtensionsDirectory() {
	candidates := []string{m.extensionsBaseDir()}
	if wd, err := os.Getwd(); err == nil && wd != "" {
		candidates = append(candidates,
			filepath.Join(wd, "extension"),
			filepath.Join(wd, "..", "..", "extension"),
		)
	}
	target := ""
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			target = p
			break
		}
	}
	if target == "" {
		return
	}
	go func() {
		_ = openFolderSafe(target)
	}()
}

func (m *Model) paintExtGuideModal(c ui.C) {
	if !m.ExtGuideOpen {
		return
	}
	t := m.T()
	theme := c.Theme()

	browserTabLabel := func(i int) string {
		switch i {
		case 0:
			return "Chrome"
		case 1:
			return "Edge"
		case 2:
			return "Firefox"
		default:
			return ""
		}
	}

	statusTxt, statusKind := m.bridgeIndicatorState()
	dotCol := theme.MutedForeground
	switch statusKind {
	case bridgeStateConnected:
		dotCol = theme.Success
	case bridgeStateWarning:
		dotCol = theme.Danger
	}

	modalH := min(float32(520), max(c.Bounds().Height-48, 320))
	ui.Modal(c, &m.ExtGuideOpen, t.ExtGuideTitle, ui.ModalSpec{
		Description: t.ExtGuideDesc,
		Width:       540,
		Height:      modalH,
	}, func() {
		ui.Column(c).Fill().Gap(12).Children(func() {
			ui.Row(c).
				FillWidth().
				Pad(10).
				Radius(8).
				Background(theme.Muted.WithAlpha(0.55)).
				Border(1, theme.Border).
				Gap(8).
				Items(ui.Center).
				Children(func() {
					ui.Row(c).Size(9, 9).Radius(5).Background(dotCol)
					ui.Text(c, t.BrowserBridgeStatus+": "+statusTxt).
						FontSize(12).
						Bold().
						Color(theme.Foreground).
						Grow(1)
				})

			ui.Tabs(c, &m.ExtGuideTab, tabIndices3, browserTabLabel).Line()

			var addr, step2, folderHint string
			switch m.ExtGuideTab {
			case 1:
				addr = "edge://extensions"
				step2 = t.ExtGuideChromeStep2
				folderHint = m.extensionBrowserPath("edge")
			case 2:
				addr = "about:debugging#/runtime/this-firefox"
				step2 = t.ExtGuideFirefoxStep2
				folderHint = m.extensionBrowserPath("firefox")
			default:
				addr = "chrome://extensions"
				step2 = t.ExtGuideChromeStep2
				folderHint = m.extensionBrowserPath("chrome")
			}

			ui.Scroll(c).Scrollbars().Grow(1).FillWidth().Gap(10).Children(func() {
				stepCard := func(num, title, code string) {
					ui.Column(c).
						FillWidth().
						Pad(12).
						Gap(8).
						Radius(8).
						Background(theme.Card).
						Border(1, theme.Border).
						Children(func() {
							ui.Row(c).FillWidth().Gap(8).Items(ui.Start).Children(func() {
								ui.Row(c).
									Size(22, 22).
									Radius(11).
									Background(theme.Primary).
									Center().
									Children(func() {
										ui.Text(c, num).
											FontSize(11).
											Bold().
											Color(theme.PrimaryForeground)
									})
								ui.Paragraph(c, title, 4).
									FontSize(12).
									Color(theme.Foreground).
									Grow(1)
							})
							if code != "" {
								ui.Row(c.Key("ext-pill-"+num)).
									FillWidth().
									Gap(8).
									Items(ui.Center).
									Radius(6).
									Background(theme.Muted.WithAlpha(0.45)).
									PadSides(5, 8, 5, 10).
									Children(func() {
										ui.Paragraph(c, code, 4).
											FontSize(12).
											Color(theme.Foreground).
											Grow(1)
										copyBtn := ui.Button(c.Key("ext-copy-"+num), t.ExtGuideCopy).
											Icon(iconCopy).
											Ghost().
											Small().
											IconOnly().
											Tooltip(t.ExtGuideCopy)
										if hoverScaleIcon(c, copyBtn, 0.12).Clicked() {
											val := code
											c.After(func() {
												_ = copyClipboardText(val)
												m.ShowSuccessToast(fmt.Sprintf(t.ExtGuideCopied, val))
											})
										}
									})
							}
						})
				}

				stepCard("1", t.ExtGuideStep1, addr)
				stepCard("2", step2, folderHint)
				stepCard("3", t.ExtGuideStep3, "")
			})
		})
	}, func() {
		openFolderBtn := ui.Button(c, t.ExtGuideOpenFolder).Icon(iconFolder).Outline().Small()
		if hoverScaleIcon(c, openFolderBtn, 0.12).Clicked() {
			c.After(func() { m.openExtensionsDirectory() })
		}
		if ui.Button(c, t.ExtGuideOpenSettings).Icon(iconSettings).Outline().Small().Clicked() {
			m.ExtGuideOpen = false
			m.OpenSettingsModal(2)
		}
		ui.Spacer(c)
		if ui.Button(c, t.Close).ButtonRecipe(softPrimaryButtonRecipe).Small().Clicked() {
			m.ExtGuideOpen = false
		}
	})
}
