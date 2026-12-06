//go:build ignore

// Command build_android_icons generates Android launcher mipmaps, notification
// monochrome status icons, and UI drawable assets from assets/*.png.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
)

func main() {
	lightImg := mustLoadNRGBA(filepath.Join("assets", "app_icon_light.png"))
	darkImg := mustLoadNRGBA(filepath.Join("assets", "app_icon_dark.png"))
	logoImg := mustLoadNRGBA(filepath.Join("assets", "ui_logo.png"))

	resRoot := filepath.Join("android", "app", "src", "main", "res")

	// 1. Copy/resize drawable assets for Compose UI & notification icon
	drawDir := filepath.Join(resRoot, "drawable")
	mustWritePNG(filepath.Join(drawDir, "app_logo.png"), resizeNRGBA(logoImg, 256, 256))
	mustWritePNG(filepath.Join(drawDir, "app_icon_light.png"), resizeNRGBA(lightImg, 256, 256))
	mustWritePNG(filepath.Join(drawDir, "app_icon_dark.png"), resizeNRGBA(darkImg, 256, 256))
	mustWritePNG(filepath.Join(drawDir, "ic_stat_vivazipline.png"), makeMonochromeStatusIcon(logoImg, 64))

	// 2. Generate mipmap-*/ic_launcher.png and ic_launcher_round.png for all Android densities
	densities := []struct {
		dir  string
		size int
	}{
		{"mipmap-mdpi", 48},
		{"mipmap-hdpi", 72},
		{"mipmap-xhdpi", 96},
		{"mipmap-xxhdpi", 144},
		{"mipmap-xxxhdpi", 192},
	}
	for _, d := range densities {
		dir := filepath.Join(resRoot, d.dir)
		sq := resizeNRGBA(lightImg, d.size, d.size)
		mustWritePNG(filepath.Join(dir, "ic_launcher.png"), sq)
		mustWritePNG(filepath.Join(dir, "ic_launcher_round.png"), maskCircle(sq))
		fmt.Printf("generated %s/ic_launcher.png & ic_launcher_round.png (%dx%d)\n", d.dir, d.size, d.size)
	}
}

func mustLoadNRGBA(path string) *image.NRGBA {
	f, err := os.Open(path)
	if err != nil {
		log.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		log.Fatalf("decode %s: %v", path, err)
	}
	return toNRGBA(img)
}

func mustWritePNG(path string, img image.Image) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatalf("mkdir %s: %v", path, err)
	}
	f, err := os.Create(path)
	if err != nil {
		log.Fatalf("create %s: %v", path, err)
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		log.Fatalf("encode %s: %v", path, err)
	}
	if err := f.Close(); err != nil {
		log.Fatalf("close %s: %v", path, err)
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

func resizeNRGBA(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	sb := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		for x := 0; x < dstW; x++ {
			var sumR, sumG, sumB, sumA float64
			for sy := 0; sy < 3; sy++ {
				for sx := 0; sx < 3; sx++ {
					u := (float64(x) + (float64(sx)+0.5)/3.0) / float64(dstW)
					v := (float64(y) + (float64(sy)+0.5)/3.0) / float64(dstH)
					fx := u*float64(sb.Dx()) - 0.5 + float64(sb.Min.X)
					fy := v*float64(sb.Dy()) - 0.5 + float64(sb.Min.Y)
					r, g, b, a := sampleBilinear(src, fx, fy)
					sumR += r * a
					sumG += g * a
					sumB += b * a
					sumA += a
				}
			}
			a := sumA / 9.0
			if a <= 0.002 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{
				R: clampByte(sumR / sumA * 255.0),
				G: clampByte(sumG / sumA * 255.0),
				B: clampByte(sumB / sumA * 255.0),
				A: clampByte(a * 255.0),
			})
		}
	}
	return dst
}

func makeMonochromeStatusIcon(src *image.NRGBA, size int) *image.NRGBA {
	scaled := resizeNRGBA(src, size-8, size-8)
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	sb := scaled.Bounds()
	for y := 0; y < sb.Dy(); y++ {
		for x := 0; x < sb.Dx(); x++ {
			c := scaled.NRGBAAt(x, y)
			if c.A > 0 {
				dst.SetNRGBA(x+4, y+4, color.NRGBA{R: 255, G: 255, B: 255, A: c.A})
			}
		}
	}
	return dst
}

func maskCircle(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	cx := float64(w) * 0.5
	cy := float64(h) * 0.5
	r := math.Min(cx, cy) - 0.5
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := (float64(x) + 0.5) - cx
			dy := (float64(y) + 0.5) - cy
			dist := math.Hypot(dx, dy)
			if dist > r+0.75 {
				continue
			}
			c := src.NRGBAAt(x, y)
			if dist > r-0.75 {
				factor := (r + 0.75 - dist) / 1.5
				if factor < 0 {
					factor = 0
				} else if factor > 1 {
					factor = 1
				}
				c.A = clampByte(float64(c.A) * factor)
			}
			dst.SetNRGBA(x, y, c)
		}
	}
	return dst
}

func sampleBilinear(img *image.NRGBA, fx, fy float64) (r, g, b, a float64) {
	bd := img.Bounds()
	if fx < float64(bd.Min.X) {
		fx = float64(bd.Min.X)
	}
	if fy < float64(bd.Min.Y) {
		fy = float64(bd.Min.Y)
	}
	maxX := float64(bd.Max.X - 1)
	maxY := float64(bd.Max.Y - 1)
	if fx > maxX {
		fx = maxX
	}
	if fy > maxY {
		fy = maxY
	}
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	x1 := x0 + 1
	y1 := y0 + 1
	if x1 >= bd.Max.X {
		x1 = bd.Max.X - 1
	}
	if y1 >= bd.Max.Y {
		y1 = bd.Max.Y - 1
	}
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	c00 := img.NRGBAAt(x0, y0)
	c10 := img.NRGBAAt(x1, y0)
	c01 := img.NRGBAAt(x0, y1)
	c11 := img.NRGBAAt(x1, y1)
	w00 := (1 - tx) * (1 - ty)
	w10 := tx * (1 - ty)
	w01 := (1 - tx) * ty
	w11 := tx * ty
	a00, a10, a01, a11 := float64(c00.A)/255, float64(c10.A)/255, float64(c01.A)/255, float64(c11.A)/255
	a = a00*w00 + a10*w10 + a01*w01 + a11*w11
	if a <= 1e-6 {
		return 0, 0, 0, 0
	}
	pr := (float64(c00.R)/255*a00)*w00 + (float64(c10.R)/255*a10)*w10 + (float64(c01.R)/255*a01)*w01 + (float64(c11.R)/255*a11)*w11
	pg := (float64(c00.G)/255*a00)*w00 + (float64(c10.G)/255*a10)*w10 + (float64(c01.G)/255*a01)*w01 + (float64(c11.G)/255*a11)*w11
	pb := (float64(c00.B)/255*a00)*w00 + (float64(c10.B)/255*a10)*w10 + (float64(c01.B)/255*a01)*w01 + (float64(c11.B)/255*a11)*w11
	return pr / a, pg / a, pb / a, a
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}
