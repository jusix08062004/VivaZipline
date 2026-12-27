package engine

import (
	"strconv"
	"strings"
	"sync"
	"time"
)

// UIHooks connects the background download engine to the native Viva desktop UI.
// All callbacks may be invoked from background goroutines and must be thread-safe.
type UIHooks struct {
	BringToFront   func()
	Notify         func(title, text string, warning bool)
	NotifyDone     func(name string)
	NotifyDoneFile func(name, fullPath string)
	SetTrayEnabled func(on bool)
	OnChange       func()
	OnCommand      func(cmd string)
	Quit           func()
}

var (
	uiHooksMu           sync.RWMutex
	uiHooks             UIHooks
	pendingBringToFront bool
)

// SetUIHooks installs the callbacks used by the engine to wake or notify the native UI.
func SetUIHooks(h UIHooks) {
	uiHooksMu.Lock()
	uiHooks = h
	replayBring := pendingBringToFront && h.BringToFront != nil
	if replayBring {
		pendingBringToFront = false
	}
	uiHooksMu.Unlock()
	if replayBring {
		go h.BringToFront()
	}
}

func currentHooks() UIHooks {
	uiHooksMu.RLock()
	h := uiHooks
	uiHooksMu.RUnlock()
	return h
}

func bringToFront() {
	uiHooksMu.Lock()
	fn := uiHooks.BringToFront
	if fn == nil {
		pendingBringToFront = true
	}
	uiHooksMu.Unlock()
	if fn != nil {
		fn()
	}
}

func trayNotify(title, text string, warning bool) {
	if h := currentHooks(); h.Notify != nil {
		h.Notify(title, text, warning)
	}
}

func trayDone(name string) {
	if h := currentHooks(); h.NotifyDone != nil {
		h.NotifyDone(name)
	}
}

func trayDoneFile(name, fullPath string) {
	h := currentHooks()
	if h.NotifyDoneFile != nil {
		h.NotifyDoneFile(name, fullPath)
		return
	}
	if h.NotifyDone != nil {
		h.NotifyDone(name)
	}
}

func traySetEnabled(on bool) {
	if h := currentHooks(); h.SetTrayEnabled != nil {
		h.SetTrayEnabled(on)
	}
}

func notifyUIChange() {
	if h := currentHooks(); h.OnChange != nil {
		h.OnChange()
	}
}

func requestUIQuit() bool {
	if h := currentHooks(); h.Quit != nil {
		h.Quit()
		return true
	}
	return false
}

func cachedExpiry(u string) time.Time {
	if u == "" {
		return time.Time{}
	}
	return linkExpiry(u)
}

// PhoneDevice preserves phone pairing entries in settings.json when phone control is omitted.
type PhoneDevice struct {
	ID      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	Key     string `json:"key,omitempty"`
	Pending bool   `json:"pending,omitempty"`
}

// PhoneSettings preserves existing Zipline settings.json compatibility when phone control is omitted.
type PhoneSettings struct {
	On      bool          `json:"on,omitempty"`
	Port    int           `json:"port,omitempty"`
	Allow   []string      `json:"allow,omitempty"`
	Devices []PhoneDevice `json:"devices,omitempty"`
}

// VersionLess compares dotted versions by number ("1.6.2" < "1.10"); missing parts count as 0.
func VersionLess(a, b string) bool { return versionLess(a, b) }

func versionLess(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(as), len(bs)); i++ {
		var x, y int
		if i < len(as) {
			x, _ = strconv.Atoi(strings.TrimSpace(as[i]))
		}
		if i < len(bs) {
			y, _ = strconv.Atoi(strings.TrimSpace(bs[i]))
		}
		if x != y {
			return x < y
		}
	}
	return false
}

const phonePort = 17891

func (m *Manager) applyPhone() {}
