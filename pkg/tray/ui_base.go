package tray

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/internetson/ToothTray-go/pkg/bluetooth"

	"golang.org/x/sys/windows"
)

// Additional Win32 procedures used by the UI windows.
var (
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")
	dwmapi = windows.NewLazySystemDLL("dwmapi.dll")

	procShowWindow           = user32.NewProc("ShowWindow")
	procIsWindowVisible      = user32.NewProc("IsWindowVisible")
	procSetWindowPos         = user32.NewProc("SetWindowPos")
	procGetWindowRect        = user32.NewProc("GetWindowRect")
	procGetClientRect        = user32.NewProc("GetClientRect")
	procInvalidateRect       = user32.NewProc("InvalidateRect")
	procBeginPaint           = user32.NewProc("BeginPaint")
	procEndPaint             = user32.NewProc("EndPaint")
	procDrawText             = user32.NewProc("DrawTextW")
	procFillRect             = user32.NewProc("FillRect")
	procGetDpiForWindow      = user32.NewProc("GetDpiForWindow")
	procLoadCursor           = user32.NewProc("LoadCursorW")
	procSetCursor            = user32.NewProc("SetCursor")
	procTrackMouseEvent      = user32.NewProc("TrackMouseEvent")
	procSetFocus             = user32.NewProc("SetFocus")
	procSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
	procGetDC                = user32.NewProc("GetDC")
	procReleaseDC            = user32.NewProc("ReleaseDC")
	procKillTimer            = user32.NewProc("KillTimer")

	procCreateFont             = gdi32.NewProc("CreateFontW")
	procCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	procCreatePen              = gdi32.NewProc("CreatePen")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procSetTextColor           = gdi32.NewProc("SetTextColor")
	procSetBkMode              = gdi32.NewProc("SetBkMode")
	procRoundRect              = gdi32.NewProc("RoundRect")
	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
	procBitBlt                 = gdi32.NewProc("BitBlt")
	procGetTextExtentPoint32   = gdi32.NewProc("GetTextExtentPoint32W")

	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	WS_POPUP         = 0x80000000
	WS_EX_TOPMOST    = 0x00000008
	WS_EX_TOOLWINDOW = 0x00000080

	CS_DROPSHADOW = 0x00020000

	WM_ACTIVATE    = 0x0006
	WM_CLOSE       = 0x0010
	WM_PAINT       = 0x000F
	WM_ERASEBKGND  = 0x0014
	WM_SETCURSOR   = 0x0020
	WM_KEYDOWN     = 0x0100
	WM_NCHITTEST   = 0x0084
	WM_MOUSEMOVE   = 0x0200
	WM_LBUTTONDOWN = 0x0201
	WM_MOUSEWHEEL  = 0x020A
	WM_MOUSELEAVE  = 0x02A3
	WM_DPICHANGED  = 0x02E0

	// Application-private messages.
	WM_APP_REFRESH    = 0x8000 + 1
	WM_APP_DISCOVERY  = 0x8000 + 3
	WM_APP_PAIR_DONE  = 0x8000 + 4
	WM_APP_AUTOHIDE   = 0x8000 + 5
	WM_APP_RESET_DONE = 0x8000 + 6

	SW_HIDE        = 0
	SWP_NOZORDER   = 0x0004
	SWP_SHOWWINDOW = 0x0040

	HTCLIENT  = 1
	HTCAPTION = 2

	VK_ESCAPE = 0x1B

	TME_LEAVE = 0x00000002

	DT_LEFT         = 0x0000
	DT_CENTER       = 0x0001
	DT_RIGHT        = 0x0002
	DT_VCENTER      = 0x0004
	DT_SINGLELINE   = 0x0020
	DT_WORDBREAK    = 0x0010
	DT_END_ELLIPSIS = 0x8000
	DT_NOPREFIX     = 0x0800

	SPI_GETWORKAREA = 0x0030

	DWMWA_WINDOW_CORNER_PREFERENCE = 33
	DWMWCP_ROUND                   = 2

	SRCCOPY = 0x00CC0020

	TRANSPARENT = 1

	FW_NORMAL         = 400
	FW_SEMIBOLD       = 600
	DEFAULT_CHARSET   = 1
	CLEARTYPE_QUALITY = 5
	PS_SOLID          = 0

	IDC_ARROW = 32512
	IDC_HAND  = 32649

	uiWindowClassName = "ToothTrayGoUIWindowClass"

	// ID_HIDE_TIMER hides the main window after a successful connection.
	ID_HIDE_TIMER = 10

	// AppName is the display name shown in the UI (the executable keeps its
	// historical name for release/update compatibility).
	AppName = "ToothTray GO"
)

// HWND_TOPMOST is (HWND)-1, keeping the window above regular windows.
const HWND_TOPMOST = ^uintptr(0)

type RECT struct {
	Left, Top, Right, Bottom int32
}

func (r RECT) contains(x, y int32) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

func (r RECT) width() int32  { return r.Right - r.Left }
func (r RECT) height() int32 { return r.Bottom - r.Top }

type SIZE struct {
	Cx, Cy int32
}

type PAINTSTRUCT struct {
	Hdc         windows.Handle
	FErase      int32
	RcPaint     RECT
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type TRACKMOUSEEVENT struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   windows.Handle
	DwHoverTime uint32
}

// uiView identifies what a UI window shows.
type uiView int

const (
	viewMain uiView = iota
	viewSettings
)

// UI element kinds used by the window layouts.
type uiKind int

const (
	uiTitle uiKind = iota
	uiSectionLabel
	uiDivider
	uiPlaceholder
	uiTextButton
	uiDeviceRow
	uiDiscoveryRow
	uiCheckRow
	uiValueRow
	uiButton
	uiIconButton
	uiUpdateFooter
	uiUpdateButton
	uiAboutTitle
	uiAboutVersion
	uiAboutDescription
	uiAboutMeta
	uiAboutRepo
	uiCtxCard
	uiCtxItem
	uiCtxDivider
)

// Interactive element IDs.
const (
	hitNone = iota
	hitClose
	hitRefresh
	hitAddDevice
	hitStopDiscovery
	hitOpenSettings
	hitAutostart
	hitMode
	hitUpdateToggle
	hitAutoHide
	hitAutoConnectMode
	hitLanguage
	hitShowHidden
	hitUpdateButton
	hitExit
	hitBluetooth
	hitRepo
	hitDeviceBase    = 100
	hitDiscoveryBase = 200
	hitCtxBase       = 300
)

// uiItem is a single layout element: it is both drawn and hit-tested.
type uiItem struct {
	id       int
	kind     uiKind
	rect     RECT
	index    int // device index for list rows
	text     string
	value    string // right-hand value for uiValueRow
	checked  bool
	disabled bool
	danger   bool
}

// uiWindow is a custom-drawn top-level window. Two instances exist: the main
// device window and the settings window.
type uiWindow struct {
	app  *App
	hWnd windows.Handle
	view uiView
	dpi  int32

	hFontTitle  windows.Handle
	hFontBody   windows.Handle
	hFontSmall  windows.Handle
	hFontButton windows.Handle
	hFontBig    windows.Handle

	hCursorArrow windows.Handle
	hCursorHand  windows.Handle

	hover         int
	trackingMouse bool

	// Main view state.
	devices    []*bluetooth.Device
	pending    map[string]bool
	scroll     int
	refreshing bool
	statusText string

	// Device discovery.
	discovery    *bluetooth.Discovery
	discovered   []bluetooth.DiscoveredDevice
	discovering  bool
	pairingAddr  uint64
	discoveryErr string
	pairCh       chan pairResult

	// Context menu overlay.
	ctx *ctxMenu

	// resetCh receives the result of a device reset.
	resetCh chan error
}

type pairResult struct {
	addr uint64
	err  error
}

var (
	uiWindows         = make(map[windows.Handle]*uiWindow)
	uiClassRegistered bool
)

// enableDPIAwareness opts the process into per-monitor DPI awareness (V2)
// when supported, so the UI renders crisply on high-DPI displays.
func enableDPIAwareness() {
	proc := user32.NewProc("SetProcessDpiAwarenessContext")
	if err := proc.Find(); err != nil {
		return
	}
	const dpiAwarenessContextPerMonitorAwareV2 = ^uintptr(3) // (HANDLE)-4
	proc.Call(dpiAwarenessContextPerMonitorAwareV2)
}

func loadCursor(id uintptr) windows.Handle {
	h, _, _ := procLoadCursor.Call(0, id)
	return windows.Handle(h)
}

func windowDPI(hwnd windows.Handle) int32 {
	if err := procGetDpiForWindow.Find(); err == nil {
		if dpi, _, _ := procGetDpiForWindow.Call(uintptr(hwnd)); dpi >= 96 {
			return int32(dpi)
		}
	}
	return 96
}

// newUIWindow creates a hidden custom window for the given view.
func newUIWindow(app *App, view uiView) (*uiWindow, error) {
	w := &uiWindow{
		app:     app,
		view:    view,
		pending: make(map[string]bool),
		pairCh:  make(chan pairResult, 1),
		resetCh: make(chan error, 1),
	}
	w.hCursorArrow = loadCursor(IDC_ARROW)
	w.hCursorHand = loadCursor(IDC_HAND)

	className := windows.StringToUTF16Ptr(uiWindowClassName)

	if !uiClassRegistered {
		wc := WNDCLASSEXW{
			CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
			Style:         CS_DROPSHADOW,
			LpfnWndProc:   syscall.NewCallback(uiWndProc),
			HInstance:     app.hInstance,
			HIcon:         app.hIcon,
			HCursor:       w.hCursorArrow,
			LpszClassName: className,
		}
		atom, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 {
			return nil, fmt.Errorf("RegisterClassEx failed: %v", err)
		}
		uiClassRegistered = true
	}

	hwnd, _, err := procCreateWindowEx.Call(
		WS_EX_TOOLWINDOW|WS_EX_TOPMOST,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(AppName))),
		WS_POPUP,
		0, 0, 100, 100,
		0,
		0,
		uintptr(app.hInstance),
		0,
	)
	if hwnd == 0 {
		return nil, fmt.Errorf("CreateWindowEx failed: %v", err)
	}

	w.hWnd = windows.Handle(hwnd)
	uiWindows[w.hWnd] = w
	w.dpi = windowDPI(w.hWnd)
	w.createFonts()

	// Rounded corners on Windows 11 (silently ignored on older systems).
	pref := int32(DWMWCP_ROUND)
	procDwmSetWindowAttribute.Call(
		uintptr(w.hWnd),
		DWMWA_WINDOW_CORNER_PREFERENCE,
		uintptr(unsafe.Pointer(&pref)),
		unsafe.Sizeof(pref),
	)

	return w, nil
}

func uiWndProc(hWnd windows.Handle, msg uint32, wParam uintptr, lParam uintptr) uintptr {
	if w := uiWindows[hWnd]; w != nil {
		if ret, handled := w.handleMessage(hWnd, msg, wParam, lParam); handled {
			return ret
		}
	}
	ret, _, _ := procDefWindowProc.Call(uintptr(hWnd), uintptr(msg), wParam, lParam)
	return ret
}

// s scales a 96-DPI design value to the current window DPI.
func (w *uiWindow) s(v int32) int32 {
	return int32((int64(v)*int64(w.dpi) + 48) / 96)
}

func (w *uiWindow) width() int32 { return w.s(380) }

func (w *uiWindow) height() int32 {
	if w.view == viewSettings {
		return w.s(458)
	}
	return w.s(336)
}

func (w *uiWindow) createFonts() {
	w.deleteFonts()
	w.hFontTitle = createUIFont(-w.s(13), FW_SEMIBOLD)
	w.hFontBody = createUIFont(-w.s(12), FW_NORMAL)
	w.hFontSmall = createUIFont(-w.s(10), FW_NORMAL)
	w.hFontButton = createUIFont(-w.s(11), FW_NORMAL)
	w.hFontBig = createUIFont(-w.s(19), FW_SEMIBOLD)
}

func (w *uiWindow) deleteFonts() {
	for _, f := range []windows.Handle{w.hFontTitle, w.hFontBody, w.hFontSmall, w.hFontButton, w.hFontBig} {
		if f != 0 {
			procDeleteObject.Call(uintptr(f))
		}
	}
	w.hFontTitle, w.hFontBody, w.hFontSmall, w.hFontButton, w.hFontBig = 0, 0, 0, 0, 0
}

func createUIFont(height int32, weight int32) windows.Handle {
	h, _, _ := procCreateFont.Call(
		uintptr(height), 0, 0, 0,
		uintptr(weight),
		0, 0, 0,
		DEFAULT_CHARSET,
		0, 0,
		CLEARTYPE_QUALITY,
		0,
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Segoe UI"))),
	)
	return windows.Handle(h)
}

func (w *uiWindow) isVisible() bool {
	ret, _, _ := procIsWindowVisible.Call(uintptr(w.hWnd))
	return ret != 0
}

func (w *uiWindow) invalidate() {
	procInvalidateRect.Call(uintptr(w.hWnd), 0, 0)
}

// Hide hides the window.
func (w *uiWindow) Hide() {
	if w.view == viewMain {
		w.stopDiscovery()
		w.ctx = nil
	}
	procShowWindow.Call(uintptr(w.hWnd), SW_HIDE)
	w.hover = hitNone
	w.trackingMouse = false
}

// Toggle shows the window if hidden, hides it otherwise.
func (w *uiWindow) Toggle() {
	if w.isVisible() {
		w.Hide()
	} else {
		w.Show()
	}
}

// Show loads fresh state, positions the window above the tray area and
// displays it.
func (w *uiWindow) Show() {
	if w.isVisible() {
		procBringWindowToTop.Call(uintptr(w.hWnd))
		procSetForegroundWindow.Call(uintptr(w.hWnd))
		procSetFocus.Call(uintptr(w.hWnd))
		return
	}

	if w.view == viewMain {
		w.devices = w.app.btManager.GetCachedDevices()
		w.pending = make(map[string]bool)
		w.scroll = 0
		w.ctx = nil
		w.statusText = ""
		w.refreshAsync()
	}

	w.position()
	procShowWindow.Call(uintptr(w.hWnd), SW_SHOWNOACTIVATE)
	procBringWindowToTop.Call(uintptr(w.hWnd))
	procSetForegroundWindow.Call(uintptr(w.hWnd))
	procSetFocus.Call(uintptr(w.hWnd))
	w.invalidate()
}

const SW_SHOWNOACTIVATE = 4

// position places the window in the bottom-right corner of the work area,
// stacking the settings window above the main one when both are visible.
func (w *uiWindow) position() {
	var workArea RECT
	procSystemParametersInfo.Call(SPI_GETWORKAREA, 0, uintptr(unsafe.Pointer(&workArea)), 0)

	x := workArea.Right - w.width() - w.s(12)
	y := workArea.Bottom - w.height() - w.s(12)

	if w.view == viewSettings {
		if main := w.app.mainWindow; main != nil && main.isVisible() {
			y = workArea.Bottom - main.height() - w.height() - w.s(24)
		}
	}
	if x < workArea.Left {
		x = workArea.Left
	}
	if y < workArea.Top {
		y = workArea.Top
	}

	procSetWindowPos.Call(
		uintptr(w.hWnd), HWND_TOPMOST,
		uintptr(x), uintptr(y),
		uintptr(w.width()), uintptr(w.height()),
		SWP_SHOWWINDOW,
	)
}

func (w *uiWindow) handleMessage(hWnd windows.Handle, msg uint32, wParam uintptr, lParam uintptr) (uintptr, bool) {
	switch msg {
	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := procBeginPaint.Call(uintptr(hWnd), uintptr(unsafe.Pointer(&ps)))
		w.paint(windows.Handle(hdc))
		procEndPaint.Call(uintptr(hWnd), uintptr(unsafe.Pointer(&ps)))
		return 0, true

	case WM_ERASEBKGND:
		return 1, true

	case WM_CLOSE:
		w.Hide()
		return 0, true

	case WM_DESTROY:
		w.deleteFonts()
		delete(uiWindows, hWnd)
		return 0, true

	case WM_KEYDOWN:
		if wParam == VK_ESCAPE {
			if w.ctx != nil {
				w.ctx = nil
				w.invalidate()
			} else {
				w.Hide()
			}
		}
		return 0, true

	case WM_ACTIVATE:
		w.invalidate()
		return 0, true

	case WM_NCHITTEST:
		var wr RECT
		procGetWindowRect.Call(uintptr(hWnd), uintptr(unsafe.Pointer(&wr)))
		x := int32(int16(lParam&0xFFFF)) - wr.Left
		y := int32(int16((lParam>>16)&0xFFFF)) - wr.Top
		if y >= 0 && y < w.s(34) && x >= 0 && x < wr.width() {
			if !w.closeButtonRect().contains(x, y) {
				return HTCAPTION, true
			}
		}
		return HTCLIENT, true

	case WM_SETCURSOR:
		if uint32(lParam&0xFFFF) == HTCLIENT && w.hover != hitNone {
			procSetCursor.Call(uintptr(w.hCursorHand))
		} else {
			procSetCursor.Call(uintptr(w.hCursorArrow))
		}
		return 1, true

	case WM_MOUSEMOVE:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		hover := w.itemAt(x, y)
		if hover != w.hover {
			w.hover = hover
			w.invalidate()
		}
		if !w.trackingMouse {
			w.trackingMouse = true
			var tme TRACKMOUSEEVENT
			tme.CbSize = uint32(unsafe.Sizeof(tme))
			tme.DwFlags = TME_LEAVE
			tme.HwndTrack = hWnd
			procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
		}
		return 0, true

	case WM_MOUSELEAVE:
		w.trackingMouse = false
		if w.hover != hitNone {
			w.hover = hitNone
			w.invalidate()
		}
		return 0, true

	case WM_LBUTTONUP:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		w.onClick(x, y)
		return 0, true

	case WM_RBUTTONUP:
		if w.view == viewMain {
			x := int32(int16(lParam & 0xFFFF))
			y := int32(int16((lParam >> 16) & 0xFFFF))
			w.onRightClick(x, y)
		}
		return 0, true

	case WM_MOUSEWHEEL:
		w.onWheel(int16((wParam >> 16) & 0xFFFF))
		return 0, true

	case WM_DPICHANGED:
		w.dpi = int32(wParam & 0xFFFF)
		w.createFonts()
		rc := (*RECT)(unsafe.Pointer(lParam))
		procSetWindowPos.Call(
			uintptr(hWnd), 0,
			uintptr(rc.Left), uintptr(rc.Top),
			uintptr(rc.Right-rc.Left), uintptr(rc.Bottom-rc.Top),
			SWP_NOZORDER,
		)
		w.invalidate()
		return 0, true

	case WM_TIMER:
		if wParam == ID_HIDE_TIMER {
			procKillTimer.Call(uintptr(hWnd), ID_HIDE_TIMER)
			w.Hide()
		}
		return 0, true

	case WM_APP_REFRESH:
		if w.view == viewMain {
			w.reloadDevices()
		}
		return 0, true

	case WM_APP_DISCOVERY:
		if w.view == viewMain {
			w.onDiscoveryUpdate()
		}
		return 0, true

	case WM_APP_PAIR_DONE:
		if w.view == viewMain {
			w.onPairDone()
		}
		return 0, true

	case WM_APP_RESET_DONE:
		if w.view == viewMain {
			w.onResetDone()
		}
		return 0, true

	case WM_APP_AUTOHIDE:
		procSetTimer.Call(uintptr(hWnd), ID_HIDE_TIMER, uintptr(w.app.hideDelay().Milliseconds()), 0)
		return 0, true
	}

	return 0, false
}

// closeButtonRect is the header "×" button in client coordinates.
func (w *uiWindow) closeButtonRect() RECT {
	m := w.s(10)
	return RECT{w.width() - m - w.s(24), w.s(7), w.width() - m, w.s(27)}
}

func (w *uiWindow) itemAt(x, y int32) int {
	for _, it := range w.layout() {
		if it.id == hitNone || !it.rect.contains(x, y) {
			continue
		}
		// While the context menu is open only its own items are hoverable.
		if w.ctx != nil && it.id < hitCtxBase {
			continue
		}
		return it.id
	}
	return hitNone
}

func (w *uiWindow) onWheel(delta int16) {
	if w.view == viewMain && w.ctx == nil {
		var count int
		if w.discovering {
			count = len(w.discovered)
		} else {
			count = len(w.sortedDevices())
		}
		if count <= visibleDeviceRows {
			return
		}
		if delta > 0 {
			w.scroll--
		} else {
			w.scroll++
		}
		maxScroll := count - visibleDeviceRows
		if w.scroll > maxScroll {
			w.scroll = maxScroll
		}
		if w.scroll < 0 {
			w.scroll = 0
		}
		w.invalidate()
		return
	}
}

func (w *uiWindow) clampScroll() {
	maxScroll := len(w.sortedDevices()) - visibleDeviceRows
	if maxScroll < 0 {
		maxScroll = 0
	}
	if w.scroll > maxScroll {
		w.scroll = maxScroll
	}
	if w.scroll < 0 {
		w.scroll = 0
	}
}

// layout dispatches to the layout of the current view.
func (w *uiWindow) layout() []uiItem {
	if w.view == viewSettings {
		return w.settingsLayout()
	}
	return w.mainLayout()
}

// onClick dispatches a left click, closing an open context menu first.
func (w *uiWindow) onClick(x, y int32) {
	if w.ctx != nil {
		w.handleCtxClick(x, y)
		return
	}
	if w.view == viewSettings {
		w.settingsClick(w.itemAt(x, y))
		return
	}
	w.mainClick(w.itemAt(x, y))
}

// onRightClick opens the device context menu or closes it.
func (w *uiWindow) onRightClick(x, y int32) {
	if w.ctx != nil {
		w.ctx = nil
		w.invalidate()
		return
	}
	w.mainRightClick(x, y)
}

// paint renders the window into a memory buffer first to avoid flicker.
func (w *uiWindow) paint(hdc windows.Handle) {
	var rc RECT
	procGetClientRect.Call(uintptr(w.hWnd), uintptr(unsafe.Pointer(&rc)))
	if rc.Right <= 0 || rc.Bottom <= 0 {
		return
	}

	memDC, _, _ := procCreateCompatibleDC.Call(uintptr(hdc))
	if memDC == 0 {
		return
	}
	defer procDeleteDC.Call(memDC)

	bmp, _, _ := procCreateCompatibleBitmap.Call(uintptr(hdc), uintptr(rc.Right), uintptr(rc.Bottom))
	if bmp == 0 {
		return
	}
	oldBmp, _, _ := procSelectObject.Call(memDC, bmp)
	defer func() {
		procSelectObject.Call(memDC, oldBmp)
		procDeleteObject.Call(bmp)
	}()

	mem := windows.Handle(memDC)
	fillRectColor(mem, rc, colBg)

	for _, it := range w.layout() {
		w.drawItem(mem, it)
	}

	procBitBlt.Call(uintptr(hdc), 0, 0, uintptr(rc.Right), uintptr(rc.Bottom), memDC, 0, 0, SRCCOPY)
}

// Dark theme palette (COLORREF: 0x00BBGGRR), matching the dark theme of
// ip.net.ru.net.
func rgbColor(r, g, b uint32) uint32 {
	return r | g<<8 | b<<16
}

var (
	colBg        = rgbColor(11, 13, 16)
	colCard      = rgbColor(18, 21, 26)
	colCardHover = rgbColor(25, 29, 36)
	colBorder    = rgbColor(36, 43, 52)
	colText      = rgbColor(232, 237, 243)
	colSubtext   = rgbColor(166, 176, 188)
	colGreen     = rgbColor(71, 205, 137)
	colRed       = rgbColor(249, 112, 102)
)

func fillRectColor(hdc windows.Handle, rc RECT, color uint32) {
	brush, _, _ := procCreateSolidBrush.Call(uintptr(color))
	if brush == 0 {
		return
	}
	procFillRect.Call(uintptr(hdc), uintptr(unsafe.Pointer(&rc)), brush)
	procDeleteObject.Call(brush)
}

func roundRectColor(hdc windows.Handle, rc RECT, radius int32, fill uint32, border uint32) {
	brush, _, _ := procCreateSolidBrush.Call(uintptr(fill))
	pen, _, _ := procCreatePen.Call(PS_SOLID, 1, uintptr(border))
	oldBrush, _, _ := procSelectObject.Call(uintptr(hdc), brush)
	oldPen, _, _ := procSelectObject.Call(uintptr(hdc), pen)
	procRoundRect.Call(
		uintptr(hdc),
		uintptr(rc.Left), uintptr(rc.Top), uintptr(rc.Right), uintptr(rc.Bottom),
		uintptr(radius), uintptr(radius),
	)
	procSelectObject.Call(uintptr(hdc), oldBrush)
	procSelectObject.Call(uintptr(hdc), oldPen)
	procDeleteObject.Call(brush)
	procDeleteObject.Call(pen)
}

func (w *uiWindow) drawText(hdc windows.Handle, text string, rc RECT, font windows.Handle, color uint32, flags uint32) {
	if font != 0 {
		procSelectObject.Call(uintptr(hdc), uintptr(font))
	}
	procSetTextColor.Call(uintptr(hdc), uintptr(color))
	procSetBkMode.Call(uintptr(hdc), TRANSPARENT)

	u := windows.StringToUTF16(text)
	procDrawText.Call(
		uintptr(hdc),
		uintptr(unsafe.Pointer(&u[0])),
		uintptr(len(u)-1),
		uintptr(unsafe.Pointer(&rc)),
		uintptr(flags|DT_NOPREFIX),
	)
}

// textWidth measures a string in the given font using a screen DC.
func (w *uiWindow) textWidth(font windows.Handle, text string) int32 {
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return int32(len(text)) * w.s(7)
	}
	defer procReleaseDC.Call(0, hdc)

	procSelectObject.Call(hdc, uintptr(font))
	u := windows.StringToUTF16(text)
	var size SIZE
	procGetTextExtentPoint32.Call(
		hdc,
		uintptr(unsafe.Pointer(&u[0])),
		uintptr(len(u)-1),
		uintptr(unsafe.Pointer(&size)),
	)
	return size.Cx
}

// pillWidth returns the width of device action pills, sized to their text.
func (w *uiWindow) pillWidth() int32 {
	s := w.app.tr()
	return w.pillWidthFor(s.connect, s.disconnect)
}

// pillWidthFor returns a pill width that fits every given label.
func (w *uiWindow) pillWidthFor(labels ...string) int32 {
	var textW int32
	for _, label := range labels {
		if tw := w.textWidth(w.hFontButton, label); tw > textW {
			textW = tw
		}
	}
	return textW + w.s(16)
}

// drawItem renders a single layout element.
func (w *uiWindow) drawItem(hdc windows.Handle, it uiItem) {
	switch it.kind {
	case uiTitle:
		rc := it.rect
		rc.Left += w.s(12)
		w.drawText(hdc, it.text, rc, w.hFontTitle, colText, DT_LEFT|DT_VCENTER|DT_SINGLELINE)

	case uiSectionLabel:
		rc := it.rect
		rc.Left += w.s(2)
		w.drawText(hdc, it.text, rc, w.hFontSmall, colSubtext, DT_LEFT|DT_VCENTER|DT_SINGLELINE)

	case uiDivider:
		fillRectColor(hdc, it.rect, colBorder)

	case uiPlaceholder:
		w.drawText(hdc, it.text, it.rect, w.hFontBody, colSubtext, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	case uiTextButton:
		color := colSubtext
		if w.hover == it.id && !it.disabled {
			color = colText
		}
		w.drawText(hdc, it.text, it.rect, w.hFontSmall, color, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)

	case uiDeviceRow:
		w.drawDeviceRow(hdc, it)

	case uiDiscoveryRow:
		w.drawDiscoveryRow(hdc, it)

	case uiCheckRow:
		w.drawCheckRow(hdc, it)

	case uiValueRow:
		w.drawValueRow(hdc, it)

	case uiButton:
		w.drawButton(hdc, it)

	case uiIconButton:
		hover := w.hover == it.id
		if hover {
			roundRectColor(hdc, it.rect, w.s(4), colCardHover, colCardHover)
		}
		color := colSubtext
		if hover {
			color = colText
		}
		w.drawText(hdc, it.text, it.rect, w.hFontButton, color, DT_CENTER|DT_VCENTER|DT_SINGLELINE)

	case uiUpdateFooter:
		versionText, _, _, _ := w.app.updateFooter()
		w.drawText(hdc, versionText, it.rect, w.hFontSmall, colSubtext, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	case uiUpdateButton:
		w.drawUpdateButton(hdc, it)

	case uiAboutTitle:
		w.drawText(hdc, it.text, it.rect, w.hFontBig, colText, DT_LEFT|DT_VCENTER|DT_SINGLELINE)

	case uiAboutVersion:
		w.drawText(hdc, it.text, it.rect, w.hFontSmall, colSubtext, DT_LEFT|DT_VCENTER|DT_SINGLELINE)

	case uiAboutDescription:
		w.drawText(hdc, it.text, it.rect, w.hFontBody, colSubtext, DT_LEFT|DT_WORDBREAK)

	case uiAboutMeta:
		w.drawText(hdc, it.text, it.rect, w.hFontSmall, colSubtext, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	case uiAboutRepo:
		color := colSubtext
		if w.hover == it.id {
			color = colText
		}
		w.drawText(hdc, it.text, it.rect, w.hFontBody, color, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		lineY := it.rect.Bottom - w.s(3)
		lineW := w.textWidth(w.hFontBody, it.text)
		fillRectColor(hdc, RECT{it.rect.Left, lineY, it.rect.Left + lineW, lineY + 1}, color)

	case uiCtxCard:
		roundRectColor(hdc, it.rect, w.s(6), colCard, colBorder)

	case uiCtxDivider:
		fillRectColor(hdc, it.rect, colBorder)

	case uiCtxItem:
		w.drawCtxItem(hdc, it)
	}
}

func (w *uiWindow) drawCheckRow(hdc windows.Handle, it uiItem) {
	if w.hover == it.id {
		roundRectColor(hdc, it.rect, w.s(4), colCardHover, colCardHover)
	}

	boxSize := w.s(14)
	box := RECT{
		it.rect.Left + w.s(6),
		(it.rect.Top + it.rect.Bottom - boxSize) / 2,
		it.rect.Left + w.s(6) + boxSize,
		(it.rect.Top + it.rect.Bottom + boxSize) / 2,
	}
	if it.checked {
		roundRectColor(hdc, box, w.s(3), colText, colText)
		w.drawText(hdc, "✓", box, w.hFontButton, colBg, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	} else {
		roundRectColor(hdc, box, w.s(3), colCard, colBorder)
	}

	label := RECT{box.Right + w.s(8), it.rect.Top, it.rect.Right - w.s(4), it.rect.Bottom}
	w.drawText(hdc, it.text, label, w.hFontBody, colText, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
}

func (w *uiWindow) drawValueRow(hdc windows.Handle, it uiItem) {
	if w.hover == it.id {
		roundRectColor(hdc, it.rect, w.s(4), colCardHover, colCardHover)
	}

	label := RECT{it.rect.Left + w.s(6), it.rect.Top, it.rect.Right - w.s(90), it.rect.Bottom}
	w.drawText(hdc, it.text, label, w.hFontBody, colText, DT_LEFT|DT_VCENTER|DT_SINGLELINE)

	pillH := w.s(18)
	pillW := w.textWidth(w.hFontButton, it.value) + w.s(14)
	pill := RECT{
		it.rect.Right - w.s(6) - pillW,
		(it.rect.Top + it.rect.Bottom - pillH) / 2,
		it.rect.Right - w.s(6),
		(it.rect.Top + it.rect.Bottom + pillH) / 2,
	}
	roundRectColor(hdc, pill, w.s(4), colCard, colBorder)
	w.drawText(hdc, it.value, pill, w.hFontButton, colText, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
}

func (w *uiWindow) drawButton(hdc windows.Handle, it uiItem) {
	border := colBorder
	text := colText
	fill := colCard

	if it.id == hitExit {
		text = colRed
	}
	if w.hover == it.id {
		fill = colCardHover
		border = text
	}

	roundRectColor(hdc, it.rect, w.s(4), fill, border)
	w.drawText(hdc, it.text, it.rect, w.hFontButton, text, DT_CENTER|DT_VCENTER|DT_SINGLELINE)

	// Update-available dot on the settings button.
	if it.id == hitOpenSettings && w.app.updateSnapshot().status == updateAvailable {
		dot := w.s(4)
		cx := it.rect.Right - w.s(12)
		cy := (it.rect.Top + it.rect.Bottom) / 2
		roundRectColor(hdc, RECT{cx - dot, cy - dot, cx + dot, cy + dot}, dot, colGreen, colGreen)
	}
}

func (w *uiWindow) drawUpdateButton(hdc windows.Handle, it uiItem) {
	_, buttonText, buttonEnabled, highlight := w.app.updateFooter()

	fill := colCard
	border := colBorder
	text := colText
	if highlight {
		fill = colText
		border = colText
		text = colBg
	}
	if !buttonEnabled {
		text = colSubtext
	}
	if w.hover == it.id && buttonEnabled {
		fill = colCardHover
		border = colText
		if highlight {
			fill = colText
		}
	}

	roundRectColor(hdc, it.rect, w.s(4), fill, border)
	w.drawText(hdc, buttonText, it.rect, w.hFontButton, text, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
}
