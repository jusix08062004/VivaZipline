package uiapp

import (
	"context"
	"fmt"
	"time"

	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/result"

	"vivazipline/internal/engine"
)

const (
	repoURL      = "https://github.com/jusix08062004/VivaZipline"
	authorURL    = "https://github.com/jusix08062004"
	licenseURL   = "https://github.com/jusix08062004/VivaZipline/blob/main/LICENSE"
	vivaRepoURL  = "https://github.com/vivaui/viva"
	changelogURL = "https://jusix08062004.github.io/VivaZipline/#/changelog"
)

// OpenAboutModal opens the About dialog and ensures release history is loaded dynamically.
func (m *Model) OpenAboutModal() {
	m.AboutOpen = true
	m.loadRemoteChangelog(false)
}

func (m *Model) loadRemoteChangelog(force bool) {
	if m.ReleasesLoading {
		return
	}
	if m.ReleasesLoaded && !force && len(m.RemoteReleases) > 0 {
		return
	}
	dataDir := ""
	if m.Manager != nil {
		dataDir = m.Manager.DataDir()
	}
	if m.Manager == nil && !force {
		return
	}
	m.ReleasesLoading = true
	m.ReleasesErr = ""
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		entries, err := engine.FetchReleaseChangelog(ctx, dataDir)
		m.Post(func() {
			m.ReleasesLoading = false
			if err != nil {
				m.ReleasesErr = err.Error()
			} else {
				m.ReleasesLoaded = true
			}
			if len(entries) > 0 {
				m.RemoteReleases = entries
			}
		})
	}()
}

func (m *Model) paintAboutModal() {
	t := m.T()
	theme := ui.PageTheme()
	upd := m.Snap.Update
	isChecking := upd != nil && upd.Checking
	isBusy := isChecking || (upd != nil && (upd.State == "downloading" || upd.State == "verifying" || upd.State == "installing"))

	modalH := min(float32(650), max(ui.PageBounds().Height-36, 320))
	ui.Modal(&m.AboutOpen, t.AboutTitle, ui.ModalSpec{
		Width:  560,
		Height: modalH,
	}, func() {
		ui.Scroll().Scrollbars().Fill().PadSides(2, 12, 8, 2).Children(func() {
			ui.Column().FillWidth().Gap(10).PadY(2).Children(func() {
				ui.Row().FillWidth().Gap(14).Items(ui.Center).Children(func() {
					ui.Image(m.AppIconBitmap()).Size(56, 56)
					ui.Column().Grow(1).Gap(4).Items(ui.Start).Children(func() {
						ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
							ui.Text("VivaZipline").FontSize(20).Bold().Color(theme.Foreground)
							ui.Text(AppVersion).
								FontSize(11).
								Bold().
								Mono().
								Color(theme.Primary).
								Background(theme.Primary.WithAlpha(0.14)).
								Radius(6).
								PadX(8).
								PadY(3)
						})
						ui.Text(engine.VersionText()).FontSize(11).Mono().Muted()
						ui.Paragraph(t.AboutDesc, 3).
							FontSize(12).
							Color(theme.Foreground.WithAlpha(0.86)).
							FillWidth()
					})
				})

				m.paintUpdateCard(upd)

				ui.Column().
					FillWidth().
					Items(ui.Start).
					Pad(14).
					Gap(8).
					Radius(10).
					Background(theme.Muted.WithAlpha(0.45)).
					Border(1, theme.Border).
					Children(func() {
						ui.Text(t.AboutLinksHeader).FontSize(12).Bold().Color(theme.Foreground).FillWidth()
						ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
							repoBtn := ui.Button(t.AboutRepo).
								Icon(iconGitHub).
								Outline().
								Height(32).
								Basis(0).
								Grow(1).
								Tooltip(repoURL)
							if hoverScaleIcon(repoBtn, 0.12).Clicked() {
								ui.After(func() { m.openExternalURL(repoURL) })
							}
							authorBtn := ui.Button(t.AboutAuthor + ": jusix08062004").
								Icon(iconExternal).
								Outline().
								Height(32).
								Basis(0).
								Grow(1).
								Tooltip(authorURL)
							if hoverScaleIcon(authorBtn, 0.12).Clicked() {
								ui.After(func() { m.openExternalURL(authorURL) })
							}
						})
						ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
							vivaBtn := ui.Button("Viva").
								Icon(iconExternal).
								Outline().
								Height(32).
								Basis(0).
								Grow(1).
								Tooltip(vivaRepoURL)
							if hoverScaleIcon(vivaBtn, 0.12).Clicked() {
								ui.After(func() { m.openExternalURL(vivaRepoURL) })
							}
							licBtn := ui.Button(t.AboutLicense + ": MIT").
								Icon(iconExternal).
								Outline().
								Height(32).
								Basis(0).
								Grow(1).
								Tooltip(licenseURL)
							if hoverScaleIcon(licBtn, 0.12).Clicked() {
								ui.After(func() { m.openExternalURL(licenseURL) })
							}
						})
					})

				m.paintAboutChangelogCard()
			})
		})
	}, func() {
		chkBtn := applyActionButtonState(
			ui.Button(t.CheckUpdates).Icon(iconRefresh).Outline(),
			t.CheckUpdates,
			isBusy,
		)
		if isBusy {
			chkBtn.Tooltip(t.CheckingUpdates)
		}
		if chkBtn.Clicked() && !isBusy && m.Manager != nil {
			m.TriggerUpdateCheck()
		}
		if ui.Button(t.Close).Outline().Clicked() {
			m.AboutOpen = false
		}
	})
}

func (m *Model) paintUpdateCard(upd *engine.UpdateView) {
	t := m.T()
	theme := ui.PageTheme()

	ui.Column().
		FillWidth().
		Pad(12).
		Gap(8).
		Radius(10).
		Background(theme.Muted.WithAlpha(0.55)).
		Border(1, theme.Border).
		Children(func() {
			switch {
			case upd != nil && upd.Checking:
				ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Spinner().Size(14, 14)
					ui.Text(t.CheckingUpdates).FontSize(12).Bold().Color(theme.Foreground)
				})

			case upd != nil && (upd.State == "downloading" || upd.State == "verifying"):
				ui.Row().FillWidth().Items(ui.Center).Children(func() {
					ui.Text(fmt.Sprintf(t.UpdateDownloading, upd.Pct)).FontSize(12).Bold().Color(theme.Foreground).Grow(1)
					ui.Text(fmt.Sprintf("%d%%", upd.Pct)).FontSize(12).Mono().Color(theme.Foreground.WithAlpha(0.86))
				})
				ui.Progress(min(max(float32(upd.Pct)/100, 0), 1)).FillWidth().Height(8)

			case upd != nil && upd.State == "installing":
				ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Spinner().Size(14, 14)
					label := t.UpdateInstalling
					if upd.Step != "" {
						label += " (" + upd.Step + ")"
					}
					ui.Text(label).FontSize(12).Bold().Color(theme.Primary).Grow(1).Ellipsis()
				})

			case upd != nil && upd.Error != "":
				ui.Paragraph(upd.Error, 3).FontSize(12).Color(theme.Danger).FillWidth()
				if upd.Page != "" {
					if ui.Button(t.UpdateOpenRelease).Icon(iconExternal).Outline().Small().Clicked() {
						m.OpenUpdateReleasePage()
					}
				}

			case upd != nil && upd.Version != "":
				ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Icon(iconDownload).Size(15, 15).Color(theme.Primary)
					ui.Text(fmt.Sprintf(t.UpdateAvailableFmt, upd.Version)).FontSize(13).Bold().Color(theme.Primary).Grow(1)
				})
				for i, note := range upd.Notes {
					if i >= 4 {
						break
					}
					ui.Paragraph("• "+note, 2).FontSize(11).Muted().FillWidth()
				}
				ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
					if upd.Install {
						btn := ui.Button(t.UpdateNow).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Small().Transition()
						if hoverScaleIcon(btn, 0.12).Clicked() {
							m.BeginUpdateInModal()
						}
					} else if upd.URL != "" {
						btn := ui.Button(t.UpdateDownloadPkg).Icon(iconDownload).Outline().Small()
						if hoverScaleIcon(btn, 0.12).Clicked() {
							m.TriggerUpdateDownload()
						}
					}
					if upd.Page != "" {
						if ui.Button(t.UpdateOpenRelease).Icon(iconExternal).Ghost().Small().Clicked() {
							m.OpenUpdateReleasePage()
						}
					}
				})

			case upd != nil && upd.Checked > 0:
				ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Icon(iconCheckCircle).Size(15, 15).Color(theme.Success)
					ui.Text(t.UpToDate).FontSize(12).Bold().Color(theme.Success)
				})

			default:
				ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Icon(iconInfo).Size(14, 14).Color(theme.MutedForeground)
					ui.Text(t.CheckUpdates).FontSize(12).Muted().Grow(1)
				})
			}
		})
}

func (m *Model) paintUpdateModal() {
	if !m.UpdateModalOpen {
		return
	}
	t := m.T()
	theme := ui.PageTheme()
	upd := m.Snap.Update
	if m.Manager != nil {
		if latest := m.Manager.UpdateStateSnapshot(); latest != nil {
			upd = latest
		}
	}

	ui.Modal(&m.UpdateModalOpen, t.UpdateModalTitle, ui.ModalSpec{
		Width: 480,
	}, func() {
		ui.Column().FillWidth().Gap(12).Children(func() {
			if upd == nil || upd.Checking {
				ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Spinner().Size(16, 16)
					ui.Text(t.CheckingUpdates).FontSize(13).Bold().Color(theme.Foreground)
				})
				return
			}

			if upd.Version != "" {
				ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Icon(iconDownload).Size(16, 16).Color(theme.Primary)
					ui.Text(fmt.Sprintf(t.UpdateAvailableFmt, upd.Version)).FontSize(14).Bold().Color(theme.Primary).Grow(1)
					ui.Text("v" + AppVersion + " -> v" + upd.Version).
						FontSize(11).
						Mono().
						Color(theme.Foreground.WithAlpha(0.85)).
						Background(theme.Muted).
						Radius(6).
						PadX(8).
						PadY(3)
				})
			}

			switch upd.State {
			case "downloading":
				ui.Column().FillWidth().Pad(12).Gap(8).Radius(10).Background(theme.Muted.WithAlpha(0.5)).Border(1, theme.Border).Children(func() {
					ui.Row().FillWidth().Items(ui.Center).Children(func() {
						ui.Text(fmt.Sprintf(t.UpdateDownloading, upd.Pct)).FontSize(12).Bold().Color(theme.Foreground).Grow(1)
						ui.Text(fmt.Sprintf("%d%%", upd.Pct)).FontSize(12).Mono().Color(theme.Primary)
					})
					ui.Progress(min(max(float32(upd.Pct)/100, 0), 1)).FillWidth().Height(8)
				})

			case "verifying":
				ui.Column().FillWidth().Pad(12).Gap(8).Radius(10).Background(theme.Muted.WithAlpha(0.5)).Border(1, theme.Border).Children(func() {
					ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
						ui.Spinner().Size(14, 14)
						ui.Text(t.UpdateVerifying).FontSize(12).Bold().Color(theme.Foreground).Grow(1)
					})
					ui.Progress(1).FillWidth().Height(8).Status(ui.StatusSuccess)
				})

			case "installing":
				ui.Row().FillWidth().Pad(12).Gap(8).Radius(10).Background(theme.Muted.WithAlpha(0.5)).Border(1, theme.Border).Items(ui.Center).Children(func() {
					ui.Spinner().Size(14, 14)
					label := t.UpdateInstalling
					if upd.Step != "" {
						label += " (" + upd.Step + ")"
					}
					ui.Text(label).FontSize(12).Bold().Color(theme.Primary).Grow(1).Ellipsis()
				})

			default:
				if upd.Error != "" {
					result.View(result.Spec{
						Status:      ui.StatusDanger,
						Title:       t.StatusError,
						Description: upd.Error,
					}, nil).FillWidth()
				} else if upd.Version == "" && upd.Checked > 0 {
					result.View(result.Spec{
						Status: ui.StatusSuccess,
						Title:  t.UpToDate,
					}, nil).FillWidth()
				}
			}

			if len(upd.Notes) > 0 {
				ui.Column().FillWidth().Pad(10).Gap(4).Radius(8).Background(theme.Muted.WithAlpha(0.35)).Border(1, theme.Border).Children(func() {
					for i, note := range upd.Notes {
						if i >= 5 {
							break
						}
						ui.Paragraph("• "+note, 2).FontSize(11).Muted().FillWidth()
					}
				})
			}
		})
	}, func() {
		if upd != nil && upd.Page != "" {
			if ui.Button(t.UpdateOpenRelease).Icon(iconExternal).Outline().Clicked() {
				m.OpenUpdateReleasePage()
			}
		}
		if upd != nil && upd.Version != "" && upd.State != "downloading" && upd.State != "verifying" && upd.State != "installing" {
			btnLbl := t.UpdateNow
			if upd.Error != "" {
				btnLbl = t.UpdateRetry
			}
			if upd.Install {
				if ui.Button(btnLbl).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Transition().Clicked() {
					m.TriggerUpdateInstall()
				}
			} else if upd.URL != "" {
				if ui.Button(t.UpdateDownloadPkg).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Clicked() {
					m.TriggerUpdateDownload()
					m.UpdateModalOpen = false
				}
			}
		}
		closeLbl := t.Close
		if upd != nil && (upd.State == "downloading" || upd.State == "verifying" || upd.State == "installing") {
			closeLbl = t.UpdateHide
		}
		if ui.Button(closeLbl).Outline().Clicked() {
			m.UpdateModalOpen = false
		}
	})
}

type aboutChangelogEntry struct {
	Version string
	Date    string
	Items   []string
}

func aboutChangelogEntries(lang string) []aboutChangelogEntry {
	if lang == "ru" {
		return []aboutChangelogEntry{
			{
				Version: "v0.4.27",
				Date:    "2026-12-29",
				Items: []string{
					"Добавлен QR-код для быстрой передачи ссылок и magnet-ссылок на телефон из контекстного меню и панели деталей.",
					"Улучшены торрент-меню, выбор файлов и 4-вкладочный инспектор торрентов в приложении Android.",
				},
			},
			{
				Version: "v0.4.26",
				Date:    "2026-12-27",
				Items: []string{
					"Исправлено открытие .torrent-файлов: окно приложения теперь сразу появляется из трея (или при холодном запуске) вместе с меню торрента.",
				},
			},
			{
				Version: "v0.4.25",
				Date:    "2026-12-27",
				Items: []string{
					"Исправлено открытие завершённых торрент-файлов во время раздачи на Windows.",
					"Улучшен инспектор торрентов: трекеры перенесены наверх, исправлены обрезанные вкладки, грамматика счётчика пиров и отображение статуса «Готово».",
					"Панель деталей теперь автоматически закрывается после очистки выбранной завершённой загрузки.",
					"Добавлено обновление просроченных ссылок для возобновления прерванных HTTP-загрузок и динамическая история версий с GitHub.",
				},
			},
			{
				Version: "v0.4.24",
				Date:    "2026-12-27",
				Items: []string{
					"Повышена надёжность сохранения очереди и настроек при закрытии приложения.",
				},
			},
			{
				Version: "v0.4.23",
				Date:    "2026-12-27",
				Items: []string{
					"Расширен интерфейс добавления торрентов: выбор .torrent-файлов, список файлов с приоритетами, сводка метаданных и последовательная загрузка.",
					"Обновлён 5-вкладочный инспектор торрентов (карта кусков, файлы, пиры и трекеры), контекстное меню и вкладка настроек «Торренты».",
				},
			},
			{
				Version: "v0.4.22",
				Date:    "2026-12-23",
				Items: []string{
					"Обновлён графический движок интерфейса, улучшены элементы управления и сохранены фирменные цветовые палитры.",
				},
			},
			{
				Version: "v0.4.21",
				Date:    "2026-12-23",
				Items: []string{
					"Улучшено выравнивание кнопок проверки обновлений, истории версий и GitHub в приложении для Android.",
				},
			},
			{
				Version: "v0.4.20",
				Date:    "2026-12-22",
				Items: []string{
					"Добавлен встроенный раздел истории версий в окно «О программе».",
					"Путь хранения настроек и кэша профиля приведён к директории VivaZipline.",
				},
			},
			{
				Version: "v0.4.19",
				Date:    "2026-12-13",
				Items: []string{
					"Устранён показ окна при тихом автозапуске Windows.",
					"Повышена чёткость границ и разделителей во всех 6 темах оформления.",
					"Обновлён выбор темы и языка в настройках Android и убрано наложение уведомлений.",
				},
			},
			{
				Version: "v0.4.18",
				Date:    "2026-12-12",
				Items: []string{
					"Исправлено открытие скачанных файлов на Windows, расширено контекстное меню и добавлена автогруппировка по папкам.",
					"Снижено потребление памяти в BitTorrent и добавлено окно прогресса автообновления.",
				},
			},
		}
	}
	return []aboutChangelogEntry{
		{
			Version: "v0.4.27",
			Date:    "2026-12-29",
			Items: []string{
				"Added QR code sharing from the download context menu and details header to transfer HTTP/magnet links to mobile.",
				"Upgraded the Android torrent Add dialog, 4-tab Torrent Details sheet, and BitTorrent settings.",
			},
		},
		{
			Version: "v0.4.26",
			Date:    "2026-12-27",
			Items: []string{
				"Fixed opening .torrent files so the main window immediately shows from the tray (or on cold launch) with the Add Torrent dialog.",
			},
		},
		{
			Version: "v0.4.25",
			Date:    "2026-12-27",
			Items: []string{
				"Fixed opening completed torrent files on Windows while seeding.",
				"Polished Torrent Inspector: Trackers shown above Peers, wider window & responsive tab labels, clean ETA & plural formatting.",
				"Automatically closed the empty Details panel after clearing the selected download.",
				"Added HTTP URL refresh modal to resume expired links from partial progress and dynamic GitHub release history.",
			},
		},
		{
			Version: "v0.4.24",
			Date:    "2026-12-27",
			Items: []string{
				"Improved clean queue and settings persistence on application shutdown.",
			},
		},
		{
			Version: "v0.4.23",
			Date:    "2026-12-27",
			Items: []string{
				"Enhanced torrent Add dialog with .torrent picker, metadata summary card, per-file selection & priorities, and sequential options.",
				"Added 5-tab Torrent Inspector (piece map, live files, peers & trackers), torrent context menu actions, and a Torrents settings tab.",
			},
		},
		{
			Version: "v0.4.22",
			Date:    "2026-12-23",
			Items: []string{
				"Upgraded the GPU UI engine with modern controls while preserving Light and Dark signature palettes.",
			},
		},
		{
			Version: "v0.4.21",
			Date:    "2026-12-23",
			Items: []string{
				"Aligned Check Updates, Changelog, and GitHub buttons cleanly inside the Android About card.",
			},
		},
		{
			Version: "v0.4.20",
			Date:    "2026-12-22",
			Items: []string{
				"Added a built-in Changelog section inside the About dialog.",
				"Unified application settings and cache storage path under VivaZipline.",
			},
		},
		{
			Version: "v0.4.19",
			Date:    "2026-12-13",
			Items: []string{
				"Eliminated the brief startup window flash on silent Windows autostart.",
				"Strengthened border and divider contrast across all 6 desktop and Android themes.",
				"Redesigned Android theme and language selectors and prevented Toast stacking.",
			},
		},
		{
			Version: "v0.4.18",
			Date:    "2026-12-12",
			Items: []string{
				"Fixed Windows file opening, expanded context menu actions, and added category folder auto-grouping.",
				"Reduced BitTorrent memory footprint and added an in-app update progress modal.",
			},
		},
	}
}

func (m *Model) resolvedAboutChangelogEntries() []aboutChangelogEntry {
	if len(m.RemoteReleases) > 0 {
		out := make([]aboutChangelogEntry, 0, len(m.RemoteReleases))
		for _, r := range m.RemoteReleases {
			items := r.NotesForLang(m.Lang)
			if len(items) == 0 {
				continue
			}
			out = append(out, aboutChangelogEntry{
				Version: r.Version,
				Date:    r.Date,
				Items:   items,
			})
		}
		if len(out) > 0 {
			return out
		}
	}
	return aboutChangelogEntries(m.Lang)
}

func (m *Model) paintAboutChangelogCard() {
	t := m.T()
	theme := ui.PageTheme()
	entries := m.resolvedAboutChangelogEntries()

	ui.Column().
		FillWidth().
		Items(ui.Start).
		Pad(14).
		Gap(10).
		Radius(10).
		Background(theme.Muted.WithAlpha(0.45)).
		Border(1, theme.Border).
		Children(func() {
			ui.Row().FillWidth().Gap(6).Items(ui.Center).Children(func() {
				ui.Text(t.AboutChangelogHeader).FontSize(12).Bold().Color(theme.Foreground).Grow(1)
				if m.ReleasesLoading {
					ui.Spinner().Small()
				}
				if m.Manager != nil {
					refBtn := ui.Button(t.ChangelogRefresh).
						Icon(iconRefresh).
						Ghost().
						XSmall().
						IconOnly().
						Tooltip(t.ChangelogRefresh).
						Disabled(m.ReleasesLoading)
					if hoverRotateIcon(refBtn, 180).Clicked() {
						ui.After(func() { m.loadRemoteChangelog(true) })
					}
				}
				webBtn := ui.Button(t.UpdateOpenRelease).
					Icon(iconExternal).
					Ghost().
					XSmall().
					Tooltip(changelogURL)
				if hoverScaleIcon(webBtn, 0.12).Clicked() {
					ui.After(func() { m.openExternalURL(changelogURL) })
				}
			})

			for idx, entry := range entries {
				if idx > 0 {
					ui.Divider()
				}
				ui.Column().FillWidth().Gap(4).Children(func() {
					ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
						verBg := theme.Muted
						verFg := theme.Foreground
						if idx == 0 {
							verBg = theme.Primary.WithAlpha(0.16)
							verFg = theme.Primary
						}
						ui.Text(entry.Version).
							FontSize(11).
							Bold().
							Mono().
							Color(verFg).
							Background(verBg).
							Radius(5).
							PadX(7).
							PadY(2)
						ui.Text(entry.Date).FontSize(11).Muted()
					})
					for _, note := range entry.Items {
						ui.Paragraph("• "+note, 3).
							FontSize(11).
							Color(theme.Foreground.WithAlpha(0.84)).
							FillWidth()
					}
				})
			}
		})
}
