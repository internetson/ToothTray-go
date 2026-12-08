package tray

var procGetUserDefaultUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")

// language is a supported UI language.
type language string

const (
	langRU language = "ru"
	langEN language = "en"
)

// name returns the native name of the language.
func (l language) name() string {
	if l == langRU {
		return "Русский"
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
	menuLanguage        string
	menuAbout           string
	menuExit            string

	// Custom window.
	devicesSection     string
	refresh            string
	noDevices          string
	connect            string
	disconnect         string
	connected          string
	disconnected       string
	connecting         string
	disconnecting      string
	autostartToggle    string
	customWindowToggle string
	updateCheckToggle  string
	bluetoothSettings  string
	exit               string
	languageLabel      string

	// Update footer.
	checkingSuffix        string
	upToDateSuffix        string
	latestSuffix          string // %s - latest version
	failedSuffix          string
	updateCheckButton     string
	updateRetryButton     string
	updateAvailableButton string // %s - latest version
	updateCheckingButton  string

	// About view.
	aboutDescription  string
	aboutDevelopers   string
	aboutOriginalIdea string
	aboutRepo         string
	aboutBack         string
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
		menuLanguage:        "Язык",
		menuAbout:           "О программе",
		menuExit:            "Выход",

		devicesSection:     "Bluetooth-устройства",
		refresh:            "Обновить",
		noDevices:          "Нет сохранённых устройств",
		connect:            "Подключить",
		disconnect:         "Отключить",
		connected:          "Подключено",
		disconnected:       "Отключено",
		connecting:         "Подключение…",
		disconnecting:      "Отключение…",
		autostartToggle:    "Запуск вместе с Windows",
		customWindowToggle: "Открывать кастомное окно",
		updateCheckToggle:  "Проверять обновления",
		bluetoothSettings:  "Параметры Bluetooth",
		exit:               "Выход",
		languageLabel:      "Язык",

		checkingSuffix:        " · проверка…",
		upToDateSuffix:        " · актуальна",
		latestSuffix:          " · последний %s",
		failedSuffix:          " · не удалось проверить",
		updateCheckButton:     "Проверить",
		updateRetryButton:     "Повторить",
		updateAvailableButton: "Доступно %s",
		updateCheckingButton:  "…",

		aboutDescription:  "Утилита для быстрого подключения и отключения Bluetooth-устройств прямо из системного трея Windows.",
		aboutDevelopers:   "Разработчики: ToothTray-go Contributors",
		aboutOriginalIdea: "Оригинальная идея: Jing Xia (m2jean/ToothTray)",
		aboutRepo:         "github.com/internetson/ToothTray-go",
		aboutBack:         "Назад",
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
		menuLanguage:        "Language",
		menuAbout:           "About",
		menuExit:            "Exit",

		devicesSection:     "Bluetooth devices",
		refresh:            "Refresh",
		noDevices:          "No saved devices",
		connect:            "Connect",
		disconnect:         "Disconnect",
		connected:          "Connected",
		disconnected:       "Disconnected",
		connecting:         "Connecting…",
		disconnecting:      "Disconnecting…",
		autostartToggle:    "Start with Windows",
		customWindowToggle: "Open custom window",
		updateCheckToggle:  "Check for updates",
		bluetoothSettings:  "Bluetooth settings",
		exit:               "Exit",
		languageLabel:      "Language",

		checkingSuffix:        " · checking…",
		upToDateSuffix:        " · up to date",
		latestSuffix:          " · latest %s",
		failedSuffix:          " · check failed",
		updateCheckButton:     "Check",
		updateRetryButton:     "Retry",
		updateAvailableButton: "Available %s",
		updateCheckingButton:  "…",

		aboutDescription:  "Quickly connect and disconnect Bluetooth devices right from the Windows system tray.",
		aboutDevelopers:   "Developers: ToothTray-go Contributors",
		aboutOriginalIdea: "Original idea: Jing Xia (m2jean/ToothTray)",
		aboutRepo:         "github.com/internetson/ToothTray-go",
		aboutBack:         "Back",
	},
}

// lang returns the effective UI language: the saved setting or the system default.
func (a *App) lang() language {
	switch a.cfg.GetLanguage() {
	case "ru":
		return langRU
	case "en":
		return langEN
	}
	return systemLanguage()
}

// tr returns the strings for the effective UI language.
func (a *App) tr() uiStrings {
	return translations[a.lang()]
}

// systemLanguage detects the Windows UI language.
func systemLanguage() language {
	langID, _, _ := procGetUserDefaultUILanguage.Call()
	// Primary language ID is the low 10 bits; 0x19 is Russian.
	if uint16(langID)&0x3FF == 0x19 {
		return langRU
	}
	return langEN
}
