package uiapp

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/app/iconpng"
	"github.com/vivaui/viva/gfx"

	"vivazipline/assets"
)

var (
	lightIconOnce sync.Once
	lightWinIcon  app.WindowIcon

	darkIconOnce sync.Once
	darkWinIcon  app.WindowIcon

	uiLogoOnce   sync.Once
	uiLogoBitmap gfx.Bitmap
)

// MainWindowIcon returns the light-theme WindowIcon descriptor by default.
func MainWindowIcon() app.WindowIcon {
	return MainWindowIconForTheme(false)
}

// MainWindowIconForTheme returns the application's square WindowIcon descriptor
// decoded from assets/app_icon_light.png or assets/app_icon_dark.png (generated from
// app_icon_light.svg / app_icon_dark.svg) and, on Windows, attaches the corresponding
// multi-resolution .ico path for taskbar grouping and shortcuts when available.
func MainWindowIconForTheme(dark bool) app.WindowIcon {
	if dark {
		darkIconOnce.Do(func() {
			icon, err := iconpng.DecodeFit(assets.AppIconDarkPNG, 256)
			if err == nil {
				icon.ResourcePath = findWindowsIconICO(true)
				darkWinIcon = icon
			}
		})
		return darkWinIcon
	}
	lightIconOnce.Do(func() {
		icon, err := iconpng.DecodeFit(assets.AppIconLightPNG, 256)
		if err == nil {
			icon.ResourcePath = findWindowsIconICO(false)
			lightWinIcon = icon
		}
	})
	return lightWinIcon
}

var (
	trayLightOnce sync.Once
	trayLightIcon app.StatusIcon
	trayDarkOnce  sync.Once
	trayDarkIcon  app.StatusIcon
)

// makeTrayIcon renders the transparent-background VivaZipline emblem from
// assets/ui_logo.png, tightly cropped and scaled across the 32x32 tray slot
// so it reads crisply on both dark and light taskbars without a white box.
func makeTrayIcon(dark bool) app.StatusIcon {
	if dark || runtime.GOOS == "windows" {
		trayDarkOnce.Do(func() {
			trayDarkIcon = buildTransparentTrayIcon(32, true)
		})
		return trayDarkIcon
	}
	trayLightOnce.Do(func() {
		trayLightIcon = buildTransparentTrayIcon(32, false)
	})
	return trayLightIcon
}

func buildTransparentTrayIcon(size int, forDarkBar bool) app.StatusIcon {
	img, err := png.Decode(bytes.NewReader(assets.UILogoPNG))
	if err != nil {
		return MainWindowIconForTheme(forDarkBar).StatusIcon(size)
	}
	nrgba := toNRGBA(img)
	crop := opaqueBounds(nrgba)
	if crop.Empty() {
		return MainWindowIconForTheme(forDarkBar).StatusIcon(size)
	}

	// Render inside (size-2)x(size-2) centered at (1,1) so the emblem fills
	// the full useful area of the tray icon while preserving clean edges.
	pad := 1
	dstW := size - pad*2
	if dstW < 8 {
		dstW = size
		pad = 0
	}
	pix := make([]byte, size*size*4)

	srcW := float64(crop.Dx())
	srcH := float64(crop.Dy())
	scale := srcW
	if srcH > scale {
		scale = srcH
	}
	offX := (scale - srcW) * 0.5
	offY := (scale - srcH) * 0.5

	for y := 0; y < dstW; y++ {
		for x := 0; x < dstW; x++ {
			// Supersample 3x3 within each destination pixel for crisp edges.
			var sumR, sumG, sumB, sumA float64
			for sy := 0; sy < 3; sy++ {
				for sx := 0; sx < 3; sx++ {
					u := (float64(x) + (float64(sx)+0.5)/3.0) / float64(dstW)
					v := (float64(y) + (float64(sy)+0.5)/3.0) / float64(dstW)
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
			r := sumR / sumA
			g := sumG / sumA
			b := sumB / sumA

			if runtime.GOOS == "darwin" {
				// Template icons on macOS expect white RGB + pure alpha mask.
				aByte := clampByte(math.Round(a * 255.0))
				off := ((y+pad)*size + (x + pad)) * 4
				pix[off+0] = 255
				pix[off+1] = 255
				pix[off+2] = 255
				pix[off+3] = aByte
				continue
			}

			if forDarkBar {
				// Lift deep slate tones slightly while keeping teal & white crisp on dark taskbars.
				luma := 0.299*r + 0.587*g + 0.114*b
				if luma < 0.72 {
					r = math.Min(1.0, r*1.35+0.06)
					g = math.Min(1.0, g*1.35+0.14)
					b = math.Min(1.0, b*1.35+0.18)
				}
			}

			off := ((y+pad)*size + (x + pad)) * 4
			pix[off+0] = clampByte(math.Round(r * 255.0))
			pix[off+1] = clampByte(math.Round(g * 255.0))
			pix[off+2] = clampByte(math.Round(b * 255.0))
			pix[off+3] = clampByte(math.Round(a * 255.0))
		}
	}

	return app.StatusIcon{
		Size:     size,
		RGBA:     pix,
		Template: runtime.GOOS == "darwin",
	}
}

func toNRGBA(img image.Image) *image.NRGBA {
	if n, ok := img.(*image.NRGBA); ok {
		return n
	}
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.SetNRGBA(x, y, color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA))
		}
	}
	return dst
}

func opaqueBounds(img *image.NRGBA) image.Rectangle {
	b := img.Bounds()
	minX, minY := b.Max.X, b.Max.Y
	maxX, maxY := b.Min.X, b.Min.Y
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.NRGBAAt(x, y).A > 8 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x+1 > maxX {
					maxX = x + 1
				}
				if y+1 > maxY {
					maxY = y + 1
				}
			}
		}
	}
	if maxX <= minX || maxY <= minY {
		return image.Rectangle{}
	}
	return image.Rect(minX, minY, maxX, maxY)
}

func sampleBilinearNRGBA(img *image.NRGBA, fx, fy float64) (r, g, b, a float64) {
	bd := img.Bounds()
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	get := func(x, y int) (float64, float64, float64, float64) {
		if x < bd.Min.X || x >= bd.Max.X || y < bd.Min.Y || y >= bd.Max.Y {
			return 0, 0, 0, 0
		}
		c := img.NRGBAAt(x, y)
		ca := float64(c.A) / 255.0
		return (float64(c.R) / 255.0) * ca, (float64(c.G) / 255.0) * ca, (float64(c.B) / 255.0) * ca, ca
	}
	r00, g00, b00, a00 := get(x0, y0)
	r10, g10, b10, a10 := get(x0+1, y0)
	r01, g01, b01, a01 := get(x0, y0+1)
	r11, g11, b11, a11 := get(x0+1, y0+1)
	w00 := (1 - tx) * (1 - ty)
	w10 := tx * (1 - ty)
	w01 := (1 - tx) * ty
	w11 := tx * ty
	pa := a00*w00 + a10*w10 + a01*w01 + a11*w11
	if pa <= 1e-5 {
		return 0, 0, 0, 0
	}
	pr := r00*w00 + r10*w10 + r01*w01 + r11*w11
	pg := g00*w00 + g10*w10 + g01*w01 + g11*w11
	pb := b00*w00 + b10*w10 + b01*w01 + b11*w11
	return pr / pa, pg / pa, pb / pa, pa
}

func clampByte(v float64) byte {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return byte(v)
}

// UILogoBitmap returns the premultiplied BGRA bitmap decoded from assets/ui_logo.png
// (generated from assets/ui_logo.svg) for GPU rendering via ui.Image.
func UILogoBitmap() gfx.Bitmap {
	uiLogoOnce.Do(func() {
		img, err := png.Decode(bytes.NewReader(assets.UILogoPNG))
		if err != nil {
			return
		}
		uiLogoBitmap = imageToPremulBGRA(img, 0x5A49504C0001)
	})
	return uiLogoBitmap
}

func imageToPremulBGRA(img image.Image, cacheID uint64) gfx.Bitmap {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	pix := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r16, g16, b16, a16 := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			// image.Image.RGBA() already returns premultiplied 16-bit components.
			off := (y*w + x) * 4
			pix[off+0] = byte(b16 >> 8)
			pix[off+1] = byte(g16 >> 8)
			pix[off+2] = byte(r16 >> 8)
			pix[off+3] = byte(a16 >> 8)
		}
	}
	return gfx.Bitmap{
		Pix:     pix,
		Width:   w,
		Height:  h,
		Stride:  w * 4,
		ID:      cacheID,
		Version: 1,
	}
}

func findWindowsIconICO(dark bool) string {
	if runtime.GOOS != "windows" {
		return ""
	}
	name := "app_icon_light.ico"
	if dark {
		name = "app_icon_dark.ico"
	}
	var candidates []string
	if exe, err := os.Executable(); err == nil && exe != "" {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "assets", name),
			filepath.Join(dir, "..", "assets", name),
		)
	}
	if wd, err := os.Getwd(); err == nil && wd != "" {
		candidates = append(candidates, filepath.Join(wd, "assets", name))
	}
	for _, p := range candidates {
		abs, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		if st, err := os.Stat(abs); err == nil && !st.IsDir() {
			return abs
		}
	}
	return ""
}
