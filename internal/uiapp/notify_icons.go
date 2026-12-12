package uiapp

import (
	"bytes"
	"encoding/xml"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"vivazipline/assets"
	"vivazipline/internal/engine"
)

var (
	toastDoneIconOnce sync.Once
	toastDoneIconData []byte
)

// toastAppIconPNG returns the embedded application icon bytes for the
// Windows notification header (IconUri).
func toastAppIconPNG() []byte {
	return assets.AppIconLightPNG
}

// toastDoneIconPNG returns a 128x128 custom "Download Completed" PNG icon
// combining the VivaZipline emblem with a crisp green checkmark badge,
// replacing the generic system info ("i") glyph inside notifications.
func toastDoneIconPNG() []byte {
	toastDoneIconOnce.Do(func() {
		toastDoneIconData = buildToastDoneIconPNG(128)
	})
	return toastDoneIconData
}

func buildToastDoneIconPNG(size int) []byte {
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))

	// Base emblem: VivaZipline UI logo slightly inset to leave room for the
	// completion checkmark badge in the bottom-right quadrant.
	if srcImg, err := png.Decode(bytes.NewReader(assets.UILogoPNG)); err == nil {
		nrgba := toNRGBA(srcImg)
		crop := opaqueBounds(nrgba)
		if !crop.Empty() {
			padLeft := float64(size) * 0.06
			padTop := float64(size) * 0.04
			areaSize := float64(size) * 0.80
			srcW := float64(crop.Dx())
			srcH := float64(crop.Dy())
			scale := math.Max(srcW, srcH)
			offX := (scale - srcW) * 0.5
			offY := (scale - srcH) * 0.5

			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					var sumR, sumG, sumB, sumA float64
					for sy := 0; sy < 3; sy++ {
						for sx := 0; sx < 3; sx++ {
							px := float64(x) + (float64(sx)+0.5)/3.0
							py := float64(y) + (float64(sy)+0.5)/3.0
							u := (px - padLeft) / areaSize
							v := (py - padTop) / areaSize
							if u < 0 || u > 1 || v < 0 || v > 1 {
								continue
							}
							fx := u*scale - offX + float64(crop.Min.X)
							fy := v*scale - offY + float64(crop.Min.Y)
							r, g, b, a := sampleBilinearNRGBA(nrgba, fx, fy)
							sumR += r * a
							sumG += g * a
							sumB += b * a
							sumA += a
						}
					}
					a := sumA / 9.0
					if a <= 0.004 {
						continue
					}
					dst.SetNRGBA(x, y, color.NRGBA{
						R: clampByte(math.Round((sumR / sumA) * 255.0)),
						G: clampByte(math.Round((sumG / sumA) * 255.0)),
						B: clampByte(math.Round((sumB / sumA) * 255.0)),
						A: clampByte(math.Round(a * 255.0)),
					})
				}
			}
		}
	}

	// Overlay green circular completion badge with white ring & checkmark in bottom-right.
	cx := float64(size) * 0.75
	cy := float64(size) * 0.75
	outerR := float64(size) * 0.22
	ringW := float64(size) * 0.032
	innerR := outerR - ringW

	// Checkmark stroke segments inside the green circle.
	p1x, p1y := cx-innerR*0.42, cy+innerR*0.02
	p2x, p2y := cx-innerR*0.10, cy+innerR*0.34
	p3x, p3y := cx+innerR*0.46, cy-innerR*0.28
	checkRadius := innerR * 0.14

	white := [4]float64{1, 1, 1, 1}
	green := [4]float64{22.0 / 255.0, 163.0 / 255.0, 74.0 / 255.0, 1}

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			px := float64(x) + 0.5
			py := float64(y) + 0.5
			distCenter := math.Hypot(px-cx, py-cy)

			outerCov := smoothCoverage(outerR - distCenter)
			if outerCov <= 0 {
				continue
			}
			innerCov := smoothCoverage(innerR - distCenter)

			d1 := distPointToSegment(px, py, p1x, p1y, p2x, p2y)
			d2 := distPointToSegment(px, py, p2x, p2y, p3x, p3y)
			checkDist := math.Min(d1, d2)
			checkCov := smoothCoverage(checkRadius - checkDist)

			// Compose white border ring + green disc + white checkmark.
			ringCov := math.Max(0, outerCov-innerCov)
			badgeCol := mixNRGBA(green, white, checkCov*innerCov)
			badgeAlpha := outerCov
			if ringCov > 0 && innerCov < 1 {
				badgeCol = mixNRGBA(white, badgeCol, innerCov)
			}

			under := dst.NRGBAAt(x, y)
			ua := float64(under.A) / 255.0
			ur := float64(under.R) / 255.0
			ug := float64(under.G) / 255.0
			ub := float64(under.B) / 255.0

			outA := badgeAlpha + ua*(1-badgeAlpha)
			if outA <= 1e-5 {
				continue
			}
			outR := (badgeCol[0]*badgeAlpha + ur*ua*(1-badgeAlpha)) / outA
			outG := (badgeCol[1]*badgeAlpha + ug*ua*(1-badgeAlpha)) / outA
			outB := (badgeCol[2]*badgeAlpha + ub*ua*(1-badgeAlpha)) / outA
			dst.SetNRGBA(x, y, color.NRGBA{
				R: clampByte(math.Round(outR * 255.0)),
				G: clampByte(math.Round(outG * 255.0)),
				B: clampByte(math.Round(outB * 255.0)),
				A: clampByte(math.Round(outA * 255.0)),
			})
		}
	}

	var buf bytes.Buffer
	_ = (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&buf, dst)
	return buf.Bytes()
}

func smoothCoverage(signedDist float64) float64 {
	if signedDist <= -0.75 {
		return 0
	}
	if signedDist >= 0.75 {
		return 1
	}
	return (signedDist + 0.75) / 1.5
}

func mixNRGBA(a, b [4]float64, t float64) [4]float64 {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return [4]float64{
		a[0] + (b[0]-a[0])*t,
		a[1] + (b[1]-a[1])*t,
		a[2] + (b[2]-a[2])*t,
		a[3] + (b[3]-a[3])*t,
	}
}

func distPointToSegment(px, py, x1, y1, x2, y2 float64) float64 {
	dx := x2 - x1
	dy := y2 - y1
	lenSq := dx*dx + dy*dy
	if lenSq == 0 {
		return math.Hypot(px-x1, py-y1)
	}
	t := ((px-x1)*dx + (py-y1)*dy) / lenSq
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return math.Hypot(px-(x1+t*dx), py-(y1+t*dy))
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func fileURI(path string) string {
	slash := filepath.ToSlash(path)
	if !strings.HasPrefix(slash, "/") {
		slash = "/" + slash
	}
	return "file://" + slash
}

func buildToastXML(title, body, iconPath, openLabel, revealLabel string, showActions bool) string {
	var b strings.Builder
	b.WriteString(`<toast launch="open"><visual><binding template="ToastGeneric">`)
	if iconPath != "" {
		b.WriteString(`<image placement="appLogoOverride" hint-crop="none" src="`)
		b.WriteString(xmlEscape(fileURI(iconPath)))
		b.WriteString(`"/>`)
	}
	b.WriteString(`<text>`)
	b.WriteString(xmlEscape(title))
	b.WriteString(`</text>`)
	if body != "" {
		b.WriteString(`<text>`)
		b.WriteString(xmlEscape(body))
		b.WriteString(`</text>`)
	}
	b.WriteString(`</binding></visual>`)
	if showActions {
		b.WriteString(`<actions>`)
		if openLabel != "" {
			b.WriteString(`<action content="`)
			b.WriteString(xmlEscape(openLabel))
			b.WriteString(`" arguments="open"/>`)
		}
		if revealLabel != "" {
			b.WriteString(`<action content="`)
			b.WriteString(xmlEscape(revealLabel))
			b.WriteString(`" arguments="reveal"/>`)
		}
		b.WriteString(`</actions>`)
	}
	b.WriteString(`</toast>`)
	return b.String()
}

func buildUpdateToastXML(title, body, iconPath, updateLabel string) string {
	var b strings.Builder
	b.WriteString(`<toast launch="update"><visual><binding template="ToastGeneric">`)
	if iconPath != "" {
		b.WriteString(`<image placement="appLogoOverride" hint-crop="none" src="`)
		b.WriteString(xmlEscape(fileURI(iconPath)))
		b.WriteString(`"/>`)
	}
	b.WriteString(`<text>`)
	b.WriteString(xmlEscape(title))
	b.WriteString(`</text>`)
	if body != "" {
		b.WriteString(`<text>`)
		b.WriteString(xmlEscape(body))
		b.WriteString(`</text>`)
	}
	b.WriteString(`</binding></visual><actions><action content="`)
	b.WriteString(xmlEscape(updateLabel))
	b.WriteString(`" arguments="update"/></actions></toast>`)
	return b.String()
}

// openOrRevealCompletedDownload opens a finished file when available, or
// reveals its folder in the OS file manager if the file is a directory or missing.
func openOrRevealCompletedDownload(fullPath, action string, fallbackShow func()) {
	p := strings.TrimSpace(fullPath)
	if p == "" {
		if fallbackShow != nil {
			fallbackShow()
		}
		return
	}
	if action == "reveal" {
		engine.RevealPath(p)
		return
	}
	if st, err := os.Stat(p); err == nil {
		if st.IsDir() {
			engine.RevealPath(p)
			return
		}
		engine.OpenPath(p)
		return
	}
	engine.RevealPath(p)
}
