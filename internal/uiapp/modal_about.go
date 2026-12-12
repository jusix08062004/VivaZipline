package uiapp

import (
	"fmt"

	"github.com/vivaui/viva/ui"

	"vivazipline/internal/engine"
)

const (
	repoURL     = "https://github.com/jusix08062004/VivaZipline"
	authorURL   = "https://github.com/jusix08062004"
	licenseURL  = "https://github.com/jusix08062004/VivaZipline/blob/main/LICENSE"
	vivaRepoURL = "https://github.com/vivaui/viva"
)

func (m *Model) paintAboutModal(c ui.C) {
	t := m.T()
	theme := c.Theme()
	upd := m.Snap.Update
	isChecking := upd != nil && upd.Checking
	isBusy := isChecking || (upd != nil && (upd.State == "downloading" || upd.State == "verifying" || upd.State == "installing"))

	modalH := min(float32(590), max(c.Bounds().Height-48, 320))
	ui.Modal(c, &m.AboutOpen, t.AboutTitle, ui.ModalSpec{
		Width:  560,
		Height: modalH,
	}, func() {
		ui.Scroll(c).Scrollbars().Fill().PadSides(2, 12, 8, 2).Children(func() {
			ui.Column(c).FillWidth().Center().Gap(10).PadY(4).Children(func() {
				ui.Image(c, m.AppIconBitmap()).Size(72, 72)
				ui.Text(c, "VivaZipline").FontSize(21).Bold().Color(theme.Foreground)
				ui.Text(c, AppVersion+" • "+engine.VersionText()).
					FontSize(12).
					Mono().
					Color(theme.Foreground.WithAlpha(0.88)).
					Background(theme.Muted).
					Radius(6).
					PadX(10).
					PadY(4)
				ui.Paragraph(c, t.AboutDesc, 4).
					FontSize(13).
					Color(theme.Foreground.WithAlpha(0.88)).
					TextCenter().
					FillWidth()

				m.paintUpdateCard(c, upd)

				ui.Column(c).
					FillWidth().
					Items(ui.Start).
					Pad(14).
					Gap(8).
					Radius(10).
					Background(theme.Muted.WithAlpha(0.45)).
					Border(1, theme.Border).
					Children(func() {
						ui.Text(c, t.AboutLinksHeader).FontSize(12).Bold().Color(theme.Foreground).FillWidth()
						ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
							repoBtn := ui.Button(c, t.AboutRepo).
								Icon(iconGitHub).
								Outline().
								Height(32).
								Basis(0).
								Grow(1).
								Tooltip(repoURL)
							if hoverScaleIcon(c, repoBtn, 0.12).Clicked() {
								c.After(func() { m.openExternalURL(repoURL) })
							}
							authorBtn := ui.Button(c, t.AboutAuthor+": jusix08062004").
								Icon(iconExternal).
								Outline().
								Height(32).
								Basis(0).
								Grow(1).
								Tooltip(authorURL)
							if hoverScaleIcon(c, authorBtn, 0.12).Clicked() {
								c.After(func() { m.openExternalURL(authorURL) })
							}
						})
						ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
							vivaBtn := ui.Button(c, "Viva").
								Icon(iconExternal).
								Outline().
								Height(32).
								Basis(0).
								Grow(1).
								Tooltip(vivaRepoURL)
							if hoverScaleIcon(c, vivaBtn, 0.12).Clicked() {
								c.After(func() { m.openExternalURL(vivaRepoURL) })
							}
							licBtn := ui.Button(c, t.AboutLicense+": MIT").
								Icon(iconExternal).
								Outline().
								Height(32).
								Basis(0).
								Grow(1).
								Tooltip(licenseURL)
							if hoverScaleIcon(c, licBtn, 0.12).Clicked() {
								c.After(func() { m.openExternalURL(licenseURL) })
							}
						})
					})
			})
		})
	}, func() {
		chkBtn := applyActionButtonState(
			ui.Button(c, t.CheckUpdates).Icon(iconRefresh).Outline(),
			t.CheckUpdates,
			isBusy,
		)
		if isBusy {
			chkBtn.Tooltip(t.CheckingUpdates)
		}
		if chkBtn.Clicked() && !isBusy && m.Manager != nil {
			m.TriggerUpdateCheck()
		}
		if ui.Button(c, t.Close).Outline().Clicked() {
			m.AboutOpen = false
		}
	})
}

func (m *Model) paintUpdateCard(c ui.C, upd *engine.UpdateView) {
	t := m.T()
	theme := c.Theme()

	ui.Column(c).
		FillWidth().
		Pad(12).
		Gap(8).
		Radius(10).
		Background(theme.Muted.WithAlpha(0.55)).
		Border(1, theme.Border).
		Children(func() {
			switch {
			case upd != nil && upd.Checking:
				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Spinner(c).Size(14, 14)
					ui.Text(c, t.CheckingUpdates).FontSize(12).Bold().Color(theme.Foreground)
				})

			case upd != nil && (upd.State == "downloading" || upd.State == "verifying"):
				ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf(t.UpdateDownloading, upd.Pct)).FontSize(12).Bold().Color(theme.Foreground).Grow(1)
					ui.Text(c, fmt.Sprintf("%d%%", upd.Pct)).FontSize(12).Mono().Color(theme.Foreground.WithAlpha(0.86))
				})
				ui.Progress(c, min(max(float32(upd.Pct)/100, 0), 1)).FillWidth().Height(8)

			case upd != nil && upd.State == "installing":
				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Spinner(c).Size(14, 14)
					label := t.UpdateInstalling
					if upd.Step != "" {
						label += " (" + upd.Step + ")"
					}
					ui.Text(c, label).FontSize(12).Bold().Color(theme.Primary).Grow(1).Ellipsis()
				})

			case upd != nil && upd.Error != "":
				ui.Paragraph(c, upd.Error, 3).FontSize(12).Color(theme.Danger).FillWidth()
				if upd.Page != "" {
					if ui.Button(c, t.UpdateOpenRelease).Icon(iconExternal).Outline().Small().Clicked() {
						m.OpenUpdateReleasePage()
					}
				}

			case upd != nil && upd.Version != "":
				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Icon(c, iconDownload).Size(15, 15).Color(theme.Primary)
					ui.Text(c, fmt.Sprintf(t.UpdateAvailableFmt, upd.Version)).FontSize(13).Bold().Color(theme.Primary).Grow(1)
				})
				for i, note := range upd.Notes {
					if i >= 4 {
						break
					}
					ui.Paragraph(c, "• "+note, 2).FontSize(11).Muted().FillWidth()
				}
				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					if upd.Install {
						btn := ui.Button(c, t.UpdateNow).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Small().Transition()
						if hoverScaleIcon(c, btn, 0.12).Clicked() {
							m.BeginUpdateInModal()
						}
					} else if upd.URL != "" {
						btn := ui.Button(c, t.UpdateDownloadPkg).Icon(iconDownload).Outline().Small()
						if hoverScaleIcon(c, btn, 0.12).Clicked() {
							m.TriggerUpdateDownload()
						}
					}
					if upd.Page != "" {
						if ui.Button(c, t.UpdateOpenRelease).Icon(iconExternal).Ghost().Small().Clicked() {
							m.OpenUpdateReleasePage()
						}
					}
				})

			case upd != nil && upd.Checked > 0:
				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Icon(c, iconCheckCircle).Size(15, 15).Color(theme.Success)
					ui.Text(c, t.UpToDate).FontSize(12).Bold().Color(theme.Success)
				})

			default:
				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Icon(c, iconInfo).Size(14, 14).Color(theme.MutedForeground)
					ui.Text(c, t.CheckUpdates).FontSize(12).Muted().Grow(1)
				})
			}
		})
}

func (m *Model) paintUpdateModal(c ui.C) {
	if !m.UpdateModalOpen {
		return
	}
	t := m.T()
	theme := c.Theme()
	upd := m.Snap.Update
	if m.Manager != nil {
		if latest := m.Manager.UpdateStateSnapshot(); latest != nil {
			upd = latest
		}
	}

	ui.Modal(c, &m.UpdateModalOpen, t.UpdateModalTitle, ui.ModalSpec{
		Width: 480,
	}, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			if upd == nil || upd.Checking {
				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Spinner(c).Size(16, 16)
					ui.Text(c, t.CheckingUpdates).FontSize(13).Bold().Color(theme.Foreground)
				})
				return
			}

			if upd.Version != "" {
				ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
					ui.Icon(c, iconDownload).Size(16, 16).Color(theme.Primary)
					ui.Text(c, fmt.Sprintf(t.UpdateAvailableFmt, upd.Version)).FontSize(14).Bold().Color(theme.Primary).Grow(1)
					ui.Text(c, "v"+AppVersion+" -> v"+upd.Version).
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
				ui.Column(c).FillWidth().Pad(12).Gap(8).Radius(10).Background(theme.Muted.WithAlpha(0.5)).Border(1, theme.Border).Children(func() {
					ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
						ui.Text(c, fmt.Sprintf(t.UpdateDownloading, upd.Pct)).FontSize(12).Bold().Color(theme.Foreground).Grow(1)
						ui.Text(c, fmt.Sprintf("%d%%", upd.Pct)).FontSize(12).Mono().Color(theme.Primary)
					})
					ui.Progress(c, min(max(float32(upd.Pct)/100, 0), 1)).FillWidth().Height(8)
				})

			case "verifying":
				ui.Column(c).FillWidth().Pad(12).Gap(8).Radius(10).Background(theme.Muted.WithAlpha(0.5)).Border(1, theme.Border).Children(func() {
					ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
						ui.Spinner(c).Size(14, 14)
						ui.Text(c, t.UpdateVerifying).FontSize(12).Bold().Color(theme.Foreground).Grow(1)
					})
					ui.Progress(c, 1).FillWidth().Height(8).Status(ui.StatusSuccess)
				})

			case "installing":
				ui.Row(c).FillWidth().Pad(12).Gap(8).Radius(10).Background(theme.Muted.WithAlpha(0.5)).Border(1, theme.Border).Items(ui.Center).Children(func() {
					ui.Spinner(c).Size(14, 14)
					label := t.UpdateInstalling
					if upd.Step != "" {
						label += " (" + upd.Step + ")"
					}
					ui.Text(c, label).FontSize(12).Bold().Color(theme.Primary).Grow(1).Ellipsis()
				})

			default:
				if upd.Error != "" {
					ui.Paragraph(c, upd.Error, 3).FontSize(12).Color(theme.Danger).FillWidth()
				} else if upd.Version == "" && upd.Checked > 0 {
					ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
						ui.Icon(c, iconCheckCircle).Size(16, 16).Color(theme.Success)
						ui.Text(c, t.UpToDate).FontSize(13).Bold().Color(theme.Success)
					})
				}
			}

			if len(upd.Notes) > 0 {
				ui.Column(c).FillWidth().Pad(10).Gap(4).Radius(8).Background(theme.Muted.WithAlpha(0.35)).Border(1, theme.Border).Children(func() {
					for i, note := range upd.Notes {
						if i >= 5 {
							break
						}
						ui.Paragraph(c, "• "+note, 2).FontSize(11).Muted().FillWidth()
					}
				})
			}
		})
	}, func() {
		if upd != nil && upd.Page != "" {
			if ui.Button(c, t.UpdateOpenRelease).Icon(iconExternal).Outline().Clicked() {
				m.OpenUpdateReleasePage()
			}
		}
		if upd != nil && upd.Version != "" && upd.State != "downloading" && upd.State != "verifying" && upd.State != "installing" {
			btnLbl := t.UpdateNow
			if upd.Error != "" {
				btnLbl = t.UpdateRetry
			}
			if upd.Install {
				if ui.Button(c, btnLbl).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Transition().Clicked() {
					m.TriggerUpdateInstall()
				}
			} else if upd.URL != "" {
				if ui.Button(c, t.UpdateDownloadPkg).Icon(iconDownload).ButtonRecipe(softPrimaryButtonRecipe).Clicked() {
					m.TriggerUpdateDownload()
					m.UpdateModalOpen = false
				}
			}
		}
		closeLbl := t.Close
		if upd != nil && (upd.State == "downloading" || upd.State == "verifying" || upd.State == "installing") {
			closeLbl = t.UpdateHide
		}
		if ui.Button(c, closeLbl).Outline().Clicked() {
			m.UpdateModalOpen = false
		}
	})
}
