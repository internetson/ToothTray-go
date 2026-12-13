package tray

import (
	"github.com/internetson/ToothTray-go/pkg/autostart"
	"github.com/internetson/ToothTray-go/pkg/config"
	"github.com/internetson/ToothTray-go/pkg/update"
)

func (w *uiWindow) settingsLayout() []uiItem {
	width := w.width()
	m := w.s(10)
	s := w.app.tr()

	items := make([]uiItem, 0, 32)

	// Title bar (dragging is handled via HTCAPTION).
	items = append(items,
		uiItem{kind: uiTitle, rect: RECT{0, 0, width, w.s(34)}, text: s.settingsTitle},
		uiItem{id: hitClose, kind: uiIconButton, rect: w.closeButtonRect(), text: "×"},
	)

	rows := []uiItem{
		{id: hitAutostart, kind: uiCheckRow, text: s.autostartToggle, checked: autostart.IsEnabled()},
		{id: hitMode, kind: uiCheckRow, text: s.customWindowToggle, checked: w.app.cfg.IsCustomMenuEnabled()},
		{id: hitUpdateToggle, kind: uiCheckRow, text: s.updateCheckToggle, checked: w.app.cfg.IsUpdateCheckEnabled()},
		{id: hitAutoHide, kind: uiCheckRow, text: s.autoHideToggle, checked: w.app.cfg.IsAutoHideEnabled()},
		{id: hitShowHidden, kind: uiCheckRow, text: s.showHiddenToggle, checked: w.app.showHidden},
		{id: hitAutoConnectMode, kind: uiValueRow, text: s.autoConnectLabel, value: w.app.autoConnectModeName()},
		{id: hitLanguage, kind: uiValueRow, text: s.languageLabel, value: w.app.lang().name()},
	}
	startY := w.s(42)
	for i := range rows {
		y := startY + int32(i)*w.s(26)
		rows[i].rect = RECT{m, y, width - m, y + w.s(24)}
		items = append(items, rows[i])
	}

	// About section.
	divY := startY + int32(len(rows))*w.s(26) + w.s(6)
	items = append(items, uiItem{kind: uiDivider, rect: RECT{m, divY, width - m, divY + 1}})

	version := w.app.version
	if version == "" {
		version = "dev"
	}

	aboutY := divY + w.s(8)
	items = append(items,
		uiItem{kind: uiAboutTitle, rect: RECT{m + w.s(4), aboutY, width - m, aboutY + w.s(24)}, text: AppName},
		uiItem{kind: uiAboutVersion, rect: RECT{m + w.s(4), aboutY + w.s(24), width - m, aboutY + w.s(40)}, text: version},
		uiItem{kind: uiAboutDescription, rect: RECT{m + w.s(4), aboutY + w.s(46), width - m - w.s(4), aboutY + w.s(84)}, text: s.aboutDescription},
		uiItem{kind: uiAboutMeta, rect: RECT{m + w.s(4), aboutY + w.s(90), width - m, aboutY + w.s(106)}, text: s.aboutDevelopers},
		uiItem{kind: uiAboutMeta, rect: RECT{m + w.s(4), aboutY + w.s(108), width - m, aboutY + w.s(124)}, text: s.aboutOriginalIdea},
		uiItem{id: hitRepo, kind: uiAboutRepo, rect: RECT{m + w.s(4), aboutY + w.s(130), width - m, aboutY + w.s(148)}, text: s.aboutRepo},
	)

	// Update footer.
	footerY := w.height() - w.s(10) - w.s(22)
	items = append(items,
		uiItem{kind: uiUpdateFooter, rect: RECT{m + w.s(2), footerY, width - m - w.s(104) - w.s(6), footerY + w.s(22)}},
		uiItem{id: hitUpdateButton, kind: uiUpdateButton, rect: RECT{width - m - w.s(104), footerY, width - m, footerY + w.s(22)}},
	)

	// Full exit (the header "×" only hides the window).
	exitY := footerY - w.s(6) - w.s(28)
	items = append(items, uiItem{
		id:   hitExit,
		kind: uiButton,
		rect: RECT{m, exitY, width - m, exitY + w.s(28)},
		text: s.menuExit,
	})

	return items
}

func (w *uiWindow) settingsClick(id int) {
	switch id {
	case hitClose:
		w.Hide()

	case hitAutostart:
		_ = autostart.SetEnabled(!autostart.IsEnabled())
		w.invalidate()

	case hitMode:
		if w.app.cfg.IsCustomMenuEnabled() {
			w.app.setMenuMode(config.MenuModeNative)
		} else {
			w.app.setMenuMode(config.MenuModeCustom)
		}
		w.invalidate()

	case hitUpdateToggle:
		enabled := !w.app.cfg.IsUpdateCheckEnabled()
		_ = w.app.cfg.SetUpdateCheckEnabled(enabled)
		if enabled {
			w.app.checkForUpdatesAsync()
		}
		w.invalidate()

	case hitAutoHide:
		_ = w.app.cfg.SetAutoHideEnabled(!w.app.cfg.IsAutoHideEnabled())
		w.invalidate()

	case hitShowHidden:
		w.app.showHidden = !w.app.showHidden
		if w.app.mainWindow != nil {
			w.app.mainWindow.invalidate()
		}
		w.invalidate()

	case hitAutoConnectMode:
		if w.app.cfg.GetAutoConnectMode() == config.AutoConnectWatchdog {
			_ = w.app.cfg.SetAutoConnectMode(config.AutoConnectOnEvent)
		} else {
			_ = w.app.cfg.SetAutoConnectMode(config.AutoConnectWatchdog)
		}
		w.invalidate()

	case hitLanguage:
		w.app.cycleLanguage()
		w.invalidate()

	case hitRepo:
		w.app.openURL(update.RepoURL)

	case hitUpdateButton:
		switch w.app.updateSnapshot().status {
		case updateAvailable:
			w.app.openReleasesPage()
		case updateChecking:
			// A check is already in progress.
		default:
			w.app.checkForUpdatesAsync()
		}
		w.invalidate()

	case hitExit:
		// Quit the whole application, not just hide the window.
		procDestroyWindow.Call(uintptr(w.app.hWnd))
	}
}
