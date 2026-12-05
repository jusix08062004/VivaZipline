package uiapp

import (
	"fmt"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"vivazipline/internal/engine"
)

func (m *Model) paintAboutModal(c ui.C) {
	t := m.T()
	theme := c.Theme()
	upd := m.Snap.Update
	isChecking := upd != nil && upd.Checking
	isBusy := isChecking || (upd != nil && (upd.State == "downloading" || upd.State == "verifying" || upd.State == "installing"))

	modalH := min(float32(510), max(c.Bounds().Height-48, 320))
	ui.Modal(c, &m.AboutOpen, t.AboutTitle, ui.ModalSpec{
		Width:  480,
		Height: modalH,
	}, func() {
		ui.Scroll(c).Scrollbars().Fill().PadSides(2, 10, 8, 2).Children(func() {
			ui.Column(c).FillWidth().Center().Gap(10).PadY(4).Children(func() {
				tileBg := theme.Muted
				if m.Dark {
					tileBg = gfx.RGBA(255, 255, 255, 0.94)
				}
				ui.Row(c).Size(76, 76).Radius(18).Background(tileBg).Center().Children(func() {
					ui.Image(c, UILogoBitmap()).Size(58, 58)
				})
				ui.Text(c, "VivaZipline").FontSize(20).Bold().Color(theme.Foreground)
				ui.Text(c, AppVersion+" • "+engine.VersionText()).
					FontSize(12).
					Mono().
					Muted().
					Background(theme.Muted).
					Radius(6).
					PadX(10).
					PadY(3)
				ui.Paragraph(c, t.AboutDesc, 4).
					FontSize(13).
					Muted().
					TextCenter().
					FillWidth()

				m.paintUpdateCard(c, upd)
			})
		})
	}, func() {
		if m.Manager != nil {
			chkBtn := ui.Button(c, t.CheckUpdates).Outline().Loading(isBusy)
			if isChecking {
				chkBtn.Tooltip(t.CheckingUpdates)
			}
			if chkBtn.Clicked() && !isBusy {
				m.TriggerUpdateCheck()
			}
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
					ui.Text(c, fmt.Sprintf(t.UpdateDownloading, upd.Pct)).FontSize(12).Bold().Grow(1)
					ui.Text(c, fmt.Sprintf("%d%%", upd.Pct)).FontSize(11).Mono().Muted()
				})
				ui.Progress(c, float32(upd.Pct)/100).FillWidth().Height(8)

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
							m.TriggerUpdateInstall()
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
