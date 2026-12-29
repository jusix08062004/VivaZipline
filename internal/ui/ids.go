package ui

import (
	"math"
	"runtime"
	"strings"
	"time"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	vivaui "github.com/vivaui/viva/ui"
)

const (
	// AppVersion follows Zero-based SemVer (0.Y.Z) and stays synced with viva.toml.
	AppVersion = "0.4.30"

	titlebarHeight   float32 = 44
	dlRowHeight      float32 = 72
	sidebarDefaultW  float32 = 256
	sidebarMinW      float32 = 244
	sidebarWorkspace float32 = 520
	detailDefaultH   float32 = 316
	detailMinH       float32 = 180
	detailMinListH   float32 = 200
)

var (
	motionSnap   = gfx.SpringMotion(220*time.Millisecond, 0.12)
	motionSmooth = gfx.SpringMotion(260*time.Millisecond, 0.08)

	panelPresence = gfx.Presence{
		Motion:  motionSmooth,
		Fade:    true,
		Scale:   0.985,
		SlideIn: gfx.Point{Y: 8},
	}

	overlayPresence = gfx.Presence{
		Motion: motionSnap,
		Fade:   true,
		Scale:  0.97,
	}

	tabIndices3  = []int{0, 1, 2}
	tabIndices4  = []int{0, 1, 2, 3}
	tabIndices5  = []int{0, 1, 2, 3, 4}
	tabIndices6  = []int{0, 1, 2, 3, 4, 5}
	themeIndices = func() []int {
		idx := make([]int, len(SupportedThemes))
		for i := range idx {
			idx[i] = i
		}
		return idx
	}()
	langIndices = func() []int {
		idx := make([]int, len(SupportedLanguages))
		for i := range idx {
			idx[i] = i
		}
		return idx
	}()
	fontIndices = func() []int {
		idx := make([]int, len(SupportedFonts))
		for i := range idx {
			idx[i] = i
		}
		return idx
	}()
)

func langDisplayLabel(i int) string {
	if i < 0 || i >= len(langDisplayNames) {
		return ""
	}
	return langDisplayNames[i]
}

const (
	animSlotSelect uint8 = 1
	animSlotProg   uint8 = 2
	animSlotBadge  uint8 = 3
	animSlotHover  uint8 = 4
)

// softPrimaryButtonRecipe renders primary action buttons with a calmer teal-slate tone,
// subtle elevation shadow, and smooth hover transition.
var softPrimaryButtonRecipe = func(palette gfx.Theme, variant components.ButtonVariant, state gfx.State) components.ButtonLook {
	defLight := gfx.LightThemeBlue().Primary
	defDark := gfx.DarkThemeBlue().Primary
	if palette.Primary == defLight || palette.Primary == defDark {
		if palette.Background.Red < 0.5 {
			palette.Primary = gfx.RGB(38, 128, 146)
			palette.PrimaryForeground = gfx.RGB(244, 250, 252)
		} else {
			palette.Primary = gfx.RGB(20, 130, 145)
			palette.PrimaryForeground = gfx.RGB(255, 255, 255)
		}
	}
	look := components.ButtonRecipe(palette, variant, state)
	if !state.Disabled {
		if state.Hovered {
			look.Shadow = gfx.ShadowMD
		} else {
			look.Shadow = gfx.ShadowSM
		}
	}
	return look
}

func hoverAnim(b vivaui.Box, slot uint8) float32 {
	canvas := vivaui.Canvas()
	if canvas == nil || !b.Valid() || b.N().ID == (gfx.ID{}) {
		return 0
	}
	var target float32
	if b.State().Hovered && !b.State().Disabled {
		target = 1
	}
	return canvas.Animate(b.N().ID, slot, target, motionSnap)
}

func hoverRotateIcon(b vivaui.Box, deg float32) vivaui.Box {
	t := hoverAnim(b, animSlotHover)
	if t == 0 {
		return b
	}
	return b.IconTransform(gfx.IconTransform{
		Rotate: t * deg * (math.Pi / 180),
		Scale:  1 + t*0.08,
	})
}

func hoverScaleIcon(b vivaui.Box, scaleAdd float32) vivaui.Box {
	t := hoverAnim(b, animSlotHover)
	if t == 0 {
		return b
	}
	return b.IconTransform(gfx.IconTransform{
		Scale: 1 + t*scaleAdd,
	})
}

func shortcutLabel(key string) string {
	if runtime.GOOS == "darwin" {
		return "⌘" + key
	}
	return "Ctrl+" + key
}

func shortcutHint(key string) string {
	return " (" + shortcutLabel(key) + ")"
}

func applyActionButtonState(b vivaui.Box, label string, disabled bool) vivaui.Box {
	cursor := gfx.PointerCursorHand
	if disabled {
		cursor = gfx.PointerCursorNotAllowed
	}
	return b.Disabled(disabled).HitWith(b.N().ID, label, gfx.HitOptions{
		Role:     gfx.RoleButton,
		Disabled: disabled,
		Cursor:   cursor,
	})
}

// middleEllipsisExt truncates long file paths in the middle while keeping the trailing extension visible.
func middleEllipsisExt(path string, maxRunes int) string {
	r := []rune(path)
	if maxRunes < 14 || len(r) <= maxRunes {
		return path
	}
	tail := 14
	if dot := strings.LastIndex(path, "."); dot >= 0 && len(path)-dot <= 12 {
		extRunes := len([]rune(path[dot:]))
		tail = max(extRunes+8, 14)
	}
	if tail > maxRunes-7 {
		tail = maxRunes - 7
	}
	head := maxRunes - tail - 3
	if head < 4 {
		head = 4
	}
	return string(r[:head]) + "..." + string(r[len(r)-tail:])
}
