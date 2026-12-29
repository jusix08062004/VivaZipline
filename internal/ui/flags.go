package ui

import (
	"bytes"
	"image/png"
	"sync"

	"github.com/vivaui/viva/gfx"
	vivaui "github.com/vivaui/viva/ui"

	"vivazipline/assets"
)

var (
	flagBmpMu  sync.Mutex
	flagBmps          = map[string]gfx.Bitmap{}
	flagNextID uint64 = 0xF1A90001
)

func flagBitmap(code string) gfx.Bitmap {
	flagBmpMu.Lock()
	if bmp, ok := flagBmps[code]; ok && bmp.Width > 0 {
		flagBmpMu.Unlock()
		return bmp
	}
	flagBmpMu.Unlock()

	raw, err := assets.FlagsFS.ReadFile("flags/" + code + ".png")
	if err != nil {
		return gfx.Bitmap{}
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return gfx.Bitmap{}
	}

	flagBmpMu.Lock()
	defer flagBmpMu.Unlock()
	if bmp, ok := flagBmps[code]; ok && bmp.Width > 0 {
		return bmp
	}
	flagNextID++
	bmp := imageToPremulBGRA(img, flagNextID)
	flagBmps[code] = bmp
	return bmp
}

func paintLangFlagBadge(code string) {
	theme := vivaui.PageTheme()
	bmp := flagBitmap(code)
	vivaui.Row().
		Size(24, 18).
		Radius(3).
		Border(1, theme.Border.WithAlpha(0.85)).
		Clip().
		Shrink(0).
		Children(func() {
			if bmp.Width > 0 {
				vivaui.Image(bmp).Size(24, 18).Radius(2)
			}
		})
}
