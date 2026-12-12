//go:build windows

package uiapp

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestSuppressInitialWindowShowKeepsWindowInvisible(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	procCreateWindowExW := user32Startup.NewProc("CreateWindowExW")
	procDestroyWindow := user32Startup.NewProc("DestroyWindow")
	procShowWindow := user32Startup.NewProc("ShowWindow")
	procIsWindowVisible := user32Startup.NewProc("IsWindowVisible")

	cls, _ := syscall.UTF16PtrFromString("STATIC")
	title, _ := syscall.UTF16PtrFromString("VivaZiplineSilentStartupTest")
	const wsOverlappedWindow = 0x00CF0000

	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(title)),
		wsOverlappedWindow,
		0, 0, 200, 120,
		0, 0, 0, 0,
	)
	if hwnd == 0 {
		t.Fatalf("CreateWindowExW failed: %v", err)
	}
	defer procDestroyWindow.Call(hwnd)

	release := suppressInitialWindowShow()
	procShowWindow.Call(hwnd, 1) // SW_SHOWNORMAL
	vis, _, _ := procIsWindowVisible.Call(hwnd)
	release()

	if vis != 0 {
		t.Fatalf("expected window to remain hidden during startup guard, got IsWindowVisible=%d", vis)
	}

	// After releasing the hook, a normal ShowWindow (like clicking the tray icon) makes it visible.
	procShowWindow.Call(hwnd, 5) // SW_SHOW
	visAfter, _, _ := procIsWindowVisible.Call(hwnd)
	if visAfter == 0 {
		t.Fatalf("expected window to become visible after releasing startup guard")
	}
}
