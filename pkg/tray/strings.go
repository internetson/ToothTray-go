package tray

var procGetUserDefaultUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")

// language is a supported UI language.
type language string

const (
	langRU language = "ru"
	langEN language = "en"
	langTT language = "tt"
	langZH language = "zh-Hant"
)

// supportedLanguages lists UI languages in switching order.
var supportedLanguages = []language{langRU, langEN, langTT, langZH}

// name returns the native name of the language.
func (l language) name() string {
	switch l {
	case langRU:
		return "Русский"
	case langTT:
		return "Татарча"
	case langZH:
		return "繁體中文"
	}
	return "English"
}

// uiStrings holds every user-visible string of the application.
type uiStrings struct {
	// Native popup menu.
	menuNoDevices       string
	menuRefresh         string
	menuBluetooth       string
	menuAutostart       string
	menuCustomWindow    string
	menuCheckUpdates    string
	menuCheckingUpdates string
	menuUpdateAvailable string // %s - latest version
	menuAutoUpdate      string
	menuSettings        string
	menuExit            string

	// Main window.
	devicesSection   string
	refresh          string
	addDevice        string
	searching        string
	stop             string
	noDevices        string
	settings         string
	connect          string
	disconnect       string
	connected        string
	disconnected     string
	connecting       string
	disconnecting    string
	autoConnectBadge string
	pair             string
	paired           string
	pin              string
	unpin            string
	pairFailed       string
	ctxAutoConnect   string
	ctxReset         string
	ctxHide          string
	ctxShow          string
	ctxForget        string
	resetRunning     string
	resetDone        string
	resetFailed      string

	// Settings window.
	settingsTitle       string
	autostartToggle     string
	customWindowToggle  string
	updateCheckToggle   string
	autoHideToggle      string
	showHiddenToggle    string
	autoConnectLabel    string
	autoConnectOnEvent  string
	autoConnectWatchdog string
	languageLabel       string

	// Update footer.
	checkingSuffix        string
	upToDateSuffix        string
	latestSuffix          string // %s - latest version
	failedSuffix          string
	updateCheckButton     string
	updateRetryButton     string
	updateAvailableButton string // %s - latest version
	updateCheckingButton  string

	// About section.
	aboutDescription  string
	aboutDevelopers   string
	aboutOriginalIdea string
	aboutRepo         string
}

var translations = map[language]uiStrings{
	langRU: {
		menuNoDevices:       "Нет сохранённых устройств",
		menuRefresh:         "Обновить список",
		menuBluetooth:       "Параметры Bluetooth...",
		menuAutostart:       "Запуск вместе с Windows",
		menuCustomWindow:    "Кастомное окно",
		menuCheckUpdates:    "Проверить обновления",
		menuCheckingUpdates: "Проверка обновлений...",
		menuUpdateAvailable: "Доступно обновление %s...",
		menuAutoUpdate:      "Автопроверка обновлений",
		menuSettings:        "Настройки...",
		menuExit:            "Выход",

		devicesSection:   "Устройства",
		refresh:          "Обновить",
		addDevice:        "Добавить",
		searching:        "Поиск устройств…",
		stop:             "Стоп",
		noDevices:        "Нет сохранённых устройств",
		settings:         "Настройки",
		connect:          "Подключить",
		disconnect:       "Отключить",
		connected:        "Подключено",
		disconnected:     "Отключено",
		connecting:       "Подключение…",
		disconnecting:    "Отключение…",
		autoConnectBadge: "авто",
		pair:             "Сопрячь",
		paired:           "Сопряжено",
		pin:              "Закрепить",
		unpin:            "Открепить",
		pairFailed:       "Не удалось сопрячь. Убедитесь, что устройство в режиме сопряжения, и повторите.",
		ctxAutoConnect:   "Автоподключение",
		ctxReset:         "Сбросить подключение",
		ctxHide:          "Скрыть из списка",
		ctxShow:          "Показать в списке",
		ctxForget:        "Удалить сопряжение",
		resetRunning:     "Сброс подключения…",
		resetDone:        "Сброс выполнен",
		resetFailed:      "Ошибка сброса, см. toothtray.log",

		settingsTitle:       "Настройки",
		autostartToggle:     "Запуск вместе с Windows",
		customWindowToggle:  "Открывать кастомное окно",
		updateCheckToggle:   "Проверять обновления",
		autoHideToggle:      "Сворачивать после подключения",
		showHiddenToggle:    "Показывать скрытые устройства",
		autoConnectLabel:    "Автоподключение",
		autoConnectOnEvent:  "При событии",
		autoConnectWatchdog: "Watchdog",
		languageLabel:       "Язык",

		checkingSuffix:        " · проверка…",
		upToDateSuffix:        " · актуальна",
		latestSuffix:          " · последний %s",
		failedSuffix:          " · не удалось проверить",
		updateCheckButton:     "Проверить",
		updateRetryButton:     "Повторить",
		updateAvailableButton: "Доступно %s",
		updateCheckingButton:  "…",

		aboutDescription:  "Утилита для быстрого подключения и отключения Bluetooth-устройств прямо из системного трея Windows.",
		aboutDevelopers:   "Разработчики: ToothTray GO Contributors",
		aboutOriginalIdea: "Оригинальная идея: Jing Xia (m2jean/ToothTray)",
		aboutRepo:         "github.com/internetson/ToothTray-go",
	},
	langEN: {
		menuNoDevices:       "No saved devices",
		menuRefresh:         "Refresh list",
		menuBluetooth:       "Bluetooth settings...",
		menuAutostart:       "Start with Windows",
		menuCustomWindow:    "Custom window",
		menuCheckUpdates:    "Check for updates",
		menuCheckingUpdates: "Checking for updates...",
		menuUpdateAvailable: "Update available %s...",
		menuAutoUpdate:      "Auto-check updates",
		menuSettings:        "Settings...",
		menuExit:            "Exit",

		devicesSection:   "Devices",
		refresh:          "Refresh",
		addDevice:        "Add",
		searching:        "Searching for devices…",
		stop:             "Stop",
		noDevices:        "No saved devices",
		settings:         "Settings",
		connect:          "Connect",
		disconnect:       "Disconnect",
		connected:        "Connected",
		disconnected:     "Disconnected",
		connecting:       "Connecting…",
		disconnecting:    "Disconnecting…",
		autoConnectBadge: "auto",
		pair:             "Pair",
		paired:           "Paired",
		pin:              "Pin",
		unpin:            "Unpin",
		pairFailed:       "Pairing failed. Make sure the device is in pairing mode and try again.",
		ctxAutoConnect:   "Auto-connect",
		ctxReset:         "Reset connection",
		ctxHide:          "Hide from list",
		ctxShow:          "Show in list",
		ctxForget:        "Remove pairing",
		resetRunning:     "Resetting connection…",
		resetDone:        "Reset complete",
		resetFailed:      "Reset failed, see toothtray.log",

		settingsTitle:       "Settings",
		autostartToggle:     "Start with Windows",
		customWindowToggle:  "Open custom window",
		updateCheckToggle:   "Check for updates",
		autoHideToggle:      "Hide after connecting",
		showHiddenToggle:    "Show hidden devices",
		autoConnectLabel:    "Auto-connect",
		autoConnectOnEvent:  "On event",
		autoConnectWatchdog: "Watchdog",
		languageLabel:       "Language",

		checkingSuffix:        " · checking…",
		upToDateSuffix:        " · up to date",
		latestSuffix:          " · latest %s",
		failedSuffix:          " · check failed",
		updateCheckButton:     "Check",
		updateRetryButton:     "Retry",
		updateAvailableButton: "Available %s",
		updateCheckingButton:  "…",

		aboutDescription:  "Quickly connect and disconnect Bluetooth devices right from the Windows system tray.",
		aboutDevelopers:   "Developers: ToothTray GO Contributors",
		aboutOriginalIdea: "Original idea: Jing Xia (m2jean/ToothTray)",
		aboutRepo:         "github.com/internetson/ToothTray-go",
	},
	langTT: {
		menuNoDevices:       "Сакланган җайланмалар юк",
		menuRefresh:         "Исемлекне яңарту",
		menuBluetooth:       "Bluetooth көйләүләре...",
		menuAutostart:       "Windows белән бергә эшләтеп җибәрү",
		menuCustomWindow:    "Махсус тәрәзә",
		menuCheckUpdates:    "Яңартуларны тикшерү",
		menuCheckingUpdates: "Яңартулар тикшерелә...",
		menuUpdateAvailable: "%s яңартуы бар...",
		menuAutoUpdate:      "Яңартуларны автотикшерү",
		menuSettings:        "Көйләүләр...",
		menuExit:            "Чыгу",

		devicesSection:   "Җайланмалар",
		refresh:          "Яңарту",
		addDevice:        "Өстәү",
		searching:        "Җайланмалар эзләнә…",
		stop:             "Туктату",
		noDevices:        "Сакланган җайланмалар юк",
		settings:         "Көйләүләр",
		connect:          "Тоташтыру",
		disconnect:       "Өзү",
		connected:        "Тоташтырылган",
		disconnected:     "Өзелгән",
		connecting:       "Тоташтыру…",
		disconnecting:    "Өзү…",
		autoConnectBadge: "авто",
		pair:             "Парлау",
		paired:           "Парланган",
		pin:              "Беркетү",
		unpin:            "Беркетүне алу",
		pairFailed:       "Парлап булмады. Җайланманың парлау режимында икәнлеген тикшереп, кабатлагыз.",
		ctxAutoConnect:   "Автототаштыру",
		ctxReset:         "Тоташтыруны яңарту",
		ctxHide:          "Исемлектән яшерү",
		ctxShow:          "Исемлектә күрсәтү",
		ctxForget:        "Парлауны бетерү",
		resetRunning:     "Тоташтыру яңартыла…",
		resetDone:        "Яңарту үтәлде",
		resetFailed:      "Яңарту хатасы, toothtray.log карагыз",

		settingsTitle:       "Көйләүләр",
		autostartToggle:     "Windows белән бергә эшләтеп җибәрү",
		customWindowToggle:  "Махсус тәрәзә ачу",
		updateCheckToggle:   "Яңартуларны тикшерү",
		autoHideToggle:      "Тоташтырганнан соң җыю",
		showHiddenToggle:    "Яшерелгән җайланмаларны күрсәтү",
		autoConnectLabel:    "Автототаштыру",
		autoConnectOnEvent:  "Вакыйга буенча",
		autoConnectWatchdog: "Күзәтүче",
		languageLabel:       "Тел",

		checkingSuffix:        " · тикшерү…",
		upToDateSuffix:        " · соңгы версия",
		latestSuffix:          " · соңгы релиз %s",
		failedSuffix:          " · тикшереп булмады",
		updateCheckButton:     "Тикшерү",
		updateRetryButton:     "Кабатлау",
		updateAvailableButton: "%s мөмкин",
		updateCheckingButton:  "…",

		aboutDescription:  "Windows системасының трееннан Bluetooth җайланмаларын тиз тоташтыру һәм өзү өчен утилита.",
		aboutDevelopers:   "Эшләүчеләр: ToothTray GO Contributors",
		aboutOriginalIdea: "Башлангыч идея: Jing Xia (m2jean/ToothTray)",
		aboutRepo:         "github.com/internetson/ToothTray-go",
	},
	langZH: {
		menuNoDevices:       "沒有已儲存的裝置",
		menuRefresh:         "重新整理清單",
		menuBluetooth:       "藍牙設定...",
		menuAutostart:       "開機時啟動",
		menuCustomWindow:    "自訂視窗",
		menuCheckUpdates:    "檢查更新",
		menuCheckingUpdates: "正在檢查更新...",
		menuUpdateAvailable: "有可用更新 %s...",
		menuAutoUpdate:      "自動檢查更新",
		menuSettings:        "設定...",
		menuExit:            "結束",

		devicesSection:   "裝置",
		refresh:          "重新整理",
		addDevice:        "新增",
		searching:        "正在搜尋裝置…",
		stop:             "停止",
		noDevices:        "沒有已儲存的裝置",
		settings:         "設定",
		connect:          "連線",
		disconnect:       "中斷連線",
		connected:        "已連線",
		disconnected:     "未連線",
		connecting:       "正在連線…",
		disconnecting:    "正在中斷連線…",
		autoConnectBadge: "自動",
		pair:             "配對",
		paired:           "已配對",
		pin:              "釘選",
		unpin:            "取消釘選",
		pairFailed:       "配對失敗。請確認裝置處於配對模式後再試一次。",
		ctxAutoConnect:   "自動連線",
		ctxReset:         "重設連線",
		ctxHide:          "從清單隱藏",
		ctxShow:          "在清單中顯示",
		ctxForget:        "移除配對",
		resetRunning:     "正在重設連線…",
		resetDone:        "重設完成",
		resetFailed:      "重設失敗，請查看 toothtray.log",

		settingsTitle:       "設定",
		autostartToggle:     "開機時啟動",
		customWindowToggle:  "開啟自訂視窗",
		updateCheckToggle:   "檢查更新",
		autoHideToggle:      "連線後收起視窗",
		showHiddenToggle:    "顯示隱藏的裝置",
		autoConnectLabel:    "自動連線",
		autoConnectOnEvent:  "事件觸發",
		autoConnectWatchdog: "監看模式",
		languageLabel:       "語言",

		checkingSuffix:        " · 檢查中…",
		upToDateSuffix:        " · 已是最新版本",
		latestSuffix:          " · 最新版本 %s",
		failedSuffix:          " · 無法檢查",
		updateCheckButton:     "檢查",
		updateRetryButton:     "重試",
		updateAvailableButton: "可用 %s",
		updateCheckingButton:  "…",

		aboutDescription:  "從 Windows 系統匣快速連線與中斷藍牙裝置的工具。",
		aboutDevelopers:   "開發者：ToothTray GO Contributors",
		aboutOriginalIdea: "原始構想：Jing Xia (m2jean/ToothTray)",
		aboutRepo:         "github.com/internetson/ToothTray-go",
	},
}

// lang returns the effective UI language: the saved setting or the system default.
func (a *App) lang() language {
	code := a.cfg.GetLanguage()
	for _, l := range supportedLanguages {
		if string(l) == code {
			return l
		}
	}
	return systemLanguage()
}

// cycleLanguage switches the UI to the next supported language.
func (a *App) cycleLanguage() {
	current := a.lang()
	next := supportedLanguages[0]
	for i, l := range supportedLanguages {
		if l == current {
			next = supportedLanguages[(i+1)%len(supportedLanguages)]
			break
		}
	}
	a.setLanguage(string(next))
}

// tr returns the strings for the effective UI language.
func (a *App) tr() uiStrings {
	return translations[a.lang()]
}

// systemLanguage detects the Windows UI language.
func systemLanguage() language {
	langID, _, _ := procGetUserDefaultUILanguage.Call()
	switch uint16(langID) & 0x3FF {
	case 0x19: // Russian
		return langRU
	case 0x44: // Tatar
		return langTT
	case 0x04: // Chinese; only Traditional is supported
		return langZH
	}
	return langEN
}
