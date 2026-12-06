//go:build android

package engine

import "fmt"

// runInstaller returns an explicit error on Android because APK updates are installed via the Android package manager.
var runInstaller = func(v UpdateView, artifactPath string, onStep func(string), quit func()) error {
	return fmt.Errorf("self-install not supported on android for %s", v.Kind)
}
