package tray

import (
	"fmt"
	"time"
	"unsafe"

	"github.com/internetson/ToothTray-go/pkg/update"

	"golang.org/x/sys/windows"
)

const (
	WM_TIMER        = 0x0113
	WM_APP_UPDATE   = 0x8000 + 2
	ID_UPDATE_TIMER = 1

	// updateCheckInterval is how often automatic update checks run.
	updateCheckInterval = 24 * time.Hour
)

var procSetTimer = user32.NewProc("SetTimer")

// updateStatus tracks the state of the latest release check.
type updateStatus int

const (
	updateIdle updateStatus = iota
	updateChecking
	updateUpToDate
	updateAvailable
	updateFailed
)

// updateState is the shared result of the last release check.
type updateState struct {
	status updateStatus
	latest string
	url    string
}

// updateSnapshot returns a copy of the current update state.
func (a *App) updateSnapshot() updateState {
	a.updateMu.Lock()
	defer a.updateMu.Unlock()
	return a.update
}

// checkForUpdatesAsync queries the latest GitHub release in the background.
// The result is delivered to the UI thread with WM_APP_UPDATE.
func (a *App) checkForUpdatesAsync() {
	a.updateMu.Lock()
	if a.update.status == updateChecking {
		a.updateMu.Unlock()
		return
	}
	a.update.status = updateChecking
	a.updateMu.Unlock()

	if a.mainWindow != nil {
		a.mainWindow.invalidate()
	}
	if a.settingsWindow != nil {
		a.settingsWindow.invalidate()
	}

	go func() {
		rel, err := a.updateClient.Latest()

		a.updateMu.Lock()
		if err != nil {
			a.update.status = updateFailed
		} else {
			a.update.latest = rel.Tag
			a.update.url = rel.URL
			if cmp, ok := update.Compare(rel.Tag, a.version); ok && cmp > 0 {
				a.update.status = updateAvailable
			} else {
				a.update.status = updateUpToDate
			}
		}
		a.updateMu.Unlock()

		procPostMessage.Call(uintptr(a.hWnd), WM_APP_UPDATE, 0, 0)
	}()
}

// openURL opens a URL or URI with the default handler.
func (a *App) openURL(url string) {
	procShellExecute.Call(
		0,
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("open"))),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(url))),
		0,
		0,
		1, // SW_SHOWNORMAL
	)
}

// openReleasesPage opens the release page in the default browser,
// using the specific release URL when it is known.
func (a *App) openReleasesPage() {
	url := update.ReleasesPageURL
	a.updateMu.Lock()
	if a.update.url != "" {
		url = a.update.url
	}
	a.updateMu.Unlock()

	a.openURL(url)
}

// updateMenuAction returns the label and flags of the update action item.
func (a *App) updateMenuAction() (string, uint32) {
	st := a.updateSnapshot()
	s := a.tr()
	switch st.status {
	case updateChecking:
		return s.menuCheckingUpdates, MF_STRING | MF_GRAYED
	case updateAvailable:
		return fmt.Sprintf(s.menuUpdateAvailable, st.latest), MF_STRING
	default:
		return s.menuCheckUpdates, MF_STRING
	}
}

// updateFooter returns the footer version text and the update button state.
func (a *App) updateFooter() (versionText, buttonText string, buttonEnabled, highlight bool) {
	st := a.updateSnapshot()
	s := a.tr()
	v := a.version
	if v == "" {
		v = "dev"
	}

	switch st.status {
	case updateChecking:
		return v + s.checkingSuffix, s.updateCheckingButton, false, false
	case updateAvailable:
		return v, fmt.Sprintf(s.updateAvailableButton, st.latest), true, true
	case updateUpToDate:
		if _, ok := update.ParseVersion(v); !ok {
			// A dev build is newer than any release; don't claim an update.
			return v + fmt.Sprintf(s.latestSuffix, st.latest), s.updateCheckButton, true, false
		}
		return v + s.upToDateSuffix, s.updateCheckButton, true, false
	case updateFailed:
		return v + s.failedSuffix, s.updateRetryButton, true, false
	default:
		return v, s.updateCheckButton, true, false
	}
}
