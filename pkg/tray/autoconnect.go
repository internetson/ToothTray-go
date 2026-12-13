package tray

import (
	"time"

	"github.com/internetson/ToothTray-go/pkg/bluetooth"
	"github.com/internetson/ToothTray-go/pkg/config"
)

const (
	// ID_AUTOCONNECT_TIMER drives watchdog reconnects.
	ID_AUTOCONNECT_TIMER = 2

	// autoConnectEventAttempts limits retries in "on event" mode.
	autoConnectEventAttempts = 3
	// autoConnectRetryDelay is the pause between retries.
	autoConnectRetryDelay = 10 * time.Second
	// autoConnectWatchdogInterval is how often the watchdog re-checks.
	autoConnectWatchdogInterval = 30 * time.Second
)

// claimAutoConnect marks a device as busy; it returns false when another
// attempt is already running.
func (a *App) claimAutoConnect(addr string) bool {
	a.autoMu.Lock()
	defer a.autoMu.Unlock()
	if a.autoBusy[addr] {
		return false
	}
	a.autoBusy[addr] = true
	return true
}

func (a *App) releaseAutoConnect(addr string) {
	a.autoMu.Lock()
	delete(a.autoBusy, addr)
	a.autoMu.Unlock()
}

// autoConnectTick starts connection attempts for flagged devices.
func (a *App) autoConnectTick() {
	attempts := 1
	if a.cfg.GetAutoConnectMode() == config.AutoConnectOnEvent {
		attempts = autoConnectEventAttempts
	}

	for _, dev := range a.btManager.GetCachedDevices() {
		opts := a.cfg.GetDeviceOptions(dev.AddressStr)
		if !opts.AutoConnect || opts.Hidden || dev.Connected {
			continue
		}
		if !a.claimAutoConnect(dev.AddressStr) {
			continue
		}
		go a.autoConnectDevice(dev, attempts)
	}
}

func (a *App) autoConnectDevice(dev *bluetooth.Device, attempts int) {
	defer a.releaseAutoConnect(dev.AddressStr)

	current := dev
	for i := 0; i < attempts; i++ {
		if current.Connected {
			return
		}
		if _, err := a.btManager.ToggleConnection(current); err != nil {
			logf("auto-connect %s: %v", dev.AddressStr, err)
		}

		// Wait up to 6 seconds for the connection to settle.
		connected := false
		for j := 0; j < 6; j++ {
			time.Sleep(time.Second)
			list, _ := a.btManager.ScanDevices()
			next := findDeviceByAddr(list, dev.AddressStr)
			if next == nil {
				break
			}
			current = next
			if current.Connected {
				connected = true
				break
			}
		}
		if connected {
			a.notifyDeviceRefresh()
			return
		}

		if i < attempts-1 {
			time.Sleep(autoConnectRetryDelay)
		}
	}
}

func findDeviceByAddr(list []*bluetooth.Device, addr string) *bluetooth.Device {
	for _, d := range list {
		if d.AddressStr == addr {
			return d
		}
	}
	return nil
}

// notifyDeviceRefresh asks open windows to reload their device lists.
func (a *App) notifyDeviceRefresh() {
	if a.mainWindow != nil {
		procPostMessage.Call(uintptr(a.mainWindow.hWnd), WM_APP_REFRESH, 0, 0)
	}
}

// autoConnectModeName returns the localized name of the current mode.
func (a *App) autoConnectModeName() string {
	s := a.tr()
	if a.cfg.GetAutoConnectMode() == config.AutoConnectWatchdog {
		return s.autoConnectWatchdog
	}
	return s.autoConnectOnEvent
}

// hideDelay is how long the main window stays visible after a successful
// manual connection before hiding.
func (a *App) hideDelay() time.Duration {
	return 2500 * time.Millisecond
}
