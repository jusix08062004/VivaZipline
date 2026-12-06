package branding

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"sync"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"

	"vivazipline/assets"
)

// FontOption describes a selectable proportional interface font preset.
type FontOption struct {
	ID     string
	Family string // empty string restores platform default ("System UI")
	Label  string
}

// SupportedFonts lists the selectable proportional UI font families.
var SupportedFonts = []FontOption{
	{ID: "system", Family: "", Label: "System UI"},
	{ID: "inter", Family: "Inter", Label: "Inter"},
	{ID: "manrope", Family: "Manrope", Label: "Manrope"},
	{ID: "ibm-plex-sans", Family: "IBM Plex Sans", Label: "IBM Plex Sans"},
}

var (
	fontsOnce          sync.Once
	registeredFamilies = map[string]string{}
	registeredFontErrs []error

	uiLogoOnce   sync.Once
	uiLogoBitmap gfx.Bitmap

	iconLightOnce   sync.Once
	iconLightBitmap gfx.Bitmap

	iconDarkOnce   sync.Once
	iconDarkBitmap gfx.Bitmap
)

// RegisterBundledFonts loads the embedded TrueType font files into the running Viva process
// so every listed UI font works out of the box across desktop and WebAssembly builds.
func RegisterBundledFonts() map[string]string {
	fontsOnce.Do(func() {
		entries := []struct {
			id   string
			data [][]byte
		}{
			{id: "inter", data: [][]byte{assets.FontInterTTF}},
			{id: "manrope", data: [][]byte{assets.FontManropeTTF}},
			{id: "ibm-plex-sans", data: [][]byte{assets.FontIBMPlexSansTTF}},
		}
		for _, entry := range entries {
			var resolved string
			for _, raw := range entry.data {
				if len(raw) == 0 {
					continue
				}
				fam, _, err := app.RegisterFont(raw)
				if err != nil {
					registeredFontErrs = append(registeredFontErrs, err)
					continue
				}
				if fam != "" && resolved == "" {
					resolved = fam
				}
			}
			if resolved != "" {
				registeredFamilies[entry.id] = resolved
			}
		}
	})
	return registeredFamilies
}

// RegisteredFontErrs returns any font registration errors collected during RegisterBundledFonts.
func RegisteredFontErrs() []error {
	return registeredFontErrs
}

// NormalizeFontID maps persisted or user-supplied font names to a canonical preset ID.
func NormalizeFontID(id string) string {
	norm := strings.TrimSpace(strings.ToLower(id))
	switch norm {
	case "", "system", "system ui", "system-ui", "default":
		return "system"
	case "inter":
		return "inter"
	case "manrope":
		return "manrope"
	case "ibm-plex-sans", "ibm plex sans", "ibmplexsans":
		return "ibm-plex-sans"
	default:
		return "system"
	}
}

// FontIndex returns the index of a font preset inside SupportedFonts.
func FontIndex(id string) int {
	norm := NormalizeFontID(id)
	for i, opt := range SupportedFonts {
		if opt.ID == norm {
			return i
		}
	}
	return 0
}

// FontFamilyForID returns the family name passed to app.SetInterfaceFontFamily.
func FontFamilyForID(id string) string {
	norm := NormalizeFontID(id)
	if fam, ok := RegisterBundledFonts()[norm]; ok && fam != "" {
		return fam
	}
	idx := FontIndex(norm)
	if idx < 0 || idx >= len(SupportedFonts) {
		return ""
	}
	return SupportedFonts[idx].Family
}

// UILogoBitmap decodes embedded assets/ui_logo.png into a premultiplied BGRA bitmap.
func UILogoBitmap() gfx.Bitmap {
	uiLogoOnce.Do(func() {
		uiLogoBitmap = decodePNGToBitmap(assets.UILogoPNG, 0x5A49504C0001)
	})
	return uiLogoBitmap
}

// AppIconLightBitmap decodes embedded assets/app_icon_light.png into a premultiplied BGRA bitmap.
func AppIconLightBitmap() gfx.Bitmap {
	iconLightOnce.Do(func() {
		iconLightBitmap = decodePNGToBitmap(assets.AppIconLightPNG, 0x5A49504C0002)
	})
	return iconLightBitmap
}

// AppIconDarkBitmap decodes embedded assets/app_icon_dark.png into a premultiplied BGRA bitmap.
func AppIconDarkBitmap() gfx.Bitmap {
	iconDarkOnce.Do(func() {
		iconDarkBitmap = decodePNGToBitmap(assets.AppIconDarkPNG, 0x5A49504C0003)
	})
	return iconDarkBitmap
}

func decodePNGToBitmap(raw []byte, cacheID uint64) gfx.Bitmap {
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return gfx.Bitmap{}
	}
	return ImageToPremulBGRA(img, cacheID)
}

// ImageToPremulBGRA converts an image.Image into premultiplied BGRA gfx.Bitmap pixels.
func ImageToPremulBGRA(img image.Image, cacheID uint64) gfx.Bitmap {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	pix := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r16, g16, b16, a16 := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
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
