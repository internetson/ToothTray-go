package tray

import (
	"sort"
	"strings"

	"github.com/internetson/ToothTray-go/pkg/bluetooth"

	"golang.org/x/sys/windows"
)

const visibleDeviceRows = 5

// sortedDevices returns the visible device list ordered as: pinned first,
// then connected, then alphabetically. Devices hidden by the user are
// filtered out unless hidden devices are being shown.
func (w *uiWindow) sortedDevices() []*bluetooth.Device {
	showHidden := w.app.showHidden
	list := make([]*bluetooth.Device, 0, len(w.devices))
	for _, d := range w.devices {
		if !showHidden && w.app.cfg.GetDeviceOptions(d.AddressStr).Hidden {
			continue
		}
		list = append(list, d)
	}
	sort.SliceStable(list, func(i, j int) bool {
		pi := w.app.cfg.GetDeviceOptions(list[i].AddressStr).Pinned
		pj := w.app.cfg.GetDeviceOptions(list[j].AddressStr).Pinned
		if pi != pj {
			return pi
		}
		if list[i].Connected != list[j].Connected {
			return list[i].Connected
		}
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
	return list
}

// refreshAsync rescans Bluetooth devices in the background and posts
// WM_APP_REFRESH when done, so the UI thread never blocks.
func (w *uiWindow) refreshAsync() {
	if w.refreshing {
		return
	}
	w.refreshing = true
	go func() {
		_, _ = w.app.btManager.ScanDevices()
		procPostMessage.Call(uintptr(w.hWnd), WM_APP_REFRESH, 0, 0)
	}()
}

func (w *uiWindow) reloadDevices() {
	w.refreshing = false
	w.pending = make(map[string]bool)
	w.devices = w.app.btManager.GetCachedDevices()
	w.clampScroll()
	w.invalidate()
}

func (w *uiWindow) mainLayout() []uiItem {
	width := w.width()
	m := w.s(10)
	s := w.app.tr()

	items := make([]uiItem, 0, 32)

	// Title bar (dragging is handled via HTCAPTION).
	items = append(items,
		uiItem{kind: uiTitle, rect: RECT{0, 0, width, w.s(34)}, text: AppName},
		uiItem{id: hitClose, kind: uiIconButton, rect: w.closeButtonRect(), text: "×"},
	)

	// Section header: device list controls or discovery controls.
	secY := w.s(40)
	if w.discovering {
		items = append(items,
			uiItem{kind: uiSectionLabel, rect: RECT{m + w.s(2), secY, width - m - w.s(56), secY + w.s(18)}, text: s.searching},
			uiItem{id: hitStopDiscovery, kind: uiTextButton, rect: RECT{width - m - w.s(50), secY, width - m, secY + w.s(18)}, text: s.stop},
		)
	} else {
		items = append(items,
			uiItem{kind: uiSectionLabel, rect: RECT{m + w.s(2), secY, width - m - w.s(140), secY + w.s(18)}, text: s.devicesSection},
			uiItem{id: hitRefresh, kind: uiTextButton, rect: RECT{width - m - w.s(134), secY, width - m - w.s(70), secY + w.s(18)}, text: s.refresh, disabled: w.refreshing},
			uiItem{id: hitAddDevice, kind: uiTextButton, rect: RECT{width - m - w.s(64), secY, width - m, secY + w.s(18)}, text: s.addDevice},
		)
	}

	// Rows.
	rowsTop := w.s(64)
	rowStep := w.s(42)
	rowH := w.s(38)

	if w.discovering {
		for i := 0; i < visibleDeviceRows; i++ {
			idx := w.scroll + i
			if idx >= len(w.discovered) {
				break
			}
			y := rowsTop + int32(i)*rowStep
			items = append(items, uiItem{
				id:    hitDiscoveryBase + idx,
				kind:  uiDiscoveryRow,
				index: idx,
				rect:  RECT{m, y, width - m, y + rowH},
			})
		}
		if len(w.discovered) == 0 {
			items = append(items, uiItem{
				kind: uiPlaceholder,
				rect: RECT{m, rowsTop, width - m, rowsTop + rowH},
				text: s.searching,
			})
		}
	} else {
		devices := w.sortedDevices()
		for i := 0; i < visibleDeviceRows; i++ {
			idx := w.scroll + i
			if idx >= len(devices) {
				break
			}
			y := rowsTop + int32(i)*rowStep
			items = append(items, uiItem{
				id:    hitDeviceBase + idx,
				kind:  uiDeviceRow,
				index: idx,
				rect:  RECT{m, y, width - m, y + rowH},
			})
		}
		if len(devices) == 0 {
			items = append(items, uiItem{
				kind: uiPlaceholder,
				rect: RECT{m, rowsTop, width - m, rowsTop + rowH},
				text: s.noDevices,
			})
		}
	}

	// Status line (last action result / discovery errors).
	status := w.statusText
	if w.discoveryErr != "" {
		status = w.discoveryErr
	}
	items = append(items, uiItem{
		kind: uiSectionLabel,
		rect: RECT{m + w.s(2), w.s(280), width - m, w.s(294)},
		text: status,
	})

	// Settings button.
	btnY := w.s(298)
	items = append(items, uiItem{
		id:   hitOpenSettings,
		kind: uiButton,
		rect: RECT{m, btnY, width - m, btnY + w.s(28)},
		text: s.settings,
	})

	// Context menu overlay.
	if w.ctx != nil {
		items = w.ctxLayout(items)
	}

	return items
}

func (w *uiWindow) mainClick(id int) {
	switch {
	case id == hitClose:
		w.Hide()
	case id == hitRefresh:
		w.refreshAsync()
	case id == hitAddDevice:
		w.startDiscovery()
	case id == hitStopDiscovery:
		w.stopDiscovery()
	case id == hitOpenSettings:
		w.app.showSettingsWindow()
	case id >= hitDeviceBase && id < hitDiscoveryBase:
		w.connectDevice(id-hitDeviceBase, true)
	case id >= hitDiscoveryBase && id < hitCtxBase:
		w.pairDevice(id - hitDiscoveryBase)
	}
}

func (w *uiWindow) mainRightClick(x, y int32) {
	devices := w.sortedDevices()
	for _, it := range w.layout() {
		if it.kind != uiDeviceRow {
			continue
		}
		if !it.rect.contains(x, y) || it.index >= len(devices) {
			continue
		}
		w.openCtxMenu(devices[it.index], x, y)
		w.invalidate()
		return
	}
}

// connectDevice toggles a device from the main window. manual is true for
// user-initiated actions (auto-hide applies to successful manual connects).
func (w *uiWindow) connectDevice(idx int, manual bool) {
	devices := w.sortedDevices()
	if idx < 0 || idx >= len(devices) {
		return
	}
	dev := devices[idx]
	if w.pending[dev.AddressStr] {
		return
	}

	w.pending[dev.AddressStr] = true
	w.invalidate()

	wasConnected := dev.Connected
	w.app.toggleDeviceAsync(dev, func(connected bool) {
		if manual && !wasConnected && connected && w.app.cfg.IsAutoHideEnabled() {
			procPostMessage.Call(uintptr(w.hWnd), WM_APP_AUTOHIDE, 0, 0)
		}
	})
}

func (w *uiWindow) startDiscovery() {
	if w.discovery != nil {
		return
	}
	hwnd := w.hWnd
	w.discovering = true
	w.discovered = nil
	w.scroll = 0
	w.discoveryErr = ""
	w.discovery = bluetooth.StartDiscovery(func() {
		procPostMessage.Call(uintptr(hwnd), WM_APP_DISCOVERY, 0, 0)
	})
	w.invalidate()
}

func (w *uiWindow) stopDiscovery() {
	if w.discovery != nil {
		w.discovery.Stop()
		w.discovery = nil
	}
	w.discovering = false
	w.discovered = nil
	w.scroll = 0
	w.invalidate()
}

func (w *uiWindow) onDiscoveryUpdate() {
	if w.discovery == nil {
		return
	}
	w.discovered = w.discovery.Snapshot()
	w.invalidate()
}

func (w *uiWindow) pairDevice(idx int) {
	if w.pairingAddr != 0 || idx < 0 || idx >= len(w.discovered) {
		return
	}
	dev := w.discovered[idx]
	if dev.Authenticated {
		return
	}

	w.pairingAddr = dev.Address
	w.discoveryErr = ""
	w.invalidate()

	ch := w.pairCh
	hwnd := w.hWnd
	go func() {
		err := bluetooth.PairDevice(uintptr(hwnd), &dev)
		ch <- pairResult{addr: dev.Address, err: err}
		procPostMessage.Call(uintptr(hwnd), WM_APP_PAIR_DONE, 0, 0)
	}()
}

func (w *uiWindow) onPairDone() {
	select {
	case res := <-w.pairCh:
		w.pairingAddr = 0
		if res.err != nil {
			logf("pair 0x%x: %v", res.addr, res.err)
			w.discoveryErr = w.app.tr().pairFailed
		} else {
			w.discoveryErr = ""
			go func() {
				_, _ = w.app.btManager.ScanDevices()
				procPostMessage.Call(uintptr(w.hWnd), WM_APP_REFRESH, 0, 0)
			}()
		}
	default:
	}
	w.invalidate()
}

func (w *uiWindow) drawDeviceRow(hdc windows.Handle, it uiItem) {
	devices := w.sortedDevices()
	if it.index < 0 || it.index >= len(devices) {
		return
	}
	dev := devices[it.index]
	isPending := w.pending[dev.AddressStr]
	opts := w.app.cfg.GetDeviceOptions(dev.AddressStr)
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
	if opts.Hidden {
		pillColor = colSubtext
	}
	roundRectColor(hdc, pill, w.s(4), colBg, pillColor)
	w.drawText(hdc, pillText, pill, w.hFontButton, pillColor, DT_CENTER|DT_VCENTER|DT_SINGLELINE)

	// Device name (with pin marker).
	name := dev.Name
	if name == "" {
		name = dev.AddressStr
	}
	if opts.Pinned {
		name = "★ " + name
	}
	nameRect := RECT{
		it.rect.Left + w.s(24),
		it.rect.Top + w.s(2),
		pill.Left - w.s(6),
		it.rect.Top + w.s(19),
	}
	nameColor := colText
	if opts.Hidden {
		nameColor = colSubtext
	}
	w.drawText(hdc, name, nameRect, w.hFontBody, nameColor, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	// Connection state (+ badges).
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
	if opts.AutoConnect {
		status += " · " + s.autoConnectBadge
	}
	statusRect := RECT{
		it.rect.Left + w.s(24),
		it.rect.Top + w.s(18),
		pill.Left - w.s(6),
		it.rect.Bottom - w.s(2),
	}
	w.drawText(hdc, status, statusRect, w.hFontSmall, statusColor, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
}

func (w *uiWindow) drawDiscoveryRow(hdc windows.Handle, it uiItem) {
	if it.index < 0 || it.index >= len(w.discovered) {
		return
	}
	dev := w.discovered[it.index]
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
	if dev.Connected {
		dotColor = colGreen
	}
	roundRectColor(hdc, RECT{dotX, dotY, dotX + dotSize, dotY + dotSize}, dotSize, dotColor, dotColor)

	// Action pill.
	pillText := s.pair
	pillColor := colText
	if w.pairingAddr == dev.Address {
		pillText = "…"
		pillColor = colSubtext
	}
	pillW := w.pillWidthFor(s.pair)
	pillH := w.s(20)
	pill := RECT{
		it.rect.Right - w.s(8) - pillW,
		(it.rect.Top + it.rect.Bottom - pillH) / 2,
		it.rect.Right - w.s(8),
		(it.rect.Top + it.rect.Bottom + pillH) / 2,
	}
	roundRectColor(hdc, pill, w.s(4), colBg, pillColor)
	w.drawText(hdc, pillText, pill, w.hFontButton, pillColor, DT_CENTER|DT_VCENTER|DT_SINGLELINE)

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

	statusRect := RECT{
		it.rect.Left + w.s(24),
		it.rect.Top + w.s(18),
		pill.Left - w.s(6),
		it.rect.Bottom - w.s(2),
	}
	w.drawText(hdc, dev.AddressStr, statusRect, w.hFontSmall, colSubtext, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
}
