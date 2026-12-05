package uiapp

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"vivazipline/internal/engine"
)

func (m *Model) paintAboutModal(c ui.C) {
	t := m.T()
	theme := c.Theme()

	ui.Modal(c, &m.AboutOpen, t.AboutTitle, ui.ModalSpec{
		Width: 440,
	}, func() {
		ui.Column(c).FillWidth().Center().Gap(12).PadY(6).Children(func() {
			tileBg := theme.Muted
			if m.Dark {
				tileBg = gfx.RGBA(255, 255, 255, 0.94)
			}
			ui.Row(c).Size(84, 84).Radius(20).Background(tileBg).Center().Children(func() {
				ui.Image(c, UILogoBitmap()).Size(64, 64)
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
		})
	}, func() {
		if ui.Button(c, t.Close).Outline().Clicked() {
			m.AboutOpen = false
		}
	})
}
