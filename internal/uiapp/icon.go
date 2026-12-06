package uiapp

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/app/iconpng"
	"github.com/vivaui/viva/gfx"

	"vivazipline/assets"
)

// SupportedAppIcons lists all selectable application icon presets in Settings order.
var SupportedAppIcons = []string{"auto", "light", "dark", "ocean", "emerald", "sunset", "classic"}

// NormalizeAppIconID returns a canonical SupportedAppIcons entry or "auto".
func NormalizeAppIconID(id string) string {
	low := strings.ToLower(strings.TrimSpace(id))
	for _, k := range SupportedAppIcons {
		if k == low {
			return k
		}
	}
	return "auto"
}

// AppIconIndex returns the index of id in SupportedAppIcons.
func AppIconIndex(id string) int {
	norm := NormalizeAppIconID(id)
	for i, k := range SupportedAppIcons {
		if k == norm {
			return i
		}
	}
	return 0
}

var (
	lightIconOnce sync.Once
	lightWinIcon  app.WindowIcon

	darkIconOnce sync.Once
	darkWinIcon  app.WindowIcon

	uiLogoOnce   sync.Once
	uiLogoBitmap gfx.Bitmap

	appIconLightBmpOnce sync.Once
	appIconLightBitmap  gfx.Bitmap

	appIconDarkBmpOnce sync.Once
	appIconDarkBitmap  gfx.Bitmap

	variantIconMu  sync.Mutex
	variantWinIcon = map[string]app.WindowIcon{}
	variantBitmaps = map[string]gfx.Bitmap{}
	variantTray    = map[string]app.StatusIcon{}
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
			trayDarkIcon = buildTransparentTrayIconFromPNG(assets.UILogoPNG, 32, true, true)
		})
		return trayDarkIcon
	}
	trayLightOnce.Do(func() {
		trayLightIcon = buildTransparentTrayIconFromPNG(assets.UILogoPNG, 32, false, true)
	})
	return trayLightIcon
}

// makeTrayIconForPreset returns a 32x32 StatusIcon styled for the chosen app icon preset.
func makeTrayIconForPreset(preset string, darkFallback bool) app.StatusIcon {
	id := NormalizeAppIconID(preset)
	if id == "auto" {
		if darkFallback {
			id = "dark"
		} else {
			id = "light"
		}
	}
	if id == "classic" {
		return makeTrayIcon(darkFallback)
	}

	trayKey := id
	variantIconMu.Lock()
	if ic, ok := variantTray[trayKey]; ok && len(ic.RGBA) > 0 {
		variantIconMu.Unlock()
		return ic
	}
	variantIconMu.Unlock()

	var pngBytes []byte
	switch id {
	case "light":
		pngBytes = assets.AppIconLightPNG
	case "dark":
		pngBytes = assets.AppIconDarkPNG
	default:
		pngBytes = buildVariantIconPNG(id)
	}
	st := buildTransparentTrayIconFromPNG(pngBytes, 32, false, false)
	variantIconMu.Lock()
	variantTray[trayKey] = st
	variantIconMu.Unlock()
	return st
}

func buildTransparentTrayIconFromPNG(pngBytes []byte, size int, forDarkBar, allowTemplate bool) app.StatusIcon {
	img, err := png.Decode(bytes.NewReader(pngBytes))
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

			if allowTemplate && runtime.GOOS == "darwin" {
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
		Template: allowTemplate && runtime.GOOS == "darwin",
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

// WindowIconForPreset returns a decoded 256x256 WindowIcon (and multi-res Windows .ico path)
// for one of SupportedAppIcons ("light", "dark", "ocean", "emerald", "sunset", "classic").
func WindowIconForPreset(preset string, darkFallback bool) app.WindowIcon {
	id := NormalizeAppIconID(preset)
	if id == "auto" {
		if darkFallback {
			id = "dark"
		} else {
			id = "light"
		}
	}
	if id == "light" {
		return MainWindowIconForTheme(false)
	}
	if id == "dark" {
		return MainWindowIconForTheme(true)
	}

	variantIconMu.Lock()
	if wi, ok := variantWinIcon[id]; ok {
		variantIconMu.Unlock()
		return wi
	}
	variantIconMu.Unlock()

	pngBytes := buildVariantIconPNG(id)
	icon, err := iconpng.DecodeFit(pngBytes, 256)
	if err != nil {
		return MainWindowIconForTheme(darkFallback)
	}
	if runtime.GOOS == "windows" {
		icon.ResourcePath = writeVariantICO(id, pngBytes)
	}

	variantIconMu.Lock()
	variantWinIcon[id] = icon
	variantIconMu.Unlock()
	return icon
}

// AppIconBitmapForPreset returns a crisp premultiplied BGRA bitmap for UI headers, modals, and previews.
func AppIconBitmapForPreset(preset string, darkFallback bool) gfx.Bitmap {
	id := NormalizeAppIconID(preset)
	if id == "auto" {
		if darkFallback {
			id = "dark"
		} else {
			id = "light"
		}
	}
	if id == "light" {
		return AppIconBitmapForTheme(false)
	}
	if id == "dark" {
		return AppIconBitmapForTheme(true)
	}
	if id == "classic" {
		return UILogoBitmap()
	}

	variantIconMu.Lock()
	if bmp, ok := variantBitmaps[id]; ok && len(bmp.Pix) > 0 {
		variantIconMu.Unlock()
		return bmp
	}
	variantIconMu.Unlock()

	pngBytes := buildVariantIconPNG(id)
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return AppIconBitmapForTheme(darkFallback)
	}
	cacheID := uint64(0x5A49504C0100)
	for _, ch := range id {
		cacheID = cacheID*33 + uint64(ch)
	}
	bmp := imageToPremulBGRA(img, cacheID)
	variantIconMu.Lock()
	variantBitmaps[id] = bmp
	variantIconMu.Unlock()
	return bmp
}

type iconPalette struct {
	bg     color.NRGBA
	circle color.NRGBA
	accent color.NRGBA
}

func presetPalette(id string) iconPalette {
	switch id {
	case "ocean":
		return iconPalette{
			bg:     color.NRGBA{R: 12, G: 52, B: 92, A: 255},
			circle: color.NRGBA{R: 15, G: 76, B: 129, A: 255},
			accent: color.NRGBA{R: 14, G: 165, B: 233, A: 255},
		}
	case "emerald":
		return iconPalette{
			bg:     color.NRGBA{R: 6, G: 56, B: 43, A: 255},
			circle: color.NRGBA{R: 11, G: 79, B: 60, A: 255},
			accent: color.NRGBA{R: 16, G: 185, B: 129, A: 255},
		}
	default: // sunset
		return iconPalette{
			bg:     color.NRGBA{R: 46, G: 19, B: 45, A: 255},
			circle: color.NRGBA{R: 68, G: 28, B: 62, A: 255},
			accent: color.NRGBA{R: 249, G: 115, B: 22, A: 255},
		}
	}
}

func buildVariantIconPNG(id string) []byte {
	if id == "classic" {
		return assets.UILogoPNG
	}
	img, err := png.Decode(bytes.NewReader(assets.AppIconDarkPNG))
	if err != nil {
		return assets.AppIconDarkPNG
	}
	nrgba := toNRGBA(img)
	bd := nrgba.Bounds()
	dst := image.NewNRGBA(bd)
	pal := presetPalette(id)

	for y := bd.Min.Y; y < bd.Max.Y; y++ {
		for x := bd.Min.X; x < bd.Max.X; x++ {
			c := nrgba.NRGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			// Preserve crisp white arrow strokes verbatim.
			if c.R > 210 && c.G > 210 && c.B > 210 {
				dst.SetNRGBA(x, y, c)
				continue
			}
			// Blend V-chevron teal (#0097A7) vs dark rounded-rect (#13313D) & inner circle (#1B4353).
			gDif := float64(c.G) - float64(c.R)
			if gDif > 70 {
				t := min(max((gDif-70)/80.0, 0), 1)
				base := blendNRGBA(pal.circle, pal.accent, t)
				base.A = c.A
				dst.SetNRGBA(x, y, base)
			} else if c.B > 72 {
				dst.SetNRGBA(x, y, color.NRGBA{R: pal.circle.R, G: pal.circle.G, B: pal.circle.B, A: c.A})
			} else {
				dst.SetNRGBA(x, y, color.NRGBA{R: pal.bg.R, G: pal.bg.G, B: pal.bg.B, A: c.A})
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return assets.AppIconDarkPNG
	}
	return buf.Bytes()
}

func blendNRGBA(a, b color.NRGBA, t float64) color.NRGBA {
	return color.NRGBA{
		R: clampByte(float64(a.R)*(1-t) + float64(b.R)*t),
		G: clampByte(float64(a.G)*(1-t) + float64(b.G)*t),
		B: clampByte(float64(a.B)*(1-t) + float64(b.B)*t),
		A: 255,
	}
}

func scaleNRGBA(src *image.NRGBA, size int) []byte {
	bd := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	srcW := float64(bd.Dx())
	srcH := float64(bd.Dy())
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var sumR, sumG, sumB, sumA float64
			for sy := 0; sy < 2; sy++ {
				for sx := 0; sx < 2; sx++ {
					fx := ((float64(x)+(float64(sx)+0.5)/2.0)/float64(size))*srcW + float64(bd.Min.X)
					fy := ((float64(y)+(float64(sy)+0.5)/2.0)/float64(size))*srcH + float64(bd.Min.Y)
					r, g, b, a := sampleBilinearNRGBA(src, fx, fy)
					sumR += r * a
					sumG += g * a
					sumB += b * a
					sumA += a
				}
			}
			a := sumA / 4.0
			if a <= 0.004 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{
				R: clampByte(math.Round((sumR / sumA) * 255)),
				G: clampByte(math.Round((sumG / sumA) * 255)),
				B: clampByte(math.Round((sumB / sumA) * 255)),
				A: clampByte(math.Round(a * 255)),
			})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, dst)
	return buf.Bytes()
}

func writeVariantICO(id string, png256 []byte) string {
	img, err := png.Decode(bytes.NewReader(png256))
	if err != nil {
		return ""
	}
	src := toNRGBA(img)
	sizes := []int{16, 32, 48, 256}
	frames := make([][]byte, len(sizes))
	for i, s := range sizes {
		frames[i] = scaleNRGBA(src, s)
	}
	var ico bytes.Buffer
	_ = binary.Write(&ico, binary.LittleEndian, uint16(0))          // reserved
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1))          // type ICO
	_ = binary.Write(&ico, binary.LittleEndian, uint16(len(sizes))) // count
	off := uint32(6 + 16*len(sizes))
	for i, s := range sizes {
		bDim := byte(s)
		if s >= 256 {
			bDim = 0
		}
		ico.Write([]byte{bDim, bDim, 0, 0})
		_ = binary.Write(&ico, binary.LittleEndian, uint16(1))
		_ = binary.Write(&ico, binary.LittleEndian, uint16(32))
		_ = binary.Write(&ico, binary.LittleEndian, uint32(len(frames[i])))
		_ = binary.Write(&ico, binary.LittleEndian, off)
		off += uint32(len(frames[i]))
	}
	for _, f := range frames {
		ico.Write(f)
	}

	dir := filepath.Join(os.TempDir(), "vivazipline-icons")
	if os.MkdirAll(dir, 0o700) != nil {
		return ""
	}
	dst := filepath.Join(dir, "app_icon_"+id+".ico")
	icoBytes := ico.Bytes()
	if existing, err := os.ReadFile(dst); err == nil && bytes.Equal(existing, icoBytes) {
		return dst
	}
	if os.WriteFile(dst, icoBytes, 0o600) != nil {
		return ""
	}
	return dst
}

// AppIconBitmapForTheme returns the premultiplied BGRA bitmap decoded from
// assets/app_icon_light.png or assets/app_icon_dark.png matching the active theme.
func AppIconBitmapForTheme(dark bool) gfx.Bitmap {
	if dark {
		appIconDarkBmpOnce.Do(func() {
			img, err := png.Decode(bytes.NewReader(assets.AppIconDarkPNG))
			if err != nil {
				return
			}
			appIconDarkBitmap = imageToPremulBGRA(img, 0x5A49504C0003)
		})
		if len(appIconDarkBitmap.Pix) > 0 {
			return appIconDarkBitmap
		}
	} else {
		appIconLightBmpOnce.Do(func() {
			img, err := png.Decode(bytes.NewReader(assets.AppIconLightPNG))
			if err != nil {
				return
			}
			appIconLightBitmap = imageToPremulBGRA(img, 0x5A49504C0002)
		})
		if len(appIconLightBitmap.Pix) > 0 {
			return appIconLightBitmap
		}
	}
	return UILogoBitmap()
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
	// Standalone binary fallback: write embedded multi-res .ico to temp dir so
	// Windows window/taskbar icon swaps work even when assets/ is not next to the exe.
	icoBytes := assets.AppIconLightICO
	if dark {
		icoBytes = assets.AppIconDarkICO
	}
	if len(icoBytes) > 0 {
		dir := filepath.Join(os.TempDir(), "vivazipline-icons")
		if os.MkdirAll(dir, 0o700) == nil {
			dst := filepath.Join(dir, name)
			if existing, err := os.ReadFile(dst); err == nil && bytes.Equal(existing, icoBytes) {
				return dst
			}
			if os.WriteFile(dst, icoBytes, 0o600) == nil {
				return dst
			}
		}
	}
	return ""
}
