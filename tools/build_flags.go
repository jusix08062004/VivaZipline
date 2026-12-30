//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/tools/iconcompile"
)

func main() {
	svgFiles, err := filepath.Glob("assets/flags/*.svg")
	if err != nil {
		panic(err)
	}
	if len(svgFiles) == 0 {
		panic("no SVG files found in assets/flags/*.svg")
	}
	sort.Strings(svgFiles)

	compiled := make(map[string]gfx.Icon, len(svgFiles))
	for _, p := range svgFiles {
		raw, rerr := os.ReadFile(p)
		if rerr != nil {
			panic(rerr)
		}
		code := strings.TrimSuffix(filepath.Base(p), ".svg")
		normalized := normalizeSVGForViva(code, string(raw))
		ic, cerr := iconcompile.Compile("flag_"+code, []byte(normalized))
		if cerr != nil {
			panic(fmt.Errorf("compile %s: %w", p, cerr))
		}
		// Keep explicit stroke-width clear when filled Layers carry everything cleanly.
		ic.Stroke = 0
		ic.Commands = nil
		compiled["Flag_"+code] = ic
	}

	out, err := iconcompile.Generate("ui", compiled, "Flag vector icons compiled from assets/flags/*.svg (lipis/flag-icons).")
	if err != nil {
		panic(err)
	}
	var b strings.Builder
	b.Write(out)
	b.WriteString("\n// FlagIcons maps each UI language code to its compiled GPU vector gfx.Icon.\nvar FlagIcons = map[string]gfx.Icon{\n")
	for _, p := range svgFiles {
		code := strings.TrimSuffix(filepath.Base(p), ".svg")
		b.WriteString(fmt.Sprintf("\t%q: Flag_%s,\n", code, code))
	}
	b.WriteString("}\n")

	if err := os.WriteFile("internal/ui/flags_vectors.go", []byte(b.String()), 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("Generated internal/ui/flags_vectors.go with %d vector flags.\n", len(compiled))
}

func normalizeSVGForViva(code, svg string) string {
	s := svg
	s = strings.ReplaceAll(s, `fill="red"`, `fill="#ff0000"`)
	s = strings.ReplaceAll(s, `fill="gold"`, `fill="#ffd700"`)
	if code == "ko" {
		s = strings.ReplaceAll(s, `<path stroke="#fff" d="M0 17v10"/>`, `<path fill="#ffffff" d="M-0.9 17h1.8v10h-1.8z"/>`)
		s = strings.ReplaceAll(s, `<path stroke="#fff" d="M0-23.5v3M0 17v3.5m0 3v3"/>`, `<path fill="#ffffff" d="M-0.9-23.5h1.8v3h-1.8zM-0.9 17h1.8v3.5h-1.8zM-0.9 23.5h1.8v3h-1.8z"/>`)
	}
	return s
}
