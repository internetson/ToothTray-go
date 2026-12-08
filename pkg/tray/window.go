package tray

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/internetson/ToothTray-go/pkg/autostart"
	"github.com/internetson/ToothTray-go/pkg/bluetooth"
	"github.com/internetson/ToothTray-go/pkg/config"
	"github.com/internetson/ToothTray-go/pkg/update"

	"golang.org/x/sys/windows"
)

// Additional Win32 procedures used by the custom window.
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

	WM_CREATE      = 0x0001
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

	// WM_APP_REFRESH is posted to the custom window when a background
	// device scan or connection attempt has finished.
	WM_APP_REFRESH = 0x8000 + 1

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

	// visibleDeviceRows is how many device rows fit in the window.
	visibleDeviceRows = 5
)

// HWND_TOPMOST is (HWND)-1, keeping the window above regular windows.
const HWND_TOPMOST = ^uintptr(0)

// Dark theme palette (COLORREF: 0x00BBGGRR).
func rgbColor(r, g, b uint32) uint32 {
	return r | g<<8 | b<<16
}

var (
	colBg        = rgbColor(10, 10, 11)
	colCard      = rgbColor(19, 19, 21)
	colCardHover = rgbColor(28, 28, 31)
	colBorder    = rgbColor(38, 38, 42)
	colText      = rgbColor(242, 242, 242)
	colSubtext   = rgbColor(140, 140, 146)
	colGreen     = rgbColor(52, 211, 153)
	colRed       = rgbColor(248, 113, 113)
)

type RECT struct {
	Left, Top, Right, Bottom int32
}

func (r RECT) contains(x, y int32) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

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

// UI element kinds used by the custom window layout.
type uiKind int

const (
	uiTitle uiKind = iota
	uiSectionLabel
	uiDivider
	uiPlaceholder
	uiRefreshButton
	uiDeviceRow
	uiCheckRow
	uiValueRow
	uiButton
	uiMinimize
	uiUpdateFooter
	uiUpdateButton
	uiAboutTitle
	uiAboutVersion
	uiAboutDescription
	uiAboutDevelopers
	uiAboutOriginal
	uiAboutRepo
)

// Interactive element IDs.
const (
	hitNone = iota
	hitRefresh
	hitAutostart
	hitMode
	hitUpdateToggle
	hitLanguage
	hitBluetooth
	hitExit
	hitMinimize
	hitAbout
	hitUpdateButton
	hitAboutBack
	hitRepo
	hitDeviceBase = 100
)

// uiItem is a single layout element: it is both drawn and hit-tested.
type uiItem struct {
	id      int
	kind    uiKind
	rect    RECT
	index   int // device index for uiDeviceRow
	text    string
	value   string // right-hand value for uiValueRow
	checked bool
}

// CustomWindow is a small dark always-on-top window used instead of the
// native tray popup menu when MenuModeCustom is enabled.
type CustomWindow struct {
	app  *App
	hWnd windows.Handle
	dpi  int32

	hFontTitle  windows.Handle
	hFontBody   windows.Handle
	hFontSmall  windows.Handle
	hFontButton windows.Handle
	hFontBig    windows.Handle

	hCursorArrow windows.Handle
	hCursorHand  windows.Handle

	devices       []*bluetooth.Device
	pending       map[string]bool // devices with a connection change in flight
	scroll        int
	hover         int
	about         bool
	refreshing    bool
	trackingMouse bool
}

var globalCustomWindow *CustomWindow

// enableDPIAwareness opts the process into per-monitor DPI awareness (V2)
// when supported, so the custom window renders crisply on high-DPI displays.
func enableDPIAwareness() {
	proc := user32.NewProc("SetProcessDpiAwarenessContext")
	if err := proc.Find(); err != nil {
		return
	}
	const dpiAwarenessContextPerMonitorAwareV2 = ^uintptr(3) // (HANDLE)-4
	proc.Call(dpiAwarenessContextPerMonitorAwareV2)
}

func newCustomWindow(app *App) (*CustomWindow, error) {
	w := &CustomWindow{
		app:          app,
		pending:      make(map[string]bool),
		hCursorArrow: loadCursor(IDC_ARROW),
		hCursorHand:  loadCursor(IDC_HAND),
	}

	className := windows.StringToUTF16Ptr("ToothTrayGoCustomWindowClass")
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		Style:         CS_DROPSHADOW,
		LpfnWndProc:   syscall.NewCallback(customWndProc),
		HInstance:     app.hInstance,
		HIcon:         app.hIcon,
		HCursor:       w.hCursorArrow,
		LpszClassName: className,
	}

	atom, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return nil, fmt.Errorf("RegisterClassEx failed: %v", err)
	}

	hwnd, _, err := procCreateWindowEx.Call(
		WS_EX_TOOLWINDOW|WS_EX_TOPMOST,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("ToothTray"))),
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
	globalCustomWindow = w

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

// s scales a 96-DPI design value to the current window DPI.
func (w *CustomWindow) s(v int32) int32 {
	return int32((int64(v)*int64(w.dpi) + 48) / 96)
}

func (w *CustomWindow) width() int32  { return w.s(380) }
func (w *CustomWindow) height() int32 { return w.s(461) }

// headerButtons returns the info and hide button rectangles in client
// coordinates. They are excluded from the draggable title area.
func (w *CustomWindow) headerButtons(width int32) (info RECT, hide RECT) {
	m := w.s(10)
	hide = RECT{width - m - w.s(24), w.s(7), width - m, w.s(27)}
	info = RECT{hide.Left - w.s(4) - w.s(22), w.s(7), hide.Left - w.s(4), w.s(27)}
	return info, hide
}

// textWidth measures a string in the given font using a screen DC.
func (w *CustomWindow) textWidth(font windows.Handle, text string) int32 {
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
func (w *CustomWindow) pillWidth() int32 {
	s := w.app.tr()
	textW := w.textWidth(w.hFontButton, s.disconnect)
	if other := w.textWidth(w.hFontButton, s.connect); other > textW {
		textW = other
	}
	return textW + w.s(16)
}

func (w *CustomWindow) createFonts() {
	w.deleteFonts()
	w.hFontTitle = createUIFont(-w.s(13), FW_SEMIBOLD)
	w.hFontBody = createUIFont(-w.s(12), FW_NORMAL)
	w.hFontSmall = createUIFont(-w.s(10), FW_NORMAL)
	w.hFontButton = createUIFont(-w.s(11), FW_NORMAL)
	w.hFontBig = createUIFont(-w.s(19), FW_SEMIBOLD)
}

func (w *CustomWindow) deleteFonts() {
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

func (w *CustomWindow) isVisible() bool {
	ret, _, _ := procIsWindowVisible.Call(uintptr(w.hWnd))
	return ret != 0
}

func (w *CustomWindow) invalidate() {
	procInvalidateRect.Call(uintptr(w.hWnd), 0, 0)
}

// Show positions the window above the tray area and displays it.
func (w *CustomWindow) Show() {
	w.about = false

	if w.isVisible() {
		procBringWindowToTop.Call(uintptr(w.hWnd))
		procSetForegroundWindow.Call(uintptr(w.hWnd))
		procSetFocus.Call(uintptr(w.hWnd))
		return
	}

	w.devices = w.app.btManager.GetCachedDevices()
	w.pending = make(map[string]bool)
	w.scroll = 0
	w.hover = hitNone

	var workArea RECT
	procSystemParametersInfo.Call(SPI_GETWORKAREA, 0, uintptr(unsafe.Pointer(&workArea)), 0)
	x := workArea.Right - w.width() - w.s(12)
	y := workArea.Bottom - w.height() - w.s(12)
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
	procBringWindowToTop.Call(uintptr(w.hWnd))
	procSetForegroundWindow.Call(uintptr(w.hWnd))
	procSetFocus.Call(uintptr(w.hWnd))

	w.invalidate()
	w.refreshAsync()
}

// Hide hides the window back to the tray.
func (w *CustomWindow) Hide() {
	procShowWindow.Call(uintptr(w.hWnd), SW_HIDE)
	w.hover = hitNone
	w.trackingMouse = false
}

// Toggle shows the window if hidden, hides it otherwise.
func (w *CustomWindow) Toggle() {
	if w.isVisible() {
		w.Hide()
	} else {
		w.Show()
	}
}

// ShowAbout opens the window in the About view.
func (w *CustomWindow) ShowAbout() {
	if !w.isVisible() {
		w.Show()
	}
	w.about = true
	w.invalidate()
}

// refreshAsync rescans Bluetooth devices in the background and posts
// WM_APP_REFRESH when done, so the UI thread never blocks.
func (w *CustomWindow) refreshAsync() {
	if w.refreshing {
		return
	}
	w.refreshing = true
	go func() {
		_, _ = w.app.btManager.ScanDevices()
		procPostMessage.Call(uintptr(w.hWnd), WM_APP_REFRESH, 0, 0)
	}()
}

func (w *CustomWindow) clampScroll() {
	maxScroll := len(w.devices) - visibleDeviceRows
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

func customWndProc(hWnd windows.Handle, msg uint32, wParam uintptr, lParam uintptr) uintptr {
	if globalCustomWindow != nil && globalCustomWindow.hWnd == hWnd {
		if ret, handled := globalCustomWindow.handleMessage(hWnd, msg, wParam, lParam); handled {
			return ret
		}
	}
	ret, _, _ := procDefWindowProc.Call(uintptr(hWnd), uintptr(msg), wParam, lParam)
	return ret
}

func (w *CustomWindow) handleMessage(hWnd windows.Handle, msg uint32, wParam uintptr, lParam uintptr) (uintptr, bool) {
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
		return 0, true

	case WM_KEYDOWN:
		if wParam == VK_ESCAPE {
			if w.about {
				w.about = false
				w.invalidate()
			} else {
				w.Hide()
			}
		}
		return 0, true

	case WM_ACTIVATE:
		// Settings may have changed outside the window (e.g. autostart).
		w.invalidate()
		return 0, true

	case WM_NCHITTEST:
		var wr RECT
		procGetWindowRect.Call(uintptr(hWnd), uintptr(unsafe.Pointer(&wr)))
		width := wr.Right - wr.Left
		x := int32(int16(lParam&0xFFFF)) - wr.Left
		y := int32(int16((lParam>>16)&0xFFFF)) - wr.Top
		if y >= 0 && y < w.s(34) && x >= 0 && x < width {
			info, hide := w.headerButtons(width)
			if !info.contains(x, y) && !hide.contains(x, y) {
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

	case WM_MOUSEWHEEL:
		if len(w.devices) > visibleDeviceRows {
			if int16((wParam>>16)&0xFFFF) > 0 {
				w.scroll--
			} else {
				w.scroll++
			}
			w.clampScroll()
			w.invalidate()
		}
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

	case WM_APP_REFRESH:
		w.refreshing = false
		w.pending = make(map[string]bool)
		w.devices = w.app.btManager.GetCachedDevices()
		w.clampScroll()
		w.invalidate()
		return 0, true
	}

	return 0, false
}

// layout builds all window elements for the current state. The same list is
// used for painting and for hit-testing, so they can never diverge.
func (w *CustomWindow) layout() []uiItem {
	var rc RECT
	procGetClientRect.Call(uintptr(w.hWnd), uintptr(unsafe.Pointer(&rc)))
	width := rc.Right
	m := w.s(10)

	items := make([]uiItem, 0, 32)

	s := w.app.tr()

	// Title bar (dragging is handled via HTCAPTION).
	items = append(items, uiItem{
		kind: uiTitle,
		rect: RECT{0, 0, width, w.s(34)},
		text: "ToothTray",
	})
	infoRect, hideRect := w.headerButtons(width)
	items = append(items,
		uiItem{id: hitAbout, kind: uiMinimize, rect: infoRect, text: "i"},
		uiItem{id: hitMinimize, kind: uiMinimize, rect: hideRect, text: "×"},
	)

	if w.about {
		return w.aboutLayout(items, width, m)
	}

	// Devices section header.
	secY := w.s(40)
	items = append(items, uiItem{
		kind: uiSectionLabel,
		rect: RECT{m + w.s(2), secY, width - m - w.s(70), secY + w.s(18)},
		text: s.devicesSection,
	})
	items = append(items, uiItem{
		id:   hitRefresh,
		kind: uiRefreshButton,
		rect: RECT{width - m - w.s(64), secY, width - m, secY + w.s(18)},
		text: s.refresh,
	})

	// Device rows.
	devicesTop := w.s(64)
	rowStep := w.s(42)
	rowH := w.s(38)
	for i := 0; i < visibleDeviceRows; i++ {
		idx := w.scroll + i
		if idx >= len(w.devices) {
			break
		}
		y := devicesTop + int32(i)*rowStep
		items = append(items, uiItem{
			id:    hitDeviceBase + idx,
			kind:  uiDeviceRow,
			index: idx,
			rect:  RECT{m, y, width - m, y + rowH},
		})
	}
	if len(w.devices) == 0 {
		items = append(items, uiItem{
			kind: uiPlaceholder,
			rect: RECT{m, devicesTop, width - m, devicesTop + rowH},
			text: s.noDevices,
		})
	}

	// Divider.
	divY := devicesTop + int32(visibleDeviceRows)*rowStep + w.s(5)
	items = append(items, uiItem{kind: uiDivider, rect: RECT{m, divY, width - m, divY + 1}})

	// Settings check rows.
	setY := divY + w.s(6)
	checks := []uiItem{
		{id: hitAutostart, kind: uiCheckRow, text: s.autostartToggle, checked: autostart.IsEnabled()},
		{id: hitMode, kind: uiCheckRow, text: s.customWindowToggle, checked: w.app.cfg.IsCustomMenuEnabled()},
		{id: hitUpdateToggle, kind: uiCheckRow, text: s.updateCheckToggle, checked: w.app.cfg.IsUpdateCheckEnabled()},
		{id: hitLanguage, kind: uiValueRow, text: s.languageLabel, value: w.app.lang().name()},
	}
	for i := range checks {
		y := setY + int32(i)*w.s(26)
		checks[i].rect = RECT{m, y, width - m, y + w.s(24)}
		items = append(items, checks[i])
	}

	// Action buttons.
	btnY := setY + int32(len(checks))*w.s(26) + w.s(6)
	items = append(items, uiItem{
		id:   hitBluetooth,
		kind: uiButton,
		rect: RECT{m, btnY, width - m - w.s(96), btnY + w.s(28)},
		text: s.bluetoothSettings,
	})
	items = append(items, uiItem{
		id:   hitExit,
		kind: uiButton,
		rect: RECT{width - m - w.s(88), btnY, width - m, btnY + w.s(28)},
		text: s.exit,
	})

	// Update footer: version/status text plus a small action button.
	footerY := btnY + w.s(28) + w.s(6)
	items = append(items, uiItem{
		kind: uiUpdateFooter,
		rect: RECT{m + w.s(2), footerY, width - m - w.s(104) - w.s(6), footerY + w.s(22)},
	})
	items = append(items, uiItem{
		id:   hitUpdateButton,
		kind: uiUpdateButton,
		rect: RECT{width - m - w.s(104), footerY, width - m, footerY + w.s(22)},
	})

	return items
}

// aboutLayout builds the About view: app info, credits and a repository link.
func (w *CustomWindow) aboutLayout(items []uiItem, width, m int32) []uiItem {
	s := w.app.tr()
	version := w.app.version
	if version == "" {
		version = "dev"
	}

	items = append(items,
		uiItem{kind: uiAboutTitle, rect: RECT{m + w.s(6), w.s(52), width - m, w.s(78)}, text: "ToothTray"},
		uiItem{kind: uiAboutVersion, rect: RECT{m + w.s(6), w.s(78), width - m, w.s(96)}, text: version},
		uiItem{kind: uiAboutDescription, rect: RECT{m + w.s(6), w.s(110), width - m - w.s(6), w.s(162)}, text: s.aboutDescription},
		uiItem{kind: uiAboutDevelopers, rect: RECT{m + w.s(6), w.s(172), width - m - w.s(6), w.s(190)}, text: s.aboutDevelopers},
		uiItem{kind: uiAboutOriginal, rect: RECT{m + w.s(6), w.s(192), width - m - w.s(6), w.s(210)}, text: s.aboutOriginalIdea},
		uiItem{id: hitRepo, kind: uiAboutRepo, rect: RECT{m + w.s(6), w.s(224), width - m - w.s(6), w.s(242)}, text: s.aboutRepo},
	)

	backY := w.height() - w.s(10) - w.s(28)
	items = append(items, uiItem{
		id:   hitAboutBack,
		kind: uiButton,
		rect: RECT{m, backY, width - m, backY + w.s(28)},
		text: s.aboutBack,
	})

	return items
}

func (w *CustomWindow) itemAt(x, y int32) int {
	for _, it := range w.layout() {
		if it.id != hitNone && it.rect.contains(x, y) {
			return it.id
		}
	}
	return hitNone
}

func (w *CustomWindow) onClick(x, y int32) {
	it := w.itemAt(x, y)

	switch {
	case it == hitNone:
		return

	case it == hitMinimize:
		w.Hide()

	case it == hitAbout:
		w.about = !w.about
		w.invalidate()

	case it == hitAboutBack:
		w.about = false
		w.invalidate()

	case it == hitRepo:
		w.app.openURL(update.RepoURL)

	case it == hitRefresh:
		w.refreshAsync()

	case it == hitAutostart:
		_ = autostart.SetEnabled(!autostart.IsEnabled())
		w.invalidate()

	case it == hitMode:
		if w.app.cfg.IsCustomMenuEnabled() {
			w.app.setMenuMode(config.MenuModeNative)
		} else {
			w.app.setMenuMode(config.MenuModeCustom)
		}
		w.invalidate()

	case it == hitLanguage:
		if w.app.lang() == langRU {
			w.app.setLanguage("en")
		} else {
			w.app.setLanguage("ru")
		}
		w.invalidate()

	case it == hitUpdateToggle:
		enabled := !w.app.cfg.IsUpdateCheckEnabled()
		_ = w.app.cfg.SetUpdateCheckEnabled(enabled)
		if enabled {
			w.app.checkForUpdatesAsync()
		}
		w.invalidate()

	case it == hitUpdateButton:
		switch w.app.updateSnapshot().status {
		case updateAvailable:
			w.app.openReleasesPage()
		case updateChecking:
			// A check is already in progress.
		default:
			w.app.checkForUpdatesAsync()
		}
		w.invalidate()

	case it == hitBluetooth:
		w.app.openURL("ms-settings:bluetooth")
		// Get out of the way of the system settings window.
		w.Hide()

	case it == hitExit:
		procDestroyWindow.Call(uintptr(w.app.hWnd))

	case it >= hitDeviceBase && it < hitDeviceBase+len(w.devices):
		w.connectDevice(it - hitDeviceBase)
	}
}

func (w *CustomWindow) connectDevice(idx int) {
	dev := w.devices[idx]
	if w.pending[dev.AddressStr] {
		return
	}

	w.pending[dev.AddressStr] = true
	w.invalidate()

	w.app.toggleDeviceAsync(dev, func() {
		procPostMessage.Call(uintptr(w.hWnd), WM_APP_REFRESH, 0, 0)
	})
}

// paint renders the window into a memory buffer first to avoid flicker.
func (w *CustomWindow) paint(hdc windows.Handle) {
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

func (w *CustomWindow) drawText(hdc windows.Handle, text string, rc RECT, font windows.Handle, color uint32, flags uint32) {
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

func (w *CustomWindow) drawItem(hdc windows.Handle, it uiItem) {
	switch it.kind {
	case uiTitle:
		rc := it.rect
		rc.Left += w.s(12)
		w.drawText(hdc, it.text, rc, w.hFontTitle, colText, DT_LEFT|DT_VCENTER|DT_SINGLELINE)

	case uiSectionLabel:
		rc := it.rect
		rc.Left += w.s(2)
		w.drawText(hdc, it.text, rc, w.hFontSmall, colSubtext, DT_LEFT|DT_VCENTER|DT_SINGLELINE)

	case uiRefreshButton:
		color := colSubtext
		if w.hover == it.id && !w.refreshing {
			color = colText
		}
		w.drawText(hdc, it.text, it.rect, w.hFontSmall, color, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)

	case uiDivider:
		fillRectColor(hdc, it.rect, colBorder)

	case uiPlaceholder:
		w.drawText(hdc, it.text, it.rect, w.hFontBody, colSubtext, DT_CENTER|DT_VCENTER|DT_SINGLELINE)

	case uiDeviceRow:
		w.drawDeviceRow(hdc, it)

	case uiCheckRow:
		w.drawCheckRow(hdc, it)

	case uiValueRow:
		w.drawValueRow(hdc, it)

	case uiAboutTitle:
		w.drawText(hdc, it.text, it.rect, w.hFontBig, colText, DT_LEFT|DT_VCENTER|DT_SINGLELINE)

	case uiAboutVersion:
		w.drawText(hdc, it.text, it.rect, w.hFontSmall, colSubtext, DT_LEFT|DT_VCENTER|DT_SINGLELINE)

	case uiAboutDescription:
		w.drawText(hdc, it.text, it.rect, w.hFontBody, colSubtext, DT_LEFT|DT_WORDBREAK)

	case uiAboutDevelopers, uiAboutOriginal:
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

	case uiButton:
		w.drawButton(hdc, it)

	case uiMinimize:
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
	}
}

func (w *CustomWindow) drawDeviceRow(hdc windows.Handle, it uiItem) {
	if it.index < 0 || it.index >= len(w.devices) {
		return
	}
	dev := w.devices[it.index]
	isPending := w.pending[dev.AddressStr]
	s := w.app.tr()

	bg := colCard
	if w.hover == it.id {
		bg = colCardHover
	}
	roundRectColor(hdc, it.rect, w.s(4), bg, bg)

	// Status dot.
	dotSize := w.s(6)
	dotX := it.rect.Left + w.s(12)
	dotY := (it.rect.Top+it.rect.Bottom)/2 - dotSize/2
	dotColor := colSubtext
	if isPending {
		dotColor = colText
	} else if dev.Connected {
		dotColor = colGreen
	}
	roundRectColor(hdc, RECT{dotX, dotY, dotX + dotSize, dotY + dotSize}, dotSize, dotColor, dotColor)

	// Action pill, sized to its text so labels never overflow.
	pillW := w.pillWidth()
	pillH := w.s(20)
	pill := RECT{
		it.rect.Right - w.s(8) - pillW,
		(it.rect.Top + it.rect.Bottom - pillH) / 2,
		it.rect.Right - w.s(8),
		(it.rect.Top + it.rect.Bottom + pillH) / 2,
	}
	pillText := s.connect
	pillColor := colText
	if isPending {
		pillText = "…"
		pillColor = colSubtext
	} else if dev.Connected {
		pillText = s.disconnect
		pillColor = colRed
	}
	roundRectColor(hdc, pill, w.s(4), colBg, pillColor)
	w.drawText(hdc, pillText, pill, w.hFontButton, pillColor, DT_CENTER|DT_VCENTER|DT_SINGLELINE)

	// Device name.
	name := dev.Name
	if name == "" {
		name = dev.AddressStr
	}
	nameRect := RECT{
		it.rect.Left + w.s(24),
		it.rect.Top + w.s(2),
		pill.Left - w.s(6),
		it.rect.Top + w.s(19),
	}
	w.drawText(hdc, name, nameRect, w.hFontBody, colText, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	// Connection state.
	status := s.disconnected
	statusColor := colSubtext
	if isPending {
		if dev.Connected {
			status = s.disconnecting
		} else {
			status = s.connecting
		}
		statusColor = colText
	} else if dev.Connected {
		status = s.connected
		statusColor = colGreen
	}
	statusRect := RECT{
		it.rect.Left + w.s(24),
		it.rect.Top + w.s(18),
		pill.Left - w.s(6),
		it.rect.Bottom - w.s(2),
	}
	w.drawText(hdc, status, statusRect, w.hFontSmall, statusColor, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
}

func (w *CustomWindow) drawCheckRow(hdc windows.Handle, it uiItem) {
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

// drawValueRow draws a settings row with a value pill on the right.
func (w *CustomWindow) drawValueRow(hdc windows.Handle, it uiItem) {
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

func (w *CustomWindow) drawButton(hdc windows.Handle, it uiItem) {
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
}

func (w *CustomWindow) drawUpdateButton(hdc windows.Handle, it uiItem) {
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
