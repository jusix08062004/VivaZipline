//go:build !windows

package bridge

// UnregisterCopy is a no-op on non-Windows platforms.
func UnregisterCopy() {}
