//go:build ignore

// Command build_extensions regenerates browser extension icons from
// assets/app_icon_light.png and packages ready-to-load & distributable
// extension bundles for Chrome, Edge, and Firefox under build/extensions/.
package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	srcFile, err := os.Open(filepath.Join("assets", "app_icon_light.png"))
	if err != nil {
		log.Fatalf("open source icon: %v", err)
	}
	srcImg, err := png.Decode(srcFile)
	_ = srcFile.Close()
	if err != nil {
		log.Fatalf("decode source icon: %v", err)
	}
	nrgba := toNRGBA(srcImg)

	iconSizes := []int{16, 32, 48, 128, 256}
	iconsDir := filepath.Join("extension", "icons")
	if err := os.MkdirAll(iconsDir, 0o755); err != nil {
		log.Fatalf("mkdir icons: %v", err)
	}
	for _, sz := range iconSizes {
		out := resizeNRGBA(nrgba, sz, sz)
		dstPath := filepath.Join(iconsDir, fmt.Sprintf("icon%d.png", sz))
		if err := writePNG(dstPath, out); err != nil {
			log.Fatalf("write %s: %v", dstPath, err)
		}
		fmt.Printf("generated %s (%dx%d)\n", dstPath, sz, sz)
	}

	validateManifest(filepath.Join("extension", "manifest.json"))
	validateManifest(filepath.Join("extension", "manifest.firefox.json"))

	outRoot := filepath.Join("build", "extensions")
	_ = os.RemoveAll(outRoot)
	if err := os.MkdirAll(outRoot, 0o755); err != nil {
		log.Fatalf("mkdir build/extensions: %v", err)
	}

	type target struct {
		name         string
		archiveName  string
		manifestSrc  string
		stripKeyInFF bool
	}
	targets := []target{
		{
			name:        "chrome",
			archiveName: "vivazipline-chrome.zip",
			manifestSrc: "manifest.json",
		},
		{
			name:        "edge",
			archiveName: "vivazipline-edge.zip",
			manifestSrc: "manifest.json",
		},
		{
			name:         "firefox",
			archiveName:  "vivazipline-firefox.xpi",
			manifestSrc:  "manifest.firefox.json",
			stripKeyInFF: true,
		},
	}

	for _, tg := range targets {
		unpackedDir := filepath.Join(outRoot, tg.name)
		archivePath := filepath.Join(outRoot, tg.archiveName)
		if err := buildTarget("extension", unpackedDir, archivePath, tg.manifestSrc); err != nil {
			log.Fatalf("build %s extension: %v", tg.name, err)
		}
		fmt.Printf("built %s -> %s + %s\n", tg.name, unpackedDir, archivePath)
	}
}

func validateManifest(path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("read %s: %v", path, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		log.Fatalf("invalid json in %s: %v", path, err)
	}
	if _, hasKey := doc["key"]; hasKey {
		log.Fatalf("%s must not contain store-rejected \"key\" field", path)
	}
	if perms, ok := doc["permissions"].([]any); ok {
		for _, p := range perms {
			if s, _ := p.(string); s == "scripting" || s == "activeTab" {
				log.Fatalf("%s contains removed permission %q", path, s)
			}
		}
	}
}

func buildTarget(srcRoot, dstDir, archivePath, manifestFile string) error {
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	zf, err := os.Create(archivePath)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(zf)
	defer func() {
		_ = zw.Close()
		_ = zf.Close()
	}()

	err = filepath.WalkDir(srcRoot, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(srcRoot, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		// Only include the target browser's manifest as "manifest.json".
		if relSlash == "manifest.json" || relSlash == "manifest.firefox.json" {
			if relSlash != manifestFile {
				return nil
			}
			relSlash = "manifest.json"
		}
		if strings.HasPrefix(relSlash, ".") || strings.HasSuffix(strings.ToLower(relSlash), ".md") {
			return nil
		}

		dstPath := filepath.Join(dstDir, filepath.FromSlash(relSlash))
		if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(dstPath, data, 0o644); err != nil {
			return err
		}

		hdr := &zip.FileHeader{
			Name:   relSlash,
			Method: zip.Deflate,
		}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	})
	if err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return zf.Close()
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
	const samples = 4
	invSamples := 1.0 / float64(samples)
	invTotal := 1.0 / float64(samples*samples)

	for y := 0; y < dstH; y++ {
		for x := 0; x < dstW; x++ {
			var sumR, sumG, sumB, sumA float64
			for sy := 0; sy < samples; sy++ {
				for sx := 0; sx < samples; sx++ {
					u := (float64(x) + (float64(sx)+0.5)*invSamples) / float64(dstW)
					v := (float64(y) + (float64(sy)+0.5)*invSamples) / float64(dstH)
					fx := float64(sb.Min.X) + u*float64(sb.Dx()) - 0.5
					fy := float64(sb.Min.Y) + v*float64(sb.Dy()) - 0.5
					r, g, b, a := sampleBilinear(src, fx, fy)
					sumR += r * a
					sumG += g * a
					sumB += b * a
					sumA += a
				}
			}
			a := sumA * invTotal
			if a <= 1e-5 {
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
	return dst
}

func sampleBilinear(src *image.NRGBA, fx, fy float64) (r, g, b, a float64) {
	bd := src.Bounds()
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	get := func(x, y int) (float64, float64, float64, float64) {
		if x < bd.Min.X {
			x = bd.Min.X
		} else if x >= bd.Max.X {
			x = bd.Max.X - 1
		}
		if y < bd.Min.Y {
			y = bd.Min.Y
		} else if y >= bd.Max.Y {
			y = bd.Max.Y - 1
		}
		c := src.NRGBAAt(x, y)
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
	if pa <= 1e-6 {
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

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(f, img); err != nil {
		return err
	}
	return f.Close()
}

var _ = io.EOF
