//go:build !windows

package ui

func suppressInitialWindowShow() func() {
	return func() {}
}
