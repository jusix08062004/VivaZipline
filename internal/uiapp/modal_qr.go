package uiapp

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"vivazipline/internal/qr"
)

// QRDialogState holds state for rendering a scannable QR code modal (powered by internal/qr).
type QRDialogState struct {
	Open  bool
	Title string
	Text  string
	Error string
	Code  *qr.Code
}

// OpenQRModal encodes target text into a QR matrix and displays it for quick phone scanning.
func (m *Model) OpenQRModal(title, text string) {
	if text == "" {
		return
	}
	code, err := qr.Encode(text)
	st := QRDialogState{
		Open:  true,
		Title: title,
		Text:  text,
		Code:  code,
	}
	if err != nil {
		st.Error = err.Error()
	}
	m.QR = st
}

func (m *Model) paintQRModal() {
	if !m.QR.Open {
		return
	}
	t := m.T()
	theme := ui.PageTheme()

	ui.Modal(&m.QR.Open, t.QRModalTitle, ui.ModalSpec{
		Width: 390,
	}, func() {
		ui.Column().FillWidth().Gap(12).Items(ui.Center).Children(func() {
			if m.QR.Title != "" {
				ui.Text(m.QR.Title).FontSize(13).Bold().Color(theme.Foreground).FillWidth().TextCenter().Ellipsis()
			}
			ui.Text(t.QRModalDesc).FontSize(11).Muted().FillWidth().TextCenter()

			if m.QR.Error != "" || m.QR.Code == nil {
				msg := m.QR.Error
				if msg == "" {
					msg = "QR error"
				}
				ui.Paragraph(msg, 3).FontSize(12).Color(theme.Danger).FillWidth()
			} else {
				code := m.QR.Code
				ui.Row().
					Pad(14).
					Radius(14).
					Background(gfx.RGB(255, 255, 255)).
					Border(1, theme.Border).
					Center().
					Children(func() {
						ui.Slot().Size(208, 208).Draw(func(d *ui.DrawContext) {
							n := code.Size
							if n <= 0 {
								return
							}
							b := d.Rect
							cell := min(b.Width, b.Height) / float32(n)
							ox := b.X + (b.Width-cell*float32(n))/2
							oy := b.Y + (b.Height-cell*float32(n))/2
							darkCol := d.Fade(gfx.RGB(15, 23, 42))
							for y := 0; y < n; y++ {
								for x := 0; x < n; x++ {
									if code.Dark(x, y) {
										d.Canvas.Fill(ui.Rect{
											X:      ox + float32(x)*cell,
											Y:      oy + float32(y)*cell,
											Width:  cell + 0.35,
											Height: cell + 0.35,
										}, darkCol)
									}
								}
							}
						})
					})
			}

			ui.Text(m.QR.Text).
				FontSize(10).
				Mono().
				Muted().
				FillWidth().
				Ellipsis()
		})
	}, func() {
		if m.QR.Text != "" {
			if ui.Button(t.CtxCopyURL).Icon(iconCopy).Outline().Clicked() {
				txt := m.QR.Text
				ui.After(func() {
					_ = copyClipboardText(txt)
					m.ShowToast(t.CtxCopyURL)
				})
			}
		}
		if ui.Button(t.Close).ButtonRecipe(softPrimaryButtonRecipe).Clicked() {
			m.QR.Open = false
		}
	})
}
