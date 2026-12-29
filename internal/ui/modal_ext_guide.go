package ui

import (
	"fmt"
	"os"
	"path/filepath"

	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/steps"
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
	if exe, err := os.Executable(); err == nil && exe != "" {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "extensions"),
			filepath.Join(exeDir, "build", "extensions"),
			filepath.Join(exeDir, "extension"),
		)
	}
	if wd, err := os.Getwd(); err == nil && wd != "" {
		candidates = append(candidates,
			filepath.Join(wd, "build", "extensions"),
			filepath.Join(wd, "extensions"),
			filepath.Join(wd, "extension"),
			filepath.Join(wd, "..", "..", "build", "extensions"),
			filepath.Join(wd, "..", "..", "extension"),
		)
	}
	target := ""
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			if abs, err := filepath.Abs(p); err == nil {
				target = filepath.Clean(abs)
			} else {
				target = filepath.Clean(p)
			}
			break
		}
	}
	if target == "" {
		m.ShowErrorToast(m.extensionsBaseDir())
		return
	}
	go func() {
		if err := openFolderSafe(target); err != nil {
			m.Post(func() {
				m.ShowErrorToast(err.Error())
			})
		}
	}()
}

func (m *Model) paintExtGuideModal() {
	if !m.ExtGuideOpen {
		return
	}
	t := m.T()
	theme := vivaui.PageTheme()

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

	modalH := min(float32(600), max(vivaui.PageBounds().Height-48, 320))
	vivaui.Modal(&m.ExtGuideOpen, t.ExtGuideTitle, vivaui.ModalSpec{
		Description: t.ExtGuideDesc,
		Width:       540,
		Height:      modalH,
	}, func() {
		vivaui.Column().Fill().Gap(12).Children(func() {
			vivaui.Row().
				FillWidth().
				Pad(10).
				Radius(8).
				Background(theme.Muted.WithAlpha(0.55)).
				Border(1, theme.Border).
				Gap(8).
				Items(vivaui.Center).
				Children(func() {
					vivaui.Row().Size(9, 9).Radius(5).Background(dotCol)
					vivaui.Text(t.BrowserBridgeStatus + ": " + statusTxt).
						FontSize(12).
						Bold().
						Color(theme.Foreground).
						Grow(1)
				})

			vivaui.Tabs(&m.ExtGuideTab, tabIndices3, browserTabLabel).Line()

			guideStep := 0
			if statusKind == bridgeStateConnected {
				guideStep = 2
			}
			extSteps := []steps.Step{
				{Title: t.ExtGuideStepTitle1},
				{Title: t.ExtGuideStepTitle2},
				{Title: t.ExtGuideStepTitle3},
			}
			steps.View("Extension setup progress", &guideStep, steps.Spec{
				Steps: extSteps,
				Size:  steps.Small,
			}).FillWidth()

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

			vivaui.Scroll().Scrollbars().Grow(1).FillWidth().PadSides(2, 12, 4, 2).Gap(10).Children(func() {
				stepCard := func(num, title, code string) {
					vivaui.Key("ext-step-" + num)
					vivaui.Column().
						FillWidth().
						Pad(12).
						Gap(10).
						Radius(10).
						Background(theme.Card).
						Border(1, theme.Border).
						Children(func() {
							vivaui.Row().FillWidth().Gap(10).Items(vivaui.Start).Children(func() {
								vivaui.Row().
									Size(24, 24).
									MinWidth(24).
									Shrink(0).
									Radius(12).
									Background(theme.Primary).
									Center().
									Children(func() {
										vivaui.Text(num).
											FontSize(12).
											Bold().
											Color(theme.PrimaryForeground)
									})
								vivaui.Wrap(title).
									FontSize(12).
									LineHeight(17).
									Color(theme.Foreground).
									Grow(1).
									PadTop(3)
							})
							if code != "" {
								vivaui.Key("ext-pill-" + num)
								vivaui.Row().
									FillWidth().
									Gap(8).
									Items(vivaui.Center).
									Radius(8).
									Background(theme.Muted.WithAlpha(0.45)).
									Border(1, theme.Border.WithAlpha(0.65)).
									PadSides(6, 8, 6, 10).
									Children(func() {
										vivaui.Wrap(code).
											FontSize(12).
											Color(theme.Foreground).
											Grow(1)
										vivaui.Key("ext-copy-" + num)
										copyBtn := vivaui.Button(t.ExtGuideCopy).
											Icon(iconCopy).
											Ghost().
											Small().
											IconOnly().
											Shrink(0).
											Tooltip(t.ExtGuideCopy)
										if hoverScaleIcon(copyBtn, 0.12).Clicked() {
											val := code
											vivaui.After(func() {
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
		openFolderBtn := vivaui.Button(t.ExtGuideOpenFolder).Icon(iconFolder).Outline().Small()
		if hoverScaleIcon(openFolderBtn, 0.12).Clicked() {
			vivaui.After(func() { m.openExtensionsDirectory() })
		}
		if vivaui.Button(t.ExtGuideOpenSettings).Icon(iconSettings).Outline().Small().Clicked() {
			m.ExtGuideOpen = false
			m.OpenSettingsModal(2)
		}
		vivaui.Spacer()
		if vivaui.Button(t.Close).ButtonRecipe(softPrimaryButtonRecipe).Small().Clicked() {
			m.ExtGuideOpen = false
		}
	})
}
