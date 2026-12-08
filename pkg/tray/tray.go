package tray

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/internetson/ToothTray-go/pkg/autostart"
	"github.com/internetson/ToothTray-go/pkg/bluetooth"
	"github.com/internetson/ToothTray-go/pkg/config"
	"github.com/internetson/ToothTray-go/pkg/update"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procGetModuleHandle       = kernel32.NewProc("GetModuleHandleW")
	procRegisterClassEx       = user32.NewProc("RegisterClassExW")
	procCreateWindowEx        = user32.NewProc("CreateWindowExW")
	procDefWindowProc         = user32.NewProc("DefWindowProcW")
	procDestroyWindow         = user32.NewProc("DestroyWindow")
	procPostQuitMessage       = user32.NewProc("PostQuitMessage")
	procGetMessage            = user32.NewProc("GetMessageW")
	procTranslateMessage      = user32.NewProc("TranslateMessage")
	procDispatchMessage       = user32.NewProc("DispatchMessageW")
	procPostMessage           = user32.NewProc("PostMessageW")
	procLoadIcon              = user32.NewProc("LoadIconW")
	procLoadImage             = user32.NewProc("LoadImageW")
	procCreatePopupMenu       = user32.NewProc("CreatePopupMenu")
	procAppendMenu            = user32.NewProc("AppendMenuW")
	procDestroyMenu           = user32.NewProc("DestroyMenu")
	procTrackPopupMenuEx      = user32.NewProc("TrackPopupMenuEx")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop      = user32.NewProc("BringWindowToTop")
	procGetCursorPos          = user32.NewProc("GetCursorPos")
	procRegisterWindowMessage = user32.NewProc("RegisterWindowMessageW")

	procShell_NotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	procShellExecute     = shell32.NewProc("ShellExecuteW")

	procMessageBox = user32.NewProc("MessageBoxW")
)

const (
	WM_NULL           = 0x0000
	WM_DESTROY        = 0x0002
	WM_COMMAND        = 0x0111
	WM_USER           = 0x0400
	WM_TRAYICON       = WM_USER + 1
	WM_LBUTTONUP      = 0x0202
	WM_RBUTTONUP      = 0x0205
	WM_CONTEXTMENU    = 0x007B
	WM_POWERBROADCAST = 0x0218
	WM_DEVICECHANGE   = 0x0219

	PBT_APMSUSPEND         = 0x0004
	PBT_APMRESUMESUSPEND   = 0x0007
	PBT_APMRESUMEAUTOMATIC = 0x0012

	NIN_SELECT    = 0x0400
	NIN_KEYSELECT = 0x0401

	NIM_ADD              = 0x00000000
	NIM_MODIFY           = 0x00000001
	NIM_DELETE           = 0x00000002
	NIM_SETVERSION       = 0x00000004
	NOTIFYICON_VERSION_4 = 4

	NIF_MESSAGE = 0x00000001
	NIF_ICON    = 0x00000002
	NIF_TIP     = 0x00000004

	MF_STRING    = 0x00000000
	MF_CHECKED   = 0x00000008
	MF_UNCHECKED = 0x00000000
	MF_GRAYED    = 0x00000001
	MF_DISABLED  = 0x00000002
	MF_SEPARATOR = 0x00000800
	MF_POPUP     = 0x00000010

	TPM_RIGHTBUTTON = 0x0002
	TPM_RETURNCMD   = 0x0100

	MB_OK              = 0x00000000
	MB_ICONINFORMATION = 0x00000040

	IMAGE_ICON      = 1
	LR_LOADFROMFILE = 0x00000010
	LR_DEFAULTSIZE  = 0x00000040
	IDI_APPLICATION = 32512

	ID_DEVICE_BASE   = 1000
	ID_REFRESH       = 2001
	ID_SETTINGS      = 2002
	ID_AUTOSTART     = 2003
	ID_EXIT          = 2004
	ID_CUSTOM_UI     = 2005
	ID_CHECK_UPDATES = 2006
	ID_UPDATE_TOGGLE = 2007
	ID_LANG_RU       = 2008
	ID_LANG_EN       = 2009
	ID_ABOUT         = 2010
)

type POINT struct {
	X, Y int32
}

type MSG struct {
	HWnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     windows.Handle
	HIcon         windows.Handle
	HCursor       windows.Handle
	HbrBackground windows.Handle
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       windows.Handle
}

type NOTIFYICONDATAW struct {
	CbSize            uint32
	_                 uint32
	HWnd              windows.Handle
	UID               uint32
	UFlags            uint32
	UCallbackMessage  uint32
	_                 uint32
	HIcon             windows.Handle
	SzTip             [128]uint16
	DwState           uint32
	DwStateMask       uint32
	SzInfo            [256]uint16
	UTimeoutOrVersion uint32
	SzInfoTitle       [64]uint16
	DwInfoFlags       uint32
	GuidItem          windows.GUID
	HBalloonIcon      windows.Handle
}

type App struct {
	hWnd              windows.Handle
	hInstance         windows.Handle
	hIcon             windows.Handle
	btManager         *bluetooth.Manager
	cfg               *config.Config
	customWindow      *CustomWindow
	version           string
	updateClient      *update.Client
	updateMu          sync.Mutex
	update            updateState
	msgTaskbarCreated uint32
	lastMenuTime      time.Time
}

var globalApp *App

func NewApp(version string) *App {
	return &App{
		version:      version,
		btManager:    bluetooth.NewManager(),
		cfg:          config.Load(),
		updateClient: update.NewClient(),
	}
}

func (a *App) Run() error {
	// Lock the main UI goroutine to the current OS thread permanently.
	// This prevents the Go runtime scheduler from migrating this goroutine
	// across OS threads, preserving window message queue affinity across
	// sleep, wake, and garbage collection events.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// Opt into per-monitor DPI awareness before any window is created,
	// so the custom window stays crisp on high-DPI displays.
	enableDPIAwareness()

	// Initialize COM for the UI thread
	windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED)
	defer windows.CoUninitialize()

	globalApp = a

	hInst, _, _ := procGetModuleHandle.Call(0)
	a.hInstance = windows.Handle(hInst)

	// Register TaskbarCreated message to recreate tray icon if Explorer restarts
	taskbarStr := windows.StringToUTF16Ptr("TaskbarCreated")
	msgID, _, _ := procRegisterWindowMessage.Call(uintptr(unsafe.Pointer(taskbarStr)))
	a.msgTaskbarCreated = uint32(msgID)

	// Load Icon
	a.hIcon = a.loadAppIcon()

	className := windows.StringToUTF16Ptr("ToothTrayGoHiddenWindowClass")
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(wndProc),
		HInstance:     a.hInstance,
		HIcon:         a.hIcon,
		LpszClassName: className,
	}

	atom, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return fmt.Errorf("RegisterClassEx failed: %v", err)
	}

	hwnd, _, err := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("ToothTray-go"))),
		0,
		0, 0, 0, 0,
		0,
		0,
		uintptr(a.hInstance),
		0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx failed: %v", err)
	}
	a.hWnd = windows.Handle(hwnd)

	// Add Tray Icon
	if err := a.addTrayIcon(); err != nil {
		return err
	}
	defer a.removeTrayIcon()

	// Create the custom dark window (hidden until requested). If it cannot
	// be created, the app keeps working with the native popup menu.
	if cw, err := newCustomWindow(a); err == nil {
		a.customWindow = cw
	}

	// Schedule periodic update checks and run the first one now.
	procSetTimer.Call(
		uintptr(a.hWnd),
		ID_UPDATE_TIMER,
		uintptr(updateCheckInterval.Milliseconds()),
		0,
	)
	if a.cfg.IsUpdateCheckEnabled() {
		a.checkForUpdatesAsync()
	}

	// Pre-populate device cache in background immediately
	go func() {
		_, _ = a.btManager.ScanDevices()
	}()

	// Windows Message Loop
	var msg MSG
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if r == 0 || r == ^uintptr(0) {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}

	return nil
}

func (a *App) loadAppIcon() windows.Handle {
	// 1. Try loading embedded resource icon (from rsrc.syso, resource ID 1)
	hIcon, _, _ := procLoadIcon.Call(uintptr(a.hInstance), 1)
	if hIcon != 0 {
		return windows.Handle(hIcon)
	}

	// 2. Try loading ToothTray.ico from executable's directory or current directory
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		icoFile := filepath.Join(exeDir, "ToothTray.ico")
		if _, err := os.Stat(icoFile); err == nil {
			h, _, _ := procLoadImage.Call(
				0,
				uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(icoFile))),
				IMAGE_ICON,
				0, 0,
				LR_LOADFROMFILE|LR_DEFAULTSIZE,
			)
			if h != 0 {
				return windows.Handle(h)
			}
		}
	}

	if _, err := os.Stat("ToothTray.ico"); err == nil {
		h, _, _ := procLoadImage.Call(
			0,
			uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("ToothTray.ico"))),
			IMAGE_ICON,
			0, 0,
			LR_LOADFROMFILE|LR_DEFAULTSIZE,
		)
		if h != 0 {
			return windows.Handle(h)
		}
	}

	// 3. Fallback to standard application icon
	h, _, _ := procLoadIcon.Call(0, uintptr(IDI_APPLICATION))
	return windows.Handle(h)
}

func (a *App) addTrayIcon() error {
	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = a.hWnd
	nid.UID = 1
	nid.UFlags = NIF_ICON | NIF_MESSAGE | NIF_TIP
	nid.UCallbackMessage = WM_TRAYICON
	nid.HIcon = a.hIcon
	copy(nid.SzTip[:], windows.StringToUTF16("ToothTray-go (Bluetooth)"))

	ret, _, _ := procShell_NotifyIcon.Call(NIM_ADD, uintptr(unsafe.Pointer(&nid)))
	if ret == 0 {
		// If adding failed (e.g. icon already registered or re-adding), modify it
		procShell_NotifyIcon.Call(NIM_MODIFY, uintptr(unsafe.Pointer(&nid)))
	}

	// Set NOTIFYICON_VERSION_4 behavior for modern Windows
	var nidVer NOTIFYICONDATAW
	nidVer.CbSize = uint32(unsafe.Sizeof(nidVer))
	nidVer.HWnd = a.hWnd
	nidVer.UID = 1
	nidVer.UTimeoutOrVersion = NOTIFYICON_VERSION_4
	procShell_NotifyIcon.Call(NIM_SETVERSION, uintptr(unsafe.Pointer(&nidVer)))

	return nil
}

func (a *App) removeTrayIcon() {
	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = a.hWnd
	nid.UID = 1
	procShell_NotifyIcon.Call(NIM_DELETE, uintptr(unsafe.Pointer(&nid)))
}

func wndProc(hWnd windows.Handle, msg uint32, wParam uintptr, lParam uintptr) uintptr {
	switch msg {
	case WM_TRAYICON:
		event := uint32(lParam & 0xFFFF)
		switch event {
		case WM_RBUTTONUP, WM_LBUTTONUP, WM_CONTEXTMENU, NIN_SELECT, NIN_KEYSELECT:
			if globalApp != nil {
				globalApp.handleTrayClick(wParam)
			}
			return 0
		}

	case WM_POWERBROADCAST:
		switch wParam {
		case PBT_APMRESUMESUSPEND, PBT_APMRESUMEAUTOMATIC:
			if globalApp != nil {
				// System resumed from sleep/hibernation
				// 1. Re-assert tray icon in case shell/notification area was reset
				globalApp.addTrayIcon()
				// 2. Wait 2 seconds for Bluetooth drivers to finish waking up, then refresh cache
				go func() {
					time.Sleep(2 * time.Second)
					if globalApp != nil {
						_, _ = globalApp.btManager.ScanDevices()
					}
				}()
			}
		}
		return 1

	case WM_DEVICECHANGE:
		if globalApp != nil {
			// Device hardware change detected, debounced refresh in background
			go func() {
				time.Sleep(500 * time.Millisecond)
				if globalApp != nil {
					_, _ = globalApp.btManager.ScanDevices()
				}
			}()
		}

	case WM_TIMER:
		if wParam == ID_UPDATE_TIMER && globalApp != nil && globalApp.cfg.IsUpdateCheckEnabled() {
			globalApp.checkForUpdatesAsync()
		}
		return 0

	case WM_APP_UPDATE:
		if globalApp != nil && globalApp.customWindow != nil {
			globalApp.customWindow.invalidate()
		}
		return 0

	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0

	default:
		if globalApp != nil && globalApp.msgTaskbarCreated != 0 && msg == globalApp.msgTaskbarCreated {
			globalApp.addTrayIcon()
			return 0
		}
	}

	ret, _, _ := procDefWindowProc.Call(uintptr(hWnd), uintptr(msg), wParam, lParam)
	return ret
}

// handleTrayClick opens either the native popup menu or the custom window,
// depending on the saved interface mode. Rapid duplicate events from the
// shell (e.g. WM_RBUTTONUP followed by WM_CONTEXTMENU) are debounced.
func (a *App) handleTrayClick(posWParam uintptr) {
	now := time.Now()
	if now.Sub(a.lastMenuTime) < 150*time.Millisecond {
		return
	}
	a.lastMenuTime = now

	if a.cfg.IsCustomMenuEnabled() && a.customWindow != nil {
		a.customWindow.Toggle()
		return
	}

	a.showPopupMenu(posWParam)
}

func (a *App) showPopupMenu(posWParam uintptr) {
	// Fetch devices quickly (up to 350ms wait or fallback to cache so UI never blocks)
	devices := a.btManager.GetDevicesQuick(350 * time.Millisecond)

	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	s := a.tr()

	if len(devices) == 0 {
		appendMenu(hMenu, MF_STRING|MF_DISABLED, 0, s.menuNoDevices)
	} else {
		for i, dev := range devices {
			flags := uint32(MF_STRING)
			if dev.Connected {
				flags |= MF_CHECKED
			} else {
				flags |= MF_UNCHECKED
			}

			dispName := dev.Name
			if dev.Connected {
				dispName = "✓ " + dev.Name
			} else {
				dispName = "   " + dev.Name
			}

			cmdID := uintptr(ID_DEVICE_BASE + i)
			appendMenu(hMenu, flags, cmdID, dispName)
		}
	}

	// Separator
	procAppendMenu.Call(hMenu, uintptr(MF_SEPARATOR), 0, 0)

	// Refresh
	appendMenu(hMenu, MF_STRING, ID_REFRESH, s.menuRefresh)

	// Bluetooth Settings
	appendMenu(hMenu, MF_STRING, ID_SETTINGS, s.menuBluetooth)

	// Autostart toggle
	autoFlags := uint32(MF_STRING)
	if autostart.IsEnabled() {
		autoFlags |= MF_CHECKED
	}
	appendMenu(hMenu, autoFlags, ID_AUTOSTART, s.menuAutostart)

	// Custom window toggle
	customFlags := uint32(MF_STRING)
	if a.cfg.IsCustomMenuEnabled() {
		customFlags |= MF_CHECKED
	}
	appendMenu(hMenu, customFlags, ID_CUSTOM_UI, s.menuCustomWindow)

	// Update check action (label reflects the current state)
	updateLabel, updateFlags := a.updateMenuAction()
	appendMenu(hMenu, updateFlags, ID_CHECK_UPDATES, updateLabel)

	// Automatic update check toggle
	updateToggleFlags := uint32(MF_STRING)
	if a.cfg.IsUpdateCheckEnabled() {
		updateToggleFlags |= MF_CHECKED
	}
	appendMenu(hMenu, updateToggleFlags, ID_UPDATE_TOGGLE, s.menuAutoUpdate)

	// Separator
	procAppendMenu.Call(hMenu, uintptr(MF_SEPARATOR), 0, 0)

	// Language submenu
	langMenu, _, _ := procCreatePopupMenu.Call()
	if langMenu != 0 {
		ruFlags := uint32(MF_STRING)
		if a.lang() == langRU {
			ruFlags |= MF_CHECKED
		}
		appendMenu(langMenu, ruFlags, ID_LANG_RU, "Русский")

		enFlags := uint32(MF_STRING)
		if a.lang() == langEN {
			enFlags |= MF_CHECKED
		}
		appendMenu(langMenu, enFlags, ID_LANG_EN, "English")

		appendMenu(hMenu, MF_POPUP, langMenu, s.menuLanguage)
	}

	// About
	appendMenu(hMenu, MF_STRING, ID_ABOUT, s.menuAbout)

	// Separator
	procAppendMenu.Call(hMenu, uintptr(MF_SEPARATOR), 0, 0)

	// Exit
	appendMenu(hMenu, MF_STRING, ID_EXIT, s.menuExit)

	var pt POINT
	if posWParam != 0 {
		pt.X = int32(int16(posWParam & 0xFFFF))
		pt.Y = int32(int16((posWParam >> 16) & 0xFFFF))
	}
	if pt.X == 0 && pt.Y == 0 {
		procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	}

	// Set foreground window before displaying popup menu so clicking outside closes it
	procBringWindowToTop.Call(uintptr(a.hWnd))
	procSetForegroundWindow.Call(uintptr(a.hWnd))

	cmd, _, _ := procTrackPopupMenuEx.Call(
		hMenu,
		uintptr(TPM_RIGHTBUTTON|TPM_RETURNCMD),
		uintptr(pt.X),
		uintptr(pt.Y),
		uintptr(a.hWnd),
		0,
	)

	procPostMessage.Call(uintptr(a.hWnd), WM_NULL, 0, 0)

	if cmd == 0 {
		return // user dismissed menu
	}

	a.handleMenuCommand(int(cmd), devices)
}

func (a *App) handleMenuCommand(cmd int, devices []*bluetooth.Device) {
	switch {
	case cmd >= ID_DEVICE_BASE && cmd < ID_DEVICE_BASE+len(devices):
		a.toggleDeviceAsync(devices[cmd-ID_DEVICE_BASE], nil)

	case cmd == ID_REFRESH:
		go func() {
			_, _ = a.btManager.ScanDevices()
		}()

	case cmd == ID_SETTINGS:
		procShellExecute.Call(
			0,
			uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("open"))),
			uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("ms-settings:bluetooth"))),
			0,
			0,
			1, // SW_SHOWNORMAL
		)

	case cmd == ID_AUTOSTART:
		_ = autostart.SetEnabled(!autostart.IsEnabled())

	case cmd == ID_CUSTOM_UI:
		if a.cfg.IsCustomMenuEnabled() {
			a.setMenuMode(config.MenuModeNative)
		} else {
			a.setMenuMode(config.MenuModeCustom)
			if a.customWindow != nil {
				a.customWindow.Show()
			}
		}

	case cmd == ID_CHECK_UPDATES:
		if a.updateSnapshot().status == updateAvailable {
			a.openReleasesPage()
		} else {
			a.checkForUpdatesAsync()
		}

	case cmd == ID_UPDATE_TOGGLE:
		enabled := !a.cfg.IsUpdateCheckEnabled()
		_ = a.cfg.SetUpdateCheckEnabled(enabled)
		if enabled {
			a.checkForUpdatesAsync()
		}

	case cmd == ID_LANG_RU:
		a.setLanguage("ru")

	case cmd == ID_LANG_EN:
		a.setLanguage("en")

	case cmd == ID_ABOUT:
		if a.customWindow != nil {
			a.customWindow.ShowAbout()
		} else {
			s := a.tr()
			text := s.aboutDescription + "\n\n" + s.aboutDevelopers + "\n" + s.aboutOriginalIdea + "\n\n" + update.RepoURL
			procMessageBox.Call(
				0,
				uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(text))),
				uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("ToothTray-go"))),
				MB_OK|MB_ICONINFORMATION,
			)
		}

	case cmd == ID_EXIT:
		procDestroyWindow.Call(uintptr(a.hWnd))
	}
}

// setMenuMode switches the tray click UI between the native popup menu and the
// custom dark window, persisting the choice in config.json.
func (a *App) setMenuMode(mode string) {
	_ = a.cfg.SetMenuMode(mode)
	if mode == config.MenuModeNative && a.customWindow != nil {
		a.customWindow.Hide()
	}
}

// setLanguage saves the UI language and refreshes the open window.
func (a *App) setLanguage(lang string) {
	_ = a.cfg.SetLanguage(lang)
	if a.customWindow != nil {
		a.customWindow.invalidate()
	}
}

// appendMenu adds a text item to a Win32 menu, keeping the UTF-16 buffer
// alive for the duration of the native call.
func appendMenu(hMenu uintptr, flags uint32, id uintptr, text string) {
	u := windows.StringToUTF16(text)
	procAppendMenu.Call(hMenu, uintptr(flags), id, uintptr(unsafe.Pointer(&u[0])))
}

// toggleDeviceAsync connects or disconnects a Bluetooth device in the
// background and waits for the driver to report the new state. The optional
// onDone callback runs on a background goroutine when the attempt finishes.
func (a *App) toggleDeviceAsync(dev *bluetooth.Device, onDone func()) {
	wasConnected := dev.Connected

	go func() {
		if onDone != nil {
			defer onDone()
		}

		isNowConnected, err := a.btManager.ToggleConnection(dev)
		if err != nil {
			return
		}

		// Wait up to 3 seconds for state confirmation
		for i := 0; i < 6; i++ {
			time.Sleep(500 * time.Millisecond)
			updatedList, _ := a.btManager.ScanDevices()
			for _, ud := range updatedList {
				if ud.Address == dev.Address {
					isNowConnected = ud.Connected
					break
				}
			}
			if isNowConnected != wasConnected {
				break
			}
		}
	}()
}
