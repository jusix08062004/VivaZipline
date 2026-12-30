package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/alert"
	"github.com/vivaui/viva/ui/markdown"
	"github.com/vivaui/viva/ui/result"
	"github.com/vivaui/viva/ui/skeleton"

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
	theme := vivaui.PageTheme()
	upd := m.Snap.Update
	isChecking := upd != nil && upd.Checking
	isBusy := isChecking || (upd != nil && (upd.State == "downloading" || upd.State == "verifying" || upd.State == "installing"))

	modalH := min(float32(680), max(vivaui.PageBounds().Height-28, 320))
	compact := vivaui.PageBounds().Height < 580
	linkH := float32(32)
	linkPad := float32(14)
	iconSz := float32(56)
	gapSz := float32(10)
	if compact {
		linkH = 26
		linkPad = 8
		iconSz = 42
		gapSz = 6
	}
	vivaui.Modal(&m.AboutOpen, t.AboutTitle, vivaui.ModalSpec{
		Width:  560,
		Height: modalH,
	}, func() {
		vivaui.Column().Fill().Clip().Gap(gapSz).PadY(2).Children(func() {
			vivaui.Column().FillWidth().Gap(gapSz).Shrink(0).Children(func() {
				vivaui.Row().FillWidth().Gap(14).Items(vivaui.Center).Children(func() {
					vivaui.Image(m.AppIconBitmap()).Size(iconSz, iconSz)
					vivaui.Column().Grow(1).Gap(4).Items(vivaui.Start).Children(func() {
						vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
							vivaui.Text("VivaZipline").FontSize(20).Bold().Color(theme.Foreground)
							vivaui.Text(AppVersion).
								FontSize(11).
								Bold().
								Mono().
								Color(theme.Primary).
								Background(theme.Primary.WithAlpha(0.14)).
								Radius(6).
								PadX(8).
								PadY(3)
						})
						vivaui.Text(engine.VersionText()).FontSize(11).Mono().Muted()
						maxDescLines := 3
						if compact {
							maxDescLines = 2
						}
						vivaui.Paragraph(t.AboutDesc, maxDescLines).
							FontSize(12).
							Color(theme.Foreground.WithAlpha(0.86)).
							FillWidth()
					})
				})

				m.paintUpdateCard(upd, compact)

				vivaui.Column().
					FillWidth().
					Items(vivaui.Start).
					Pad(linkPad).
					Gap(6).
					Radius(10).
					Background(theme.Muted.WithAlpha(0.45)).
					Border(1, theme.Border).
					Children(func() {
						vivaui.Text(t.AboutLinksHeader).FontSize(12).Bold().Color(theme.Foreground).FillWidth()
						vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
							repoBtn := vivaui.Button(t.AboutRepo).
								Icon(iconGitHub).
								Outline().
								Height(linkH).
								Basis(0).
								Grow(1).
								Tooltip(repoURL)
							if hoverScaleIcon(repoBtn, 0.12).Clicked() {
								vivaui.After(func() { m.openExternalURL(repoURL) })
							}
							authorBtn := vivaui.Button(t.AboutAuthor + ": jusix08062004").
								Icon(iconExternal).
								Outline().
								Height(linkH).
								Basis(0).
								Grow(1).
								Tooltip(authorURL)
							if hoverScaleIcon(authorBtn, 0.12).Clicked() {
								vivaui.After(func() { m.openExternalURL(authorURL) })
							}
						})
						vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
							vivaBtn := vivaui.Button("Viva").
								Icon(iconExternal).
								Outline().
								Height(linkH).
								Basis(0).
								Grow(1).
								Tooltip(vivaRepoURL)
							if hoverScaleIcon(vivaBtn, 0.12).Clicked() {
								vivaui.After(func() { m.openExternalURL(vivaRepoURL) })
							}
							licBtn := vivaui.Button(t.AboutLicense + ": MIT").
								Icon(iconExternal).
								Outline().
								Height(linkH).
								Basis(0).
								Grow(1).
								Tooltip(licenseURL)
							if hoverScaleIcon(licBtn, 0.12).Clicked() {
								vivaui.After(func() { m.openExternalURL(licenseURL) })
							}
						})
					})
			})

			m.paintAboutChangelogCard()
		})
	}, func() {
		chkBtn := applyActionButtonState(
			vivaui.Button(t.CheckUpdates).Icon(iconRefresh).Outline(),
			t.CheckUpdates,
			isBusy,
		)
		if isBusy {
			chkBtn.Tooltip(t.CheckingUpdates)
		}
		if chkBtn.Clicked() && !isBusy && m.Manager != nil {
			m.TriggerUpdateCheck()
		}
		if vivaui.Button(t.Close).Outline().Clicked() {
			m.AboutOpen = false
		}
	})
}

func (m *Model) paintUpdateCard(upd *engine.UpdateView, compact bool) {
	t := m.T()
	theme := vivaui.PageTheme()

	pad := float32(12)
	gap := float32(8)
	if compact {
		pad = 8
		gap = 4
	}
	vivaui.Column().
		FillWidth().
		Pad(pad).
		Gap(gap).
		Radius(10).
		Background(theme.Muted.WithAlpha(0.55)).
		Border(1, theme.Border).
		Children(func() {
			switch {
			case upd != nil && upd.Checking:
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					vivaui.Spinner().Size(14, 14)
					vivaui.Text(t.CheckingUpdates).FontSize(12).Bold().Color(theme.Foreground)
				})

			case upd != nil && (upd.State == "downloading" || upd.State == "verifying"):
				vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
					vivaui.Text(fmt.Sprintf(t.UpdateDownloading, upd.Pct)).FontSize(12).Bold().Color(theme.Foreground).Grow(1)
					vivaui.Text(fmt.Sprintf("%d%%", upd.Pct)).FontSize(12).Mono().Color(theme.Foreground.WithAlpha(0.86))
				})
				vivaui.Progress(min(max(float32(upd.Pct)/100, 0), 1)).FillWidth().Height(8)

			case upd != nil && upd.State == "installing":
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					vivaui.Spinner().Size(14, 14)
					label := t.UpdateInstalling
					if upd.Step != "" {
						label += " (" + upd.Step + ")"
					}
					vivaui.Text(label).FontSize(12).Bold().Color(theme.Primary).Grow(1).Ellipsis()
				})

			case upd != nil && upd.Error != "":
				vivaui.Paragraph(upd.Error, 3).FontSize(12).Color(theme.Danger).FillWidth()
				if upd.Page != "" {
					if vivaui.Button(t.UpdateOpenRelease).Icon(iconExternal).Outline().Small().Clicked() {
						m.OpenUpdateReleasePage()
					}
				}

			case upd != nil && upd.Version != "":
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					vivaui.Icon(iconDownload).Size(15, 15).Color(theme.Primary)
					vivaui.Text(fmt.Sprintf(t.UpdateAvailableFmt, upd.Version)).FontSize(13).Bold().Color(theme.Primary).Grow(1)
				})
				maxNotes := 3
				if compact {
					maxNotes = 1
				}
				for i, note := range upd.Notes {
					if i >= maxNotes {
						break
					}
					vivaui.Paragraph("• "+note, 2).FontSize(11).Muted().FillWidth()
				}
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					if upd.Install {
						btn := vivaui.Button(t.UpdateNow).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Small().Transition()
						if hoverScaleIcon(btn, 0.12).Clicked() {
							m.BeginUpdateInModal()
						}
					} else if upd.URL != "" {
						btn := vivaui.Button(t.UpdateDownloadPkg).Icon(iconDownload).Outline().Small()
						if hoverScaleIcon(btn, 0.12).Clicked() {
							m.TriggerUpdateDownload()
						}
					}
					if upd.Page != "" {
						if vivaui.Button(t.UpdateOpenRelease).Icon(iconExternal).Ghost().Small().Clicked() {
							m.OpenUpdateReleasePage()
						}
					}
				})

			case upd != nil && upd.Checked > 0:
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					vivaui.Icon(iconCheckCircle).Size(15, 15).Color(theme.Success)
					vivaui.Text(t.UpToDate).FontSize(12).Bold().Color(theme.Success)
				})

			default:
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					vivaui.Icon(iconInfo).Size(14, 14).Color(theme.MutedForeground)
					vivaui.Text(t.CheckUpdates).FontSize(12).Muted().Grow(1)
				})
			}
		})
}

func (m *Model) paintUpdateModal() {
	if !m.UpdateModalOpen {
		return
	}
	t := m.T()
	theme := vivaui.PageTheme()
	upd := m.Snap.Update
	if m.Manager != nil {
		if latest := m.Manager.UpdateStateSnapshot(); latest != nil {
			upd = latest
		}
	}

	vivaui.Modal(&m.UpdateModalOpen, t.UpdateModalTitle, vivaui.ModalSpec{
		Width: min(float32(580), max(vivaui.PageBounds().Width-32, 360)),
	}, func() {
		vivaui.Column().FillWidth().Gap(12).Children(func() {
			if upd == nil || upd.Checking {
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					vivaui.Spinner().Size(16, 16)
					vivaui.Text(t.CheckingUpdates).FontSize(13).Bold().Color(theme.Foreground)
				})
				return
			}

			if upd.Version != "" {
				vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
					vivaui.Icon(iconDownload).Size(16, 16).Color(theme.Primary)
					vivaui.Text(fmt.Sprintf(t.UpdateAvailableFmt, upd.Version)).FontSize(14).Bold().Color(theme.Primary).Grow(1)
					vivaui.Text("v" + AppVersion + " -> v" + upd.Version).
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
				vivaui.Column().FillWidth().Pad(12).Gap(8).Radius(10).Background(theme.Muted.WithAlpha(0.5)).Border(1, theme.Border).Children(func() {
					vivaui.Row().FillWidth().Items(vivaui.Center).Children(func() {
						vivaui.Text(fmt.Sprintf(t.UpdateDownloading, upd.Pct)).FontSize(12).Bold().Color(theme.Foreground).Grow(1)
						vivaui.Text(fmt.Sprintf("%d%%", upd.Pct)).FontSize(12).Mono().Color(theme.Primary)
					})
					vivaui.Progress(min(max(float32(upd.Pct)/100, 0), 1)).FillWidth().Height(8)
				})

			case "verifying":
				vivaui.Column().FillWidth().Pad(12).Gap(8).Radius(10).Background(theme.Muted.WithAlpha(0.5)).Border(1, theme.Border).Children(func() {
					vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
						vivaui.Spinner().Size(14, 14)
						vivaui.Text(t.UpdateVerifying).FontSize(12).Bold().Color(theme.Foreground).Grow(1)
					})
					vivaui.Progress(1).FillWidth().Height(8).Status(vivaui.StatusSuccess)
				})

			case "installing":
				vivaui.Row().FillWidth().Pad(12).Gap(8).Radius(10).Background(theme.Muted.WithAlpha(0.5)).Border(1, theme.Border).Items(vivaui.Center).Children(func() {
					vivaui.Spinner().Size(14, 14)
					label := t.UpdateInstalling
					if upd.Step != "" {
						label += " (" + upd.Step + ")"
					}
					vivaui.Text(label).FontSize(12).Bold().Color(theme.Primary).Grow(1).Ellipsis()
				})

			default:
				if upd.Error != "" {
					result.View(result.Spec{
						Status:      vivaui.StatusDanger,
						Title:       t.StatusError,
						Description: upd.Error,
					}, nil).FillWidth()
				} else if upd.Version == "" && upd.Checked > 0 {
					result.View(result.Spec{
						Status: vivaui.StatusSuccess,
						Title:  t.UpToDate,
					}, nil).FillWidth()
				}
			}

			if len(upd.Notes) > 0 {
				vivaui.Column().FillWidth().Pad(10).Gap(4).Radius(8).Background(theme.Muted.WithAlpha(0.35)).Border(1, theme.Border).Children(func() {
					for i, note := range upd.Notes {
						if i >= 5 {
							break
						}
						vivaui.Paragraph("• "+note, 2).FontSize(11).Muted().FillWidth()
					}
				})
			}
		})
	}, func() {
		if upd != nil && upd.Page != "" {
			if vivaui.Button(t.UpdateOpenRelease).Icon(iconExternal).Outline().Small().Clicked() {
				m.OpenUpdateReleasePage()
			}
		}
		if upd != nil && upd.Version != "" && upd.State != "downloading" && upd.State != "verifying" && upd.State != "installing" {
			btnLbl := t.UpdateNow
			if upd.Error != "" {
				btnLbl = t.UpdateRetry
			}
			if upd.Install {
				if vivaui.Button(btnLbl).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Small().Transition().Clicked() {
					m.TriggerUpdateInstall()
				}
			} else if upd.URL != "" {
				if vivaui.Button(t.UpdateDownloadPkg).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Small().Clicked() {
					m.TriggerUpdateDownload()
					m.UpdateModalOpen = false
				}
			}
		}
		closeLbl := t.Close
		if upd != nil && (upd.State == "downloading" || upd.State == "verifying" || upd.State == "installing") {
			closeLbl = t.UpdateHide
		}
		if vivaui.Button(closeLbl).Outline().Small().Clicked() {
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
				Version: "v0.4.31",
				Date:    "2026-12-30",
				Items: []string{
					"Иконки флагов языков теперь используются напрямую как чистая векторная графика SVG на ПК и Android без растровых PNG.",
				},
			},
			{
				Version: "v0.4.30",
				Date:    "2026-12-30",
				Items: []string{
					"Добавлены официальные флаги 4:3 из flag-icons для всех 24 языков на ПК и Android.",
					"Полностью переработана и исправлена работа Палитры команд (Ctrl+K) — моментальный поиск, навигация стрелками, Enter и клики по строкам.",
					"В приложение Android добавлен встроенный сканер QR-кода (через камеру с фонариком или из галереи) для быстрого перехвата ссылок.",
				},
			},
			{
				Version: "v0.4.29",
				Date:    "2026-12-30",
				Items: []string{
					"Исправлена палитра команд (Ctrl+K), окно обновлений, прокрутка истории версий в «О программе», выравнивание и минимальная ширина левой панели.",
					"Улучшен Граббер сайтов, добавлен показ расширений в длинных именах торрент-файлов, QR-код в отдельном окне инспектора, фильтры типов и имя VivaZipline при экспорте.",
					"Добавлены векторные флаги языков на ПК и Android, а также исправлен поиск языка в приложении Android.",
				},
			},
			{
				Version: "v0.4.28",
				Date:    "2026-12-30",
				Items: []string{
					"Добавлены палитра команд (Ctrl+K), граббер сайтов, выбор файлов из облачных папок (Google Drive, OneDrive, Яндекс Диск, MEGA, pCloud), импорт/экспорт списков и перемещение завершённых файлов.",
					"Добавлены распаковка архивов, проверка антивирусом, управление очередями, профилями трафика, лимитами квот и ночными часами, редактор трекеров и лимитов сидирования торрентов.",
					"Обновлён Android-клиент (QR-коды, обновление истёкших ссылок, облачные папки, очереди, очистка истории и авто-распаковка) и заполнена полная локализация на все 24 языка.",
				},
			},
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
			Version: "v0.4.31",
			Date:    "2026-12-30",
			Items: []string{
				"Switched all 24 language flags on Desktop and Android to pure SVG vector rendering without raster PNG conversions.",
			},
		},
		{
			Version: "v0.4.30",
			Date:    "2026-12-30",
			Items: []string{
				"Upgraded all 24 language flags on Desktop and Android using official 4:3 SVGs from lipis/flag-icons.",
				"Rebuilt the Command Palette (Ctrl+K) for instant auto-focus, live filtering, keyboard navigation, and working click activation.",
				"Added an in-app QR Code Scanner to Android (camera viewfinder with flashlight + gallery QR decoding) for one-tap link transfer.",
			},
		},
		{
			Version: "v0.4.29",
			Date:    "2026-12-30",
			Items: []string{
				"Fixed Command Palette (Ctrl+K), Update modal layout, About modal changelog scrolling, sidebar button heights & minimum width.",
				"Clarified Site Grabber workflow, preserved file extensions with middle ellipsis in torrent file lists, fixed QR code display in detached Inspector windows, and added VivaZipline export file filters.",
				"Added vector country flag graphics for all 24 languages on desktop and Android and fixed the Android language search hint.",
			},
		},
		{
			Version: "v0.4.28",
			Date:    "2026-12-30",
			Items: []string{
				"Added Command Palette (Ctrl+K), Site Grabber & page-links filter, multi-file cloud folder selection (Google Drive, OneDrive, Yandex Disk, MEGA, pCloud), list import/export, and move-to-folder actions.",
				"Added archive auto-extraction & antivirus scanning, queue management, traffic profiles, data quotas, free night hours, plus per-torrent seeding controls and tracker editing.",
				"Upgraded the Android client with QR code sharing, expired HTTP link refresh, cloud folder picking, queues, history cleanup, and auto-extraction, alongside full 24-language localization.",
			},
		},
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
	theme := vivaui.PageTheme()
	entries := m.resolvedAboutChangelogEntries()
	_ = alert.Spec{}

	vivaui.Column().
		Basis(0).
		Grow(1).
		Shrink(1).
		FillWidth().
		Clip().
		Items(vivaui.Start).
		Pad(12).
		Gap(8).
		Radius(10).
		Background(theme.Muted.WithAlpha(0.45)).
		Border(1, theme.Border).
		Children(func() {
			vivaui.Row().FillWidth().Gap(6).Items(vivaui.Center).Shrink(0).Children(func() {
				vivaui.Text(t.AboutChangelogHeader).FontSize(12).Bold().Color(theme.Foreground).Grow(1)
				if m.ReleasesLoading {
					vivaui.Spinner().Small()
				}
				if m.Manager != nil {
					refBtn := vivaui.Button(t.ChangelogRefresh).
						Icon(iconRefresh).
						Ghost().
						XSmall().
						IconOnly().
						Tooltip(t.ChangelogRefresh).
						Disabled(m.ReleasesLoading)
					if hoverRotateIcon(refBtn, 180).Clicked() {
						vivaui.After(func() { m.loadRemoteChangelog(true) })
					}
				}
				webBtn := vivaui.Button(t.UpdateOpenRelease).
					Icon(iconExternal).
					Ghost().
					XSmall().
					Tooltip(changelogURL)
				if hoverScaleIcon(webBtn, 0.12).Clicked() {
					vivaui.After(func() { m.openExternalURL(changelogURL) })
				}
			})

			vivaui.Scroll().Scrollbars().Basis(0).Grow(1).Shrink(1).FillWidth().Clip().PadSides(0, 8, 2, 0).Gap(10).Children(func() {
				if m.ReleasesLoading && len(m.RemoteReleases) == 0 && m.ChangelogSkel1 != nil && m.ChangelogSkel2 != nil {
					m.ChangelogSkel1.Reset().Text().Size(280, 14).Radius(4)
					skeleton.View("Changelog loading line 1", m.ChangelogSkel1)
					m.ChangelogSkel2.Reset().Text().Size(210, 12).Radius(4)
					skeleton.View("Changelog loading line 2", m.ChangelogSkel2)
				}

				for idx, entry := range entries {
					if idx > 0 {
						vivaui.Divider()
					}
					vivaui.Column().FillWidth().Gap(4).Children(func() {
						vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
							verBg := theme.Muted
							verFg := theme.Foreground
							if idx == 0 {
								verBg = theme.Primary.WithAlpha(0.16)
								verFg = theme.Primary
							}
							vivaui.Text(entry.Version).
								FontSize(11).
								Bold().
								Mono().
								Color(verFg).
								Background(verBg).
								Radius(5).
								PadX(7).
								PadY(2)
							vivaui.Text(entry.Date).FontSize(11).Muted()
						})
						if idx == 0 && len(entry.Items) > 0 {
							var md strings.Builder
							for _, note := range entry.Items {
								md.WriteString("- " + note + "\n")
							}
							m.ChangelogMD.Source = md.String()
							m.ChangelogMD.Style = markdown.Style{
								Size:       theme.Metrics.FontSizeS,
								LineHeight: 18,
							}
							h := m.ChangelogMD.Height()
							if h < 24 {
								h = float32(len(entry.Items) * 20)
							}
							markdown.View("Latest release notes", &m.ChangelogMD).FillWidth().Height(h)
						} else {
							for _, note := range entry.Items {
								vivaui.Paragraph("• "+note, 3).
									FontSize(11).
									Color(theme.Foreground.WithAlpha(0.84)).
									FillWidth()
							}
						}
					})
				}
			})
		})
}
