package assets

import _ "embed"

// Embedded rasterized application icons and UI logo generated from
// app_icon_light.svg, app_icon_dark.svg, and ui_logo.svg.
var (
	//go:embed app_icon_light.png
	AppIconLightPNG []byte

	//go:embed app_icon_light.ico
	AppIconLightICO []byte

	//go:embed app_icon_dark.png
	AppIconDarkPNG []byte

	//go:embed ui_logo.png
	UILogoPNG []byte
)
