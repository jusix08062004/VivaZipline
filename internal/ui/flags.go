package ui

import (
	"math"

	"github.com/vivaui/viva/gfx"
	vivaui "github.com/vivaui/viva/ui"
)

// paintLangFlagSlot draws a crisp vector flag icon inside a Slot for any of the 24 UI languages.
func paintLangFlagSlot(d *vivaui.DrawContext, code string) {
	if d == nil || d.Canvas == nil {
		return
	}
	b := d.Rect
	if b.Width <= 0 || b.Height <= 0 {
		return
	}
	theme := d.Theme
	fade := d.Fade
	border := theme.Border.WithAlpha(0.85)

	rect := func(x, y, w, h float32, c gfx.Color) {
		d.Canvas.Fill(vivaui.Rect{
			X:      b.X + x*b.Width,
			Y:      b.Y + y*b.Height,
			Width:  w * b.Width,
			Height: h * b.Height,
		}, fade(c))
	}
	pxRect := func(x, y, w, h float32, c gfx.Color) {
		d.Canvas.Fill(vivaui.Rect{X: x, Y: y, Width: w, Height: h}, fade(c))
	}
	triHoriz := func(c1, c2, c3 gfx.Color) {
		rect(0, 0, 1, 0.34, c1)
		rect(0, 0.33, 1, 0.34, c2)
		rect(0, 0.66, 1, 0.34, c3)
	}
	triVert := func(c1, c2, c3 gfx.Color) {
		rect(0, 0, 0.34, 1, c1)
		rect(0.33, 0, 0.34, 1, c2)
		rect(0.66, 0, 0.34, 1, c3)
	}
	circle := func(cx, cy, r float32, c gfx.Color) {
		px := b.X + cx*b.Width
		py := b.Y + cy*b.Height
		pr := r * min(b.Width, b.Height)
		d.Canvas.Rounded(vivaui.Rect{X: px - pr, Y: py - pr, Width: pr * 2, Height: pr * 2}, pr, fade(c))
	}

	white := gfx.RGB(255, 255, 255)
	black := gfx.RGB(24, 24, 27)
	red := gfx.RGB(217, 45, 32)
	blue := gfx.RGB(29, 78, 216)
	navy := gfx.RGB(18, 49, 128)
	sky := gfx.RGB(14, 165, 233)
	green := gfx.RGB(22, 163, 74)
	darkGreen := gfx.RGB(21, 128, 61)
	yellow := gfx.RGB(250, 204, 21)
	gold := gfx.RGB(245, 158, 11)
	saffron := gfx.RGB(249, 115, 22)

	d.Canvas.ClipRounded(b, 3)
	switch code {
	case "ru":
		triHoriz(white, blue, red)
	case "en":
		// Crisp UK Union Jack
		rect(0, 0, 1, 1, navy)
		// Diagonal white & red stripes approximated cleanly with rotated/stepped strips
		steps := 14
		for i := 0; i <= steps; i++ {
			t := float32(i) / float32(steps)
			pxRect(b.X+t*(b.Width-3), b.Y+t*(b.Height-3), 3.4, 3.0, white)
			pxRect(b.X+(1-t)*(b.Width-3), b.Y+t*(b.Height-3), 3.4, 3.0, white)
			pxRect(b.X+t*(b.Width-2), b.Y+t*(b.Height-2), 2.0, 1.7, red)
			pxRect(b.X+(1-t)*(b.Width-2), b.Y+t*(b.Height-2), 2.0, 1.7, red)
		}
		rect(0, 0.36, 1, 0.28, white)
		rect(0.41, 0, 0.18, 1, white)
		rect(0, 0.42, 1, 0.16, red)
		rect(0.44, 0, 0.12, 1, red)
	case "uz":
		rect(0, 0, 1, 0.31, sky)
		rect(0, 0.31, 1, 0.04, red)
		rect(0, 0.35, 1, 0.30, white)
		rect(0, 0.65, 1, 0.04, red)
		rect(0, 0.69, 1, 0.31, green)
		circle(0.18, 0.16, 0.10, white)
		circle(0.21, 0.16, 0.08, sky)
	case "tk":
		rect(0, 0, 1, 1, darkGreen)
		rect(0.10, 0, 0.14, 1, red)
		rect(0.12, 0.14, 0.10, 0.12, gold)
		rect(0.12, 0.42, 0.10, 0.12, gold)
		rect(0.12, 0.70, 0.10, 0.12, gold)
		circle(0.37, 0.24, 0.11, white)
		circle(0.40, 0.24, 0.09, darkGreen)
	case "tt":
		rect(0, 0, 1, 0.45, green)
		rect(0, 0.45, 1, 0.10, white)
		rect(0, 0.55, 1, 0.45, red)
	case "kk":
		rect(0, 0, 1, 1, sky)
		rect(0.06, 0.08, 0.07, 0.84, yellow)
		circle(0.54, 0.46, 0.19, yellow)
	case "ky":
		rect(0, 0, 1, 1, red)
		circle(0.50, 0.50, 0.24, yellow)
		circle(0.50, 0.50, 0.14, red)
		rect(0.40, 0.47, 0.20, 0.06, yellow)
		rect(0.48, 0.38, 0.04, 0.24, yellow)
	case "az":
		triHoriz(sky, red, green)
		circle(0.47, 0.50, 0.12, white)
		circle(0.50, 0.50, 0.09, red)
		circle(0.56, 0.50, 0.04, white)
	case "tr":
		rect(0, 0, 1, 1, red)
		circle(0.40, 0.50, 0.23, white)
		circle(0.45, 0.50, 0.18, red)
		circle(0.60, 0.50, 0.07, white)
	case "uk":
		rect(0, 0, 1, 0.50, blue)
		rect(0, 0.50, 1, 0.50, yellow)
	case "be":
		rect(0, 0, 1, 0.66, red)
		rect(0, 0.66, 1, 0.34, green)
		rect(0, 0, 0.16, 1, white)
		for row := 0; row < 4; row++ {
			rect(0.03, 0.08+float32(row)*0.24, 0.10, 0.12, red)
		}
	case "de":
		triHoriz(black, red, gold)
	case "fr":
		triVert(navy, white, red)
	case "es":
		rect(0, 0, 1, 0.26, red)
		rect(0, 0.26, 1, 0.48, yellow)
		rect(0, 0.74, 1, 0.26, red)
		rect(0.24, 0.38, 0.11, 0.24, gold)
	case "pt":
		rect(0, 0, 0.40, 1, darkGreen)
		rect(0.40, 0, 0.60, 1, red)
		circle(0.40, 0.50, 0.18, yellow)
		circle(0.40, 0.50, 0.11, red)
	case "it":
		triVert(green, white, red)
	case "pl":
		rect(0, 0, 1, 0.50, white)
		rect(0, 0.50, 1, 0.50, red)
	case "zh":
		rect(0, 0, 1, 1, red)
		circle(0.24, 0.30, 0.13, yellow)
		circle(0.40, 0.17, 0.045, yellow)
		circle(0.46, 0.27, 0.045, yellow)
		circle(0.45, 0.39, 0.045, yellow)
		circle(0.38, 0.48, 0.045, yellow)
	case "ja":
		rect(0, 0, 1, 1, white)
		circle(0.50, 0.50, 0.28, red)
	case "ko":
		rect(0, 0, 1, 1, white)
		circle(0.50, 0.50, 0.23, red)
		rect(0.37, 0.50, 0.26, 0.15, blue)
		circle(0.50, 0.50, 0.23, blue)
		// Top-red half over blue bottom
		pxRect(b.X+b.Width*0.35, b.Y+b.Height*0.26, b.Width*0.30, b.Height*0.24, red)
		for _, pos := range [][2]float32{{0.14, 0.18}, {0.74, 0.18}, {0.14, 0.72}, {0.74, 0.72}} {
			rect(pos[0], pos[1], 0.12, 0.10, black)
		}
	case "ar":
		rect(0, 0, 1, 1, darkGreen)
		rect(0.24, 0.34, 0.52, 0.14, white)
		rect(0.26, 0.60, 0.48, 0.09, white)
	case "hi":
		triHoriz(saffron, white, green)
		circle(0.50, 0.50, 0.14, navy)
		circle(0.50, 0.50, 0.09, white)
		circle(0.50, 0.50, 0.04, navy)
	case "fa":
		triHoriz(green, white, red)
		circle(0.50, 0.50, 0.11, red)
	case "id":
		rect(0, 0, 1, 0.50, red)
		rect(0, 0.50, 1, 0.50, white)
	default:
		_ = math.Pi
		rect(0, 0, 1, 1, theme.Muted)
	}
	d.Canvas.Unclip()
	d.Canvas.RoundedOutline(b, 3, 1, fade(border))
}
