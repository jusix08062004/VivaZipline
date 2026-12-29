package assets

import "embed"

// Embedded rasterized application icons and UI logo generated from
// app_icon_light.svg, app_icon_dark.svg, and ui_logo.svg.
var (
	//go:embed app_icon_light.png
	AppIconLightPNG []byte

	//go:embed app_icon_light.ico
	AppIconLightICO []byte

	//go:embed app_icon_dark.png
	AppIconDarkPNG []byte

	//go:embed app_icon_dark.ico
	AppIconDarkICO []byte

	//go:embed ui_logo.png
	UILogoPNG []byte

	//go:embed fonts/Inter.ttf
	FontInterTTF []byte

	//go:embed fonts/Manrope.ttf
	FontManropeTTF []byte

	//go:embed fonts/IBMPlexSans.ttf
	FontIBMPlexSansTTF []byte

	//go:embed flags/*.png
	FlagsFS embed.FS
)
