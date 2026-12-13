package tray

import (
	"github.com/internetson/ToothTray-go/pkg/bluetooth"
	"github.com/internetson/ToothTray-go/pkg/config"

	"golang.org/x/sys/windows"
)

// Context menu actions.
const (
	ctxActionNone = iota
	ctxActionPin
	ctxActionAutoConnect
	ctxActionToggle
	ctxActionReset
	ctxActionHide
	ctxActionForget
)

type ctxMenuItem struct {
	action  int
	label   string
	checked bool
	divider bool
	danger  bool
}

// ctxMenu is the per-device context menu drawn on top of the main window.
type ctxMenu struct {
	device *bluetooth.Device
	items  []ctxMenuItem
	origin POINT
}

// openCtxMenu prepares the context menu for a device at client coordinates.
func (w *uiWindow) openCtxMenu(dev *bluetooth.Device, x, y int32) {
	s := w.app.tr()
	opts := w.app.cfg.GetDeviceOptions(dev.AddressStr)

	pinLabel := s.pin
	if opts.Pinned {
		pinLabel = s.unpin
	}

	hideLabel := s.ctxHide
	if opts.Hidden {
		hideLabel = s.ctxShow
	}

	connectLabel := s.connect
	if dev.Connected {
		connectLabel = s.disconnect
	}

	w.ctx = &ctxMenu{
		device: dev,
		origin: POINT{X: x, Y: y},
		items: []ctxMenuItem{
			{action: ctxActionPin, label: pinLabel},
			{action: ctxActionAutoConnect, label: s.ctxAutoConnect, checked: opts.AutoConnect},
			{action: ctxActionToggle, label: connectLabel},
			{action: ctxActionReset, label: s.ctxReset},
			{divider: true},
			{action: ctxActionHide, label: hideLabel},
			{action: ctxActionForget, label: s.ctxForget, danger: true},
		},
	}
}

// ctxGeometry computes the menu card and item rectangles in client space.
func (w *uiWindow) ctxGeometry() (RECT, []RECT) {
	if w.ctx == nil {
		return RECT{}, nil
	}

	m := w.s(4)
	pad := w.s(4)
	itemH := w.s(24)
	divH := w.s(7)
	menuW := w.s(196)

	h := pad * 2
	for _, it := range w.ctx.items {
		if it.divider {
			h += divH
		} else {
			h += itemH
		}
	}

	x := w.ctx.origin.X
	y := w.ctx.origin.Y
	if x+menuW > w.width()-m {
		x = w.width() - m - menuW
	}
	if x < m {
		x = m
	}
	if y+h > w.height()-m {
		y = w.height() - m - h
	}
	if y < m {
		y = m
	}

	card := RECT{x, y, x + menuW, y + h}
	rects := make([]RECT, len(w.ctx.items))

	curY := y + pad
	for i, it := range w.ctx.items {
		if it.divider {
			rects[i] = RECT{x + w.s(8), curY + divH/2, x + menuW - w.s(8), curY + divH/2 + 1}
			curY += divH
			continue
		}
		rects[i] = RECT{x + pad, curY, x + menuW - pad, curY + itemH}
		curY += itemH
	}

	return card, rects
}

// ctxLayout appends the context menu elements to the base layout.
func (w *uiWindow) ctxLayout(base []uiItem) []uiItem {
	card, rects := w.ctxGeometry()
	if w.ctx == nil {
		return base
	}

	out := append(base, uiItem{kind: uiCtxCard, rect: card})
	for i, it := range w.ctx.items {
		if it.divider {
			out = append(out, uiItem{kind: uiCtxDivider, rect: rects[i]})
			continue
		}
		out = append(out, uiItem{
			id:      hitCtxBase + i,
			kind:    uiCtxItem,
			rect:    rects[i],
			index:   i,
			text:    it.label,
			checked: it.checked,
			danger:  it.danger,
		})
	}
	return out
}

// handleCtxClick runs the context menu action under the cursor, or closes
// the menu when the click is outside it. Returns true when the click was
// consumed.
func (w *uiWindow) handleCtxClick(x, y int32) bool {
	if w.ctx == nil {
		return false
	}

	card, rects := w.ctxGeometry()
	if !card.contains(x, y) {
		w.ctx = nil
		w.invalidate()
		return true
	}

	for i, r := range rects {
		if !r.contains(x, y) || w.ctx.items[i].divider {
			continue
		}
		w.runCtxAction(w.ctx.items[i].action)
		return true
	}
	return true
}

func (w *uiWindow) runCtxAction(action int) {
	if w.ctx == nil || w.ctx.device == nil {
		return
	}
	dev := w.ctx.device
	w.ctx = nil

	switch action {
	case ctxActionPin:
		_ = w.app.cfg.UpdateDeviceOptions(dev.AddressStr, func(o *config.DeviceOptions) {
			o.Pinned = !o.Pinned
		})

	case ctxActionAutoConnect:
		_ = w.app.cfg.UpdateDeviceOptions(dev.AddressStr, func(o *config.DeviceOptions) {
			o.AutoConnect = !o.AutoConnect
		})

	case ctxActionToggle:
		for i, d := range w.sortedDevices() {
			if d.AddressStr == dev.AddressStr {
				w.connectDevice(i, true)
				break
			}
		}

	case ctxActionReset:
		w.resetDevice(dev)

	case ctxActionHide:
		_ = w.app.cfg.UpdateDeviceOptions(dev.AddressStr, func(o *config.DeviceOptions) {
			o.Hidden = !o.Hidden
		})

	case ctxActionForget:
		if err := bluetooth.RemoveDevice(dev.Address); err != nil {
			logf("forget %s: %v", dev.AddressStr, err)
			w.statusText = err.Error()
		} else {
			w.statusText = ""
			w.refreshAsync()
		}
	}

	w.invalidate()
}

// resetDevice toggles services and restarts device nodes in the background.
func (w *uiWindow) resetDevice(dev *bluetooth.Device) {
	w.statusText = w.app.tr().resetRunning
	w.invalidate()

	rawInfo := dev.RawInfo
	addressStr := dev.AddressStr
	hwnd := w.hWnd
	ch := w.resetCh

	go func() {
		err := bluetooth.ResetDeviceConnection(&rawInfo, addressStr, logf)
		if err != nil {
			logf("reset %s: %v", addressStr, err)
		}
		ch <- err
		procPostMessage.Call(uintptr(hwnd), WM_APP_RESET_DONE, 0, 0)
	}()
}

func (w *uiWindow) onResetDone() {
	select {
	case err := <-w.resetCh:
		s := w.app.tr()
		if err != nil {
			w.statusText = s.resetFailed
		} else {
			w.statusText = s.resetDone
		}
	default:
	}
	w.refreshAsync()
	w.invalidate()
}

func (w *uiWindow) drawCtxItem(hdc windows.Handle, it uiItem) {
	if w.hover == it.id {
		roundRectColor(hdc, it.rect, w.s(4), colCardHover, colCardHover)
	}

	textColor := colText
	if it.danger {
		textColor = colRed
	}

	textRect := RECT{it.rect.Left + w.s(8), it.rect.Top, it.rect.Right - w.s(8), it.rect.Bottom}
	w.drawText(hdc, it.text, textRect, w.hFontBody, textColor, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	if it.checked {
		checkRect := RECT{it.rect.Right - w.s(22), it.rect.Top, it.rect.Right - w.s(8), it.rect.Bottom}
		w.drawText(hdc, "✓", checkRect, w.hFontButton, colText, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)
	}
}
