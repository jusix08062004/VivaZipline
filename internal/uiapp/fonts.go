package uiapp

import "vivazipline/internal/branding"

// FontOption describes a selectable proportional interface font preset.
type FontOption = branding.FontOption

// SupportedFonts lists the selectable proportional UI font families.
var SupportedFonts = branding.SupportedFonts

var registeredFontErrs []error

// RegisterBundledFonts loads the embedded TrueType font files into the running Viva process.
func RegisterBundledFonts() map[string]string {
	fams := branding.RegisterBundledFonts()
	registeredFontErrs = branding.RegisteredFontErrs()
	return fams
}

// NormalizeFontID maps persisted or user-supplied font names to a canonical preset ID.
func NormalizeFontID(id string) string { return branding.NormalizeFontID(id) }

// FontIndex returns the index of a font preset inside SupportedFonts.
func FontIndex(id string) int { return branding.FontIndex(id) }

// FontFamilyForID returns the platform family name passed to app.SetInterfaceFontFamily.
func FontFamilyForID(id string) string { return branding.FontFamilyForID(id) }
