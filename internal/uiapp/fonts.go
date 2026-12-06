package uiapp

import (
	"strings"
	"sync"

	"github.com/vivaui/viva/app"

	"vivazipline/assets"
)

// FontOption describes a selectable proportional interface font preset.
type FontOption struct {
	ID     string
	Family string // empty string restores platform default ("System UI")
	Label  string
}

// SupportedFonts lists the selectable proportional UI font families.
// System UI uses the OS default; Inter, Manrope, IBM Plex Sans, and Anthropic Sans
// are embedded in assets/fonts and registered at runtime with Viva.
var SupportedFonts = []FontOption{
	{ID: "system", Family: "", Label: "System UI"},
	{ID: "inter", Family: "Inter", Label: "Inter"},
	{ID: "manrope", Family: "Manrope", Label: "Manrope"},
	{ID: "ibm-plex-sans", Family: "IBM Plex Sans", Label: "IBM Plex Sans"},
	{ID: "anthropic-sans", Family: "Anthropic Sans", Label: "Anthropic Sans"},
}

var (
	fontsOnce          sync.Once
	registeredFamilies = map[string]string{}
	registeredFontErrs []error
)

// RegisterBundledFonts loads the embedded TrueType font files into the running Viva process
// so every listed UI font works out of the box without system-wide font installation.
func RegisterBundledFonts() map[string]string {
	fontsOnce.Do(func() {
		entries := []struct {
			id   string
			data [][]byte
		}{
			{id: "inter", data: [][]byte{assets.FontInterTTF}},
			{id: "manrope", data: [][]byte{assets.FontManropeTTF}},
			{id: "ibm-plex-sans", data: [][]byte{assets.FontIBMPlexSansTTF}},
			{
				id: "anthropic-sans",
				data: [][]byte{
					assets.FontAnthropicSansRegularTTF,
					assets.FontAnthropicSansMediumTTF,
					assets.FontAnthropicSansSemiBoldTTF,
					assets.FontAnthropicSansBoldTTF,
				},
			},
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
	case "anthropic-sans", "anthropic sans", "antropic sans", "antropic-sans", "anthropicsans":
		return "anthropic-sans"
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

// FontFamilyForID returns the platform family name passed to app.SetInterfaceFontFamily.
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
