//go:build !windows

package uiapp

func suppressInitialWindowShow() func() {
	return func() {}
}
