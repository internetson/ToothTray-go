package bluetooth

import (
	"fmt"
	"runtime"
	"sort"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procBluetoothAuthenticateDeviceEx = bthprops.NewProc("BluetoothAuthenticateDeviceEx")
	procBluetoothAuthenticateDevice   = bthprops.NewProc("BluetoothAuthenticateDevice")
	procBluetoothRemoveDevice         = bthprops.NewProc("BluetoothRemoveDevice")
	procBluetoothFindFirstRadio       = bthprops.NewProc("BluetoothFindFirstRadio")
	procBluetoothFindRadioClose       = bthprops.NewProc("BluetoothFindRadioClose")
)

type BLUETOOTH_FIND_RADIO_PARAMS struct {
	dwSize uint32
}

// DiscoveredDevice describes a Bluetooth device found during an inquiry.
type DiscoveredDevice struct {
	Name          string
	Address       uint64
	AddressStr    string
	Connected     bool
	Remembered    bool
	Authenticated bool
	RawInfo       BLUETOOTH_DEVICE_INFO
}

// Discovery continuously scans for nearby Bluetooth devices until stopped.
// The callback is invoked (from the scan goroutine) after every inquiry round.
type Discovery struct {
	mu       sync.Mutex
	devices  map[uint64]DiscoveredDevice
	stopped  bool
	stopCh   chan struct{}
	onUpdate func()
}

// StartDiscovery begins scanning in the background.
func StartDiscovery(onUpdate func()) *Discovery {
	d := &Discovery{
		devices:  make(map[uint64]DiscoveredDevice),
		stopCh:   make(chan struct{}),
		onUpdate: onUpdate,
	}
	go d.run()
	return d
}

// Stop halts the scan. The current inquiry round (a few seconds) finishes in
// the background and no further updates are delivered.
func (d *Discovery) Stop() {
	d.mu.Lock()
	if !d.stopped {
		d.stopped = true
		close(d.stopCh)
	}
	d.mu.Unlock()
}

// Snapshot returns the currently known devices, sorted for the UI: devices
// that still need pairing first, then by name.
func (d *Discovery) Snapshot() []DiscoveredDevice {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	list := make([]DiscoveredDevice, 0, len(d.devices))
	for _, dev := range d.devices {
		// Already paired devices live in the main device list; the search
		// view only shows devices that still need pairing.
		if dev.Authenticated {
			continue
		}
		list = append(list, dev)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Authenticated != list[j].Authenticated {
			return !list[i].Authenticated
		}
		return list[i].Name < list[j].Name
	})
	return list
}

func (d *Discovery) run() {
	for {
		d.scanRound()

		select {
		case <-d.stopCh:
			return
		case <-time.After(time.Second):
		}
	}
}

func (d *Discovery) scanRound() {
	var searchParams BLUETOOTH_DEVICE_SEARCH_PARAMS
	searchParams.dwSize = uint32(unsafe.Sizeof(searchParams))
	searchParams.fReturnAuthenticated = 1
	searchParams.fReturnRemembered = 1
	searchParams.fReturnUnknown = 1
	searchParams.fReturnConnected = 1
	searchParams.fIssueInquiry = 1
	searchParams.cTimeoutMultiplier = 4 // ~5 seconds of inquiry
	searchParams.hRadio = 0

	var devInfo BLUETOOTH_DEVICE_INFO
	devInfo.dwSize = uint32(unsafe.Sizeof(devInfo))

	hFind, _, _ := procBluetoothFindFirstDev.Call(
		uintptr(unsafe.Pointer(&searchParams)),
		uintptr(unsafe.Pointer(&devInfo)),
	)
	if hFind == 0 {
		return // no radio or no devices
	}
	defer procBluetoothFindDevClose.Call(hFind)

	d.mu.Lock()
	for {
		name := syscall.UTF16ToString(devInfo.szName[:])
		if name == "" {
			name = fmt.Sprintf("%012X", devInfo.Address)
		}
		d.devices[devInfo.Address] = DiscoveredDevice{
			Name:          name,
			Address:       devInfo.Address,
			AddressStr:    fmt.Sprintf("%012X", devInfo.Address),
			Connected:     devInfo.fConnected != 0,
			Remembered:    devInfo.fRemembered != 0,
			Authenticated: devInfo.fAuthenticated != 0,
			RawInfo:       devInfo,
		}

		devInfo.dwSize = uint32(unsafe.Sizeof(devInfo))
		next, _, _ := procBluetoothFindNextDev.Call(hFind, uintptr(unsafe.Pointer(&devInfo)))
		if next == 0 {
			break
		}
	}
	stopped := d.stopped
	callback := d.onUpdate
	d.mu.Unlock()

	if !stopped && callback != nil {
		callback()
	}
}

// firstRadio returns the first Bluetooth radio handle and a cleanup func.
func firstRadio() (windows.Handle, func()) {
	params := BLUETOOTH_FIND_RADIO_PARAMS{dwSize: uint32(unsafe.Sizeof(BLUETOOTH_FIND_RADIO_PARAMS{}))}
	var radio windows.Handle
	hFind, _, _ := procBluetoothFindFirstRadio.Call(
		uintptr(unsafe.Pointer(&params)),
		uintptr(unsafe.Pointer(&radio)),
	)
	if hFind == 0 {
		return 0, func() {}
	}
	return radio, func() { procBluetoothFindRadioClose.Call(hFind) }
}

// PairDevice asks Windows to pair a discovered device. hwnd is the owner of
// the system pairing UI. The call blocks until the user finishes the Windows
// pairing flow, so run it on a background goroutine.
func PairDevice(hwnd uintptr, dev *DiscoveredDevice) error {
	if dev == nil {
		return fmt.Errorf("no device")
	}

	// The pairing UI relies on COM; give this goroutine its own STA.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	_ = windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED)
	defer windows.CoUninitialize()

	info := dev.RawInfo
	info.dwSize = uint32(unsafe.Sizeof(info))

	// A half-remembered device (stale pairing key) blocks a fresh pairing;
	// clear it first, like the manual "remove device" workaround.
	if info.fRemembered != 0 {
		addr := dev.Address
		_, _, _ = procBluetoothRemoveDevice.Call(uintptr(unsafe.Pointer(&addr)))
	}

	radio, closeRadio := firstRadio()
	defer closeRadio()

	ret, _, _ := procBluetoothAuthenticateDeviceEx.Call(
		hwnd,
		uintptr(radio),
		uintptr(unsafe.Pointer(&info)),
		0,
		0,
	)
	if ret == 0 {
		return nil
	}

	// Fallback for stacks that reject Ex without out-of-band data.
	ret2, _, _ := procBluetoothAuthenticateDevice.Call(
		hwnd,
		uintptr(radio),
		uintptr(unsafe.Pointer(&info)),
		0,
		0,
	)
	if ret2 == 0 {
		return nil
	}

	return fmt.Errorf("pairing failed: 0x%x (legacy: 0x%x)", ret, ret2)
}

// RemoveDevice unpairs a Bluetooth device from Windows.
func RemoveDevice(address uint64) error {
	addr := address
	ret, _, _ := procBluetoothRemoveDevice.Call(uintptr(unsafe.Pointer(&addr)))
	if ret != 0 {
		return fmt.Errorf("BluetoothRemoveDevice failed: 0x%x", ret)
	}
	return nil
}
