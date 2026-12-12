//go:build windows

package uiapp

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/vivaui/viva/app"

	"vivazipline/assets"
)

const (
	windowsAppUserModelID = "dev.vivazipline.app"
	windowsAppDisplayName = "VivaZipline"
	windowsShortcutName   = "VivaZipline.lnk"
)

var (
	advapi32         = syscall.NewLazyDLL("advapi32.dll")
	regCreateKeyExW  = advapi32.NewProc("RegCreateKeyExW")
	regSetValueExW   = advapi32.NewProc("RegSetValueExW")
	regCloseKeyProc  = advapi32.NewProc("RegCloseKey")
	ole32            = syscall.NewLazyDLL("ole32.dll")
	coInitializeEx   = ole32.NewProc("CoInitializeEx")
	coUninitialize   = ole32.NewProc("CoUninitialize")
	coCreateInstance = ole32.NewProc("CoCreateInstance")
	combase          = syscall.NewLazyDLL("combase.dll")
	roInitialize     = combase.NewProc("RoInitialize")
	roUninitialize   = combase.NewProc("RoUninitialize")
	roActivateInst   = combase.NewProc("RoActivateInstance")
	roGetActFactory  = combase.NewProc("RoGetActivationFactory")
	winCreateString  = combase.NewProc("WindowsCreateString")
	winDeleteString  = combase.NewProc("WindowsDeleteString")
	winGetStrBuf     = combase.NewProc("WindowsGetStringRawBuffer")
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	iidIUnknown         = guid{0x00000000, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIAgileObject     = guid{0x94EA2B94, 0xE9CC, 0x49E0, [8]byte{0xC0, 0xFF, 0xEE, 0x64, 0xCA, 0x8F, 0x5B, 0x90}}
	clsidShellLink      = guid{0x00021401, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIShellLinkW      = guid{0x000214F9, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIPersistFile     = guid{0x0000010B, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIPropertyStore   = guid{0x886D8EEB, 0x8CF2, 0x4446, [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	fmtIDAppUserModel   = guid{0x9F4C2855, 0x9F79, 0x4B39, [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}
	iidIXmlDocumentIO   = guid{0x6CD0E74E, 0xEE65, 0x4489, [8]byte{0x9E, 0xBF, 0xCA, 0x43, 0xE8, 0x7B, 0xA6, 0x37}}
	iidIToastNotifFact  = guid{0x04124B20, 0x82C6, 0x4229, [8]byte{0xB1, 0x09, 0xFD, 0x9E, 0xD4, 0x66, 0x2B, 0x53}}
	iidIToastNotif      = guid{0x997E2675, 0x059E, 0x4E60, [8]byte{0x8B, 0x06, 0x17, 0x60, 0x91, 0x7C, 0x8B, 0x80}}
	iidIToastMgrStatics = guid{0x50AC103F, 0xD235, 0x4598, [8]byte{0xBB, 0xEF, 0x98, 0xFE, 0x4D, 0x1A, 0x3A, 0xD4}}
	iidIToastNotifier   = guid{0x75927B93, 0x03F3, 0x41EC, [8]byte{0x91, 0xD3, 0x6E, 0x5B, 0xAC, 0x1B, 0x38, 0xE7}}
	iidToastActHandler  = guid{0x61C2402F, 0x0ED0, 0x5A18, [8]byte{0xAB, 0x69, 0x59, 0xF4, 0xAA, 0x99, 0x2A, 0x57}}
	iidToastActArgs     = guid{0xE3BF92F3, 0xC197, 0x436F, [8]byte{0x82, 0x65, 0x06, 0x25, 0x82, 0x4F, 0x8D, 0xAC}}
)

type propertyKey struct {
	FmtID guid
	PID   uint32
}

type propVariant struct {
	VT   uint16
	Res1 uint16
	Res2 uint16
	Res3 uint16
	Val  uintptr
	Val2 uintptr
}

var (
	toastInitOnce    sync.Once
	toastDonePNGPath string
)

func initPlatformNotifications() {
	toastInitOnce.Do(func() {
		cacheRoot, err := os.UserCacheDir()
		if err != nil || cacheRoot == "" {
			cacheRoot = os.TempDir()
		}
		appPNG, appICO, donePNG, err := ensureToastAssets(filepath.Join(cacheRoot, "VivaZipline"))
		if err != nil {
			return
		}
		toastDonePNGPath = donePNG

		// Skip polluting HKCU / Start Menu when running under go test.
		exePath, err := os.Executable()
		if err != nil || isTestExecutable(exePath) {
			return
		}
		_ = registerWindowsAUMIDRegistry(windowsAppUserModelID, windowsAppDisplayName, appPNG)
		if appData := os.Getenv("APPDATA"); appData != "" {
			lnkPath := filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", windowsShortcutName)
			_ = ensureWindowsStartMenuShortcut(lnkPath, exePath, appICO, windowsAppUserModelID, "VivaZipline Download Manager")
		}
	})
}

func isTestExecutable(exePath string) bool {
	low := strings.ToLower(filepath.Base(exePath))
	return strings.HasSuffix(low, ".test.exe") || strings.Contains(strings.ToLower(exePath), `\go-build`)
}

func ensureToastAssets(baseDir string) (appPNG, appICO, donePNG string, err error) {
	toastDir := filepath.Join(baseDir, "toast")
	if err := os.MkdirAll(toastDir, 0o755); err != nil {
		return "", "", "", err
	}
	appPNG = filepath.Join(toastDir, "app_icon_v3.png")
	appICO = filepath.Join(toastDir, "app_icon_v3.ico")
	donePNG = filepath.Join(toastDir, "done_icon_v3.png")
	if err := writeIfChanged(appPNG, toastAppIconPNG()); err != nil {
		return "", "", "", err
	}
	if err := writeIfChanged(appICO, assets.AppIconLightICO); err != nil {
		return "", "", "", err
	}
	if err := writeIfChanged(donePNG, toastDoneIconPNG()); err != nil {
		return "", "", "", err
	}
	return appPNG, appICO, donePNG, nil
}

func writeIfChanged(path string, data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("empty asset for %s", path)
	}
	if cur, err := os.ReadFile(path); err == nil && len(cur) == len(data) {
		same := true
		for i := range cur {
			if cur[i] != data[i] {
				same = false
				break
			}
		}
		if same {
			return nil
		}
	}
	return os.WriteFile(path, data, 0o644)
}

func sendPlatformNotification(a *app.Application, m *Model, title, body, fullPath string, showActions bool) {
	initPlatformNotifications()
	t := m.T()
	openLbl := t.CtxOpenFile
	revealLbl := t.CtxReveal

	onActivate := func(action string) {
		openOrRevealCompletedDownload(fullPath, action, func() {
			m.Post(func() {
				if m.MainWindow != nil {
					m.MainWindow.Show()
				}
			})
		})
	}

	// Prefer modern Windows Toast notification with app branding + custom Done icon + click actions.
	if toastDonePNGPath != "" {
		xmlStr := buildToastXML(title, body, toastDonePNGPath, openLbl, revealLbl, showActions && fullPath != "")
		if err := showWindowsWinRTToast(windowsAppUserModelID, xmlStr, onActivate); err == nil {
			return
		}
	}

	// Fallback to Viva's interactive shell notification if WinRT is unavailable.
	if a != nil {
		_, _ = a.ShowNotification(app.Notification{Title: title, Body: body}, app.NotificationEvents{
			OnActivate: func() {
				onActivate("open")
			},
		})
		return
	}
	_ = app.SendNotification(app.Notification{Title: title, Body: body})
}

func sendUpdateNotification(a *app.Application, m *Model, title, body string) {
	initPlatformNotifications()
	t := m.T()
	onActivate := func(_ string) {
		m.Post(func() {
			if m.MainWindow != nil {
				m.MainWindow.Show()
			}
			m.BeginUpdateInModal()
		})
	}
	if toastDonePNGPath != "" {
		xmlStr := buildUpdateToastXML(title, body, toastDonePNGPath, t.UpdateNow)
		if err := showWindowsWinRTToast(windowsAppUserModelID, xmlStr, onActivate); err == nil {
			return
		}
	}
	if a != nil {
		_, _ = a.ShowNotification(app.Notification{Title: title, Body: body}, app.NotificationEvents{
			OnActivate: func() {
				onActivate("update")
			},
		})
	}
}

func registerWindowsAUMIDRegistry(aumid, displayName, iconPNGPath string) error {
	const hkeyCurrentUser = uintptr(0x80000001)
	const keySetValue = 0x0002
	const regSZ = 1
	const regDword = 4

	var key uintptr
	subKey, err := syscall.UTF16PtrFromString(`Software\Classes\AppUserModelId\` + aumid)
	if err != nil {
		return err
	}
	ret, _, _ := regCreateKeyExW.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(subKey)), 0, 0, 0, keySetValue, 0, uintptr(unsafe.Pointer(&key)), 0)
	if ret != 0 {
		return fmt.Errorf("RegCreateKeyExW AppUserModelId failed: %d", ret)
	}
	setRegString(key, "DisplayName", displayName, regSZ)
	setRegString(key, "IconUri", iconPNGPath, regSZ)
	setRegString(key, "IconBackgroundColor", "00000000", regSZ)
	regCloseKeyProc.Call(key)

	var sKey uintptr
	settingsPath, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Notifications\Settings\` + aumid)
	ret, _, _ = regCreateKeyExW.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(settingsPath)), 0, 0, 0, keySetValue, 0, uintptr(unsafe.Pointer(&sKey)), 0)
	if ret == 0 {
		setRegDword(sKey, "ShowInActionCenter", 1, regDword)
		setRegDword(sKey, "Enabled", 1, regDword)
		regCloseKeyProc.Call(sKey)
	}
	return nil
}

func setRegString(key uintptr, name, value string, regType uintptr) {
	nPtr, _ := syscall.UTF16PtrFromString(name)
	u16 := utf16.Encode([]rune(value + "\x00"))
	regSetValueExW.Call(key, uintptr(unsafe.Pointer(nPtr)), 0, regType, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)*2))
}

func setRegDword(key uintptr, name string, value uint32, regType uintptr) {
	nPtr, _ := syscall.UTF16PtrFromString(name)
	v := value
	regSetValueExW.Call(key, uintptr(unsafe.Pointer(nPtr)), 0, regType, uintptr(unsafe.Pointer(&v)), 4)
}

func ensureWindowsStartMenuShortcut(lnkPath, exePath, icoPath, aumid, desc string) error {
	if err := os.MkdirAll(filepath.Dir(lnkPath), 0o755); err != nil {
		return err
	}
	var initErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hr, _, _ := coInitializeEx.Call(0, 0x2) // COINIT_APARTMENTTHREADED
		if hr == 0 || hr == 1 {
			defer coUninitialize.Call()
		}

		var sl unsafe.Pointer
		r, _, _ := coCreateInstance.Call(
			uintptr(unsafe.Pointer(&clsidShellLink)),
			0,
			1, // CLSCTX_INPROC_SERVER
			uintptr(unsafe.Pointer(&iidIShellLinkW)),
			uintptr(unsafe.Pointer(&sl)),
		)
		if int32(r) < 0 || sl == nil {
			initErr = fmt.Errorf("CoCreateInstance IShellLinkW failed: 0x%x", uint32(r))
			return
		}
		defer comRelease(sl)

		pExe, _ := syscall.UTF16PtrFromString(exePath)
		pDir, _ := syscall.UTF16PtrFromString(filepath.Dir(exePath))
		pDesc, _ := syscall.UTF16PtrFromString(desc)
		pIco, _ := syscall.UTF16PtrFromString(icoPath)
		pLnk, _ := syscall.UTF16PtrFromString(lnkPath)
		pAUMID, _ := syscall.UTF16PtrFromString(aumid)

		_, _, _ = syscall.SyscallN(vtableSlot(sl, 20), uintptr(sl), uintptr(unsafe.Pointer(pExe)))    // SetPath
		_, _, _ = syscall.SyscallN(vtableSlot(sl, 9), uintptr(sl), uintptr(unsafe.Pointer(pDir)))     // SetWorkingDirectory
		_, _, _ = syscall.SyscallN(vtableSlot(sl, 7), uintptr(sl), uintptr(unsafe.Pointer(pDesc)))    // SetDescription
		_, _, _ = syscall.SyscallN(vtableSlot(sl, 17), uintptr(sl), uintptr(unsafe.Pointer(pIco)), 0) // SetIconLocation

		var ps unsafe.Pointer
		if qr := comQueryInterface(sl, &iidIPropertyStore, &ps); qr < 0 || ps == nil {
			initErr = fmt.Errorf("QueryInterface IPropertyStore failed: 0x%x", uint32(qr))
			return
		}
		defer comRelease(ps)

		pk := propertyKey{FmtID: fmtIDAppUserModel, PID: 5}
		pv := propVariant{VT: 31, Val: uintptr(unsafe.Pointer(pAUMID))} // VT_LPWSTR
		if sv, _, _ := syscall.SyscallN(vtableSlot(ps, 6), uintptr(ps), uintptr(unsafe.Pointer(&pk)), uintptr(unsafe.Pointer(&pv))); int32(sv) < 0 {
			initErr = fmt.Errorf("IPropertyStore.SetValue failed: 0x%x", uint32(sv))
			return
		}
		_, _, _ = syscall.SyscallN(vtableSlot(ps, 7), uintptr(ps)) // Commit

		var pf unsafe.Pointer
		if qr := comQueryInterface(sl, &iidIPersistFile, &pf); qr < 0 || pf == nil {
			initErr = fmt.Errorf("QueryInterface IPersistFile failed: 0x%x", uint32(qr))
			return
		}
		defer comRelease(pf)

		if sv, _, _ := syscall.SyscallN(vtableSlot(pf, 6), uintptr(pf), uintptr(unsafe.Pointer(pLnk)), 1); int32(sv) < 0 {
			initErr = fmt.Errorf("IPersistFile.Save failed: 0x%x", uint32(sv))
			return
		}
	}()
	<-done
	return initErr
}

func showWindowsWinRTToast(aumid, xmlStr string, onActivate func(action string)) error {
	if roInitialize.Find() != nil {
		return fmt.Errorf("winrt not available")
	}
	errCh := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hr, _, _ := roInitialize.Call(1) // RO_INIT_MULTITHREADED
		if hr == 0 || hr == 1 {
			defer roUninitialize.Call()
		}

		// 1. Instantiate Windows.Data.Xml.Dom.XmlDocument and load XML payload.
		hXmlClass, err := makeHString("Windows.Data.Xml.Dom.XmlDocument")
		if err != nil {
			errCh <- err
			return
		}
		defer deleteHString(hXmlClass)

		var xmlDoc unsafe.Pointer
		r, _, _ := roActivateInst.Call(hXmlClass, uintptr(unsafe.Pointer(&xmlDoc)))
		if int32(r) < 0 || xmlDoc == nil {
			errCh <- fmt.Errorf("RoActivateInstance XmlDocument failed: 0x%x", uint32(r))
			return
		}
		defer comRelease(xmlDoc)

		var xmlDocIO unsafe.Pointer
		if qr := comQueryInterface(xmlDoc, &iidIXmlDocumentIO, &xmlDocIO); qr < 0 || xmlDocIO == nil {
			errCh <- fmt.Errorf("QueryInterface IXmlDocumentIO failed: 0x%x", uint32(qr))
			return
		}
		defer comRelease(xmlDocIO)

		hXmlPayload, err := makeHString(xmlStr)
		if err != nil {
			errCh <- err
			return
		}
		defer deleteHString(hXmlPayload)

		if lr, _, _ := syscall.SyscallN(vtableSlot(xmlDocIO, 6), uintptr(xmlDocIO), hXmlPayload); int32(lr) < 0 {
			errCh <- fmt.Errorf("XmlDocument.LoadXml failed: 0x%x", uint32(lr))
			return
		}

		// 2. Create ToastNotification from XmlDocument.
		hToastClass, err := makeHString("Windows.UI.Notifications.ToastNotification")
		if err != nil {
			errCh <- err
			return
		}
		defer deleteHString(hToastClass)

		var toastFactory unsafe.Pointer
		r, _, _ = roGetActFactory.Call(hToastClass, uintptr(unsafe.Pointer(&iidIToastNotifFact)), uintptr(unsafe.Pointer(&toastFactory)))
		if int32(r) < 0 || toastFactory == nil {
			errCh <- fmt.Errorf("RoGetActivationFactory ToastNotification failed: 0x%x", uint32(r))
			return
		}
		defer comRelease(toastFactory)

		var toast unsafe.Pointer
		if cr, _, _ := syscall.SyscallN(vtableSlot(toastFactory, 6), uintptr(toastFactory), uintptr(xmlDoc), uintptr(unsafe.Pointer(&toast))); int32(cr) < 0 || toast == nil {
			errCh <- fmt.Errorf("CreateToastNotification failed: 0x%x", uint32(cr))
			return
		}
		defer comRelease(toast)

		// 3. Register click handler (TypedEventHandler<ToastNotification, IInspectable>).
		if onActivate != nil {
			handlerPtr := registerToastHandler(onActivate)
			var token int64
			ar, _, _ := syscall.SyscallN(vtableSlot(toast, 11), uintptr(toast), handlerPtr, uintptr(unsafe.Pointer(&token)))
			if int32(ar) < 0 {
				unregisterToastHandler(handlerPtr)
			}
		}

		// 4. Obtain ToastNotifier for our AppUserModelID and show the toast.
		hMgrClass, err := makeHString("Windows.UI.Notifications.ToastNotificationManager")
		if err != nil {
			errCh <- err
			return
		}
		defer deleteHString(hMgrClass)

		var toastMgr unsafe.Pointer
		r, _, _ = roGetActFactory.Call(hMgrClass, uintptr(unsafe.Pointer(&iidIToastMgrStatics)), uintptr(unsafe.Pointer(&toastMgr)))
		if int32(r) < 0 || toastMgr == nil {
			errCh <- fmt.Errorf("RoGetActivationFactory ToastNotificationManager failed: 0x%x", uint32(r))
			return
		}
		defer comRelease(toastMgr)

		hAppID, err := makeHString(aumid)
		if err != nil {
			errCh <- err
			return
		}
		defer deleteHString(hAppID)

		var notifier unsafe.Pointer
		if nr, _, _ := syscall.SyscallN(vtableSlot(toastMgr, 7), uintptr(toastMgr), hAppID, uintptr(unsafe.Pointer(&notifier))); int32(nr) < 0 || notifier == nil {
			errCh <- fmt.Errorf("CreateToastNotifierWithId failed: 0x%x", uint32(nr))
			return
		}
		defer comRelease(notifier)

		if sr, _, _ := syscall.SyscallN(vtableSlot(notifier, 6), uintptr(notifier), uintptr(toast)); int32(sr) < 0 {
			errCh <- fmt.Errorf("ToastNotifier.Show failed: 0x%x", uint32(sr))
			return
		}
		errCh <- nil
	}()
	return <-errCh
}

type comToastHandler struct {
	vtbl   *[4]uintptr
	refs   atomic.Int32
	pinner runtime.Pinner
	action func(string)
}

var (
	toastHandlerVtbl = [4]uintptr{
		syscall.NewCallback(toastHandlerQI),
		syscall.NewCallback(toastHandlerAddRef),
		syscall.NewCallback(toastHandlerRelease),
		syscall.NewCallback(toastHandlerInvoke),
	}
	toastHandlersMu sync.Mutex
	toastHandlers   = map[uintptr]*comToastHandler{}
	toastOrder      []uintptr
)

func registerToastHandler(fn func(string)) uintptr {
	h := &comToastHandler{vtbl: &toastHandlerVtbl, action: fn}
	h.refs.Store(1)
	h.pinner.Pin(h)
	h.pinner.Pin(h.vtbl)
	ptr := uintptr(unsafe.Pointer(h))

	toastHandlersMu.Lock()
	toastHandlers[ptr] = h
	toastOrder = append(toastOrder, ptr)
	for len(toastOrder) > 64 {
		old := toastOrder[0]
		toastOrder = toastOrder[1:]
		if prev := toastHandlers[old]; prev != nil {
			prev.pinner.Unpin()
			delete(toastHandlers, old)
		}
	}
	toastHandlersMu.Unlock()
	return ptr
}

func unregisterToastHandler(ptr uintptr) {
	toastHandlersMu.Lock()
	if h := toastHandlers[ptr]; h != nil {
		h.pinner.Unpin()
		delete(toastHandlers, ptr)
	}
	toastHandlersMu.Unlock()
}

func lookupToastHandler(ptr uintptr) *comToastHandler {
	toastHandlersMu.Lock()
	h := toastHandlers[ptr]
	toastHandlersMu.Unlock()
	return h
}

func toastHandlerQI(this, riid, ppv uintptr) uintptr {
	if ppv == 0 {
		return 0x80004003 // E_POINTER
	}
	g := **(**guid)(unsafe.Pointer(&riid))
	outPtr := *(**uintptr)(unsafe.Pointer(&ppv))
	if g == iidIUnknown || g == iidIAgileObject || g == iidToastActHandler {
		*outPtr = this
		toastHandlerAddRef(this)
		return 0 // S_OK
	}
	*outPtr = 0
	return 0x80004002 // E_NOINTERFACE
}

func toastHandlerAddRef(this uintptr) uintptr {
	if h := lookupToastHandler(this); h != nil {
		return uintptr(h.refs.Add(1))
	}
	return 1
}

func toastHandlerRelease(this uintptr) uintptr {
	h := lookupToastHandler(this)
	if h == nil {
		return 0
	}
	n := h.refs.Add(-1)
	if n <= 0 {
		unregisterToastHandler(this)
		return 0
	}
	return uintptr(n)
}

func toastHandlerInvoke(this, sender, args uintptr) uintptr {
	h := lookupToastHandler(this)
	if h == nil || h.action == nil {
		return 0
	}
	argStr := "open"
	if args != 0 {
		argsPtr := *(*unsafe.Pointer)(unsafe.Pointer(&args))
		var actArgs unsafe.Pointer
		if qr := comQueryInterface(argsPtr, &iidToastActArgs, &actArgs); qr >= 0 && actArgs != nil {
			var hArg uintptr
			if gr, _, _ := syscall.SyscallN(vtableSlot(actArgs, 6), uintptr(actArgs), uintptr(unsafe.Pointer(&hArg))); int32(gr) >= 0 && hArg != 0 {
				if parsed := readHString(hArg); parsed != "" {
					argStr = parsed
				}
				deleteHString(hArg)
			}
			comRelease(actArgs)
		}
	}
	fn := h.action
	go fn(argStr)
	return 0
}

func makeHString(s string) (uintptr, error) {
	u16 := utf16.Encode([]rune(s))
	var ptr *uint16
	if len(u16) > 0 {
		ptr = &u16[0]
	}
	var hs uintptr
	r, _, _ := winCreateString.Call(uintptr(unsafe.Pointer(ptr)), uintptr(len(u16)), uintptr(unsafe.Pointer(&hs)))
	if int32(r) < 0 {
		return 0, fmt.Errorf("WindowsCreateString failed: 0x%x", uint32(r))
	}
	return hs, nil
}

func deleteHString(hs uintptr) {
	if hs != 0 {
		winDeleteString.Call(hs)
	}
}

func readHString(hs uintptr) string {
	if hs == 0 {
		return ""
	}
	var length uint32
	buf, _, _ := winGetStrBuf.Call(hs, uintptr(unsafe.Pointer(&length)))
	if buf == 0 || length == 0 {
		return ""
	}
	arr := *(**[1 << 20]uint16)(unsafe.Pointer(&buf))
	return string(utf16.Decode(arr[:length:length]))
}

func vtableSlot(obj unsafe.Pointer, slot int) uintptr {
	vtbl := *(**[64]uintptr)(obj)
	return vtbl[slot]
}

func comQueryInterface(obj unsafe.Pointer, iid *guid, out *unsafe.Pointer) int32 {
	r, _, _ := syscall.SyscallN(vtableSlot(obj, 0), uintptr(obj), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(out)))
	return int32(r)
}

func comRelease(obj unsafe.Pointer) {
	if obj != nil {
		_, _, _ = syscall.SyscallN(vtableSlot(obj, 2), uintptr(obj))
	}
}
