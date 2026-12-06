//go:build !windows

package uiapp

import "github.com/vivaui/viva/app"

func openURLSafe(raw string) error {
	return app.OpenURL(raw)
}

func openFolderSafe(dir string) error {
	return app.OpenPath(dir)
}
