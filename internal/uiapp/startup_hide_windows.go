//go:build windows

package uiapp

import (
	"syscall"
	"unsafe"
)

const (
	whCBT              = 5
	whCallWndProcRet   = 12
	hcbtActivate       = 5
	wmShowWindowMsg    = 0x0018
	wmWindowPosChanged = 0x0047
	swHide             = 0
	swpShowWindow      = 0x0040
)

var (
	user32Startup           = syscall.NewLazyDLL("user32.dll")
	kernel32Startup         = syscall.NewLazyDLL("kernel32.dll")
	procGetCurrentThreadID  = kernel32Startup.NewProc("GetCurrentThreadId")
	procRtlMoveMemory       = kernel32Startup.NewProc("RtlMoveMemory")
	procShowWindow          = user32Startup.NewProc("ShowWindow")
	procSetWindowsHookExW   = user32Startup.NewProc("SetWindowsHookExW")
	procCallNextHookEx      = user32Startup.NewProc("CallNextHookEx")
	procUnhookWindowsHookEx = user32Startup.NewProc("UnhookWindowsHookEx")
)

type cwpRetStruct struct {
	LResult uintptr
	LParam  uintptr
	WParam  uintptr
	Message uint32
	Hwnd    uintptr
}

type win32WindowPos struct {
	Hwnd            uintptr
	HwndInsertAfter uintptr
	X               int32
	Y               int32
	Cx              int32
	Cy              int32
	Flags           uint32
}

// suppressInitialWindowShow prevents Windows from flashing WS_VISIBLE or activating
// the window during Viva's synchronous OpenWindow call when launching silently (--nowindow).
// It installs thread-local hooks for the current UI thread only and must be released
// by calling the returned cleanup function right after win.Hide().
func suppressInitialWindowShow() func() {
	tid, _, _ := procGetCurrentThreadID.Call()
	if tid == 0 {
		return func() {}
	}
	var hookCBT uintptr
	var hookRet uintptr
	var guardActive bool

	cbCBT := syscall.NewCallback(func(code int32, wParam uintptr, lParam uintptr) uintptr {
		if code == hcbtActivate {
			return 1
		}
		ret, _, _ := procCallNextHookEx.Call(hookCBT, uintptr(code), wParam, lParam)
		return ret
	})
	hookCBT, _, _ = procSetWindowsHookExW.Call(whCBT, cbCBT, 0, tid)

	cbRet := syscall.NewCallback(func(code int32, wParam uintptr, lParam uintptr) uintptr {
		if code >= 0 && lParam != 0 && !guardActive {
			var cwpr cwpRetStruct
			procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&cwpr)), lParam, unsafe.Sizeof(cwpr))
			hideNeeded := false
			if cwpr.Message == wmWindowPosChanged && cwpr.LParam != 0 {
				var wp win32WindowPos
				procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&wp)), cwpr.LParam, unsafe.Sizeof(wp))
				hideNeeded = wp.Flags&swpShowWindow != 0
			} else if cwpr.Message == wmShowWindowMsg && cwpr.WParam == 1 {
				hideNeeded = true
			}
			if hideNeeded && cwpr.Hwnd != 0 {
				guardActive = true
				procShowWindow.Call(cwpr.Hwnd, swHide)
				guardActive = false
			}
		}
		ret, _, _ := procCallNextHookEx.Call(hookRet, uintptr(code), wParam, lParam)
		return ret
	})
	hookRet, _, _ = procSetWindowsHookExW.Call(whCallWndProcRet, cbRet, 0, tid)

	return func() {
		if hookRet != 0 {
			procUnhookWindowsHookEx.Call(hookRet)
		}
		if hookCBT != 0 {
			procUnhookWindowsHookEx.Call(hookCBT)
		}
	}
}
