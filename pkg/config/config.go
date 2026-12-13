package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Supported tray interface modes stored in config.json.
const (
	// MenuModeNative shows the standard Windows popup menu on tray click.
	MenuModeNative = "native"
	// MenuModeCustom shows the custom dark window on tray click.
	MenuModeCustom = "custom"
)

// Supported auto-connect strategies.
const (
	// AutoConnectOnEvent connects on startup and on device arrival with a
	// limited number of retries.
	AutoConnectOnEvent = "on_event"
	// AutoConnectWatchdog keeps reconnecting flagged devices while they are
	// disconnected.
	AutoConnectWatchdog = "watchdog"
)

// supportedLanguageCodes lists the UI language codes that can be stored.
var supportedLanguageCodes = []string{"ru", "en", "tt", "zh-Hant"}

// IsSupportedLanguage reports whether code is a known UI language.
func IsSupportedLanguage(code string) bool {
	for _, c := range supportedLanguageCodes {
		if c == code {
			return true
		}
	}
	return false
}

// DeviceOptions holds per-device user preferences, keyed by Bluetooth address.
type DeviceOptions struct {
	Pinned      bool `json:"pinned"`
	AutoConnect bool `json:"auto_connect"`
	Hidden      bool `json:"hidden"`
}

// Config represents the application settings stored on disk.
type Config struct {
	MenuMode        string
	UpdateCheck     bool
	Language        string
	AutoConnectMode string
	AutoHide        bool
	Devices         map[string]DeviceOptions

	path string
	mu   sync.RWMutex
}

// Default returns a Config with default options.
func Default() *Config {
	return &Config{
		MenuMode:        MenuModeNative,
		UpdateCheck:     true,
		AutoConnectMode: AutoConnectOnEvent,
		Devices:         make(map[string]DeviceOptions),
	}
}

// ConfigFilePath returns the absolute path to config.json located next to the executable.
func ConfigFilePath() string {
	exePath, err := os.Executable()
	if err != nil {
		return "config.json"
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	return filepath.Join(filepath.Dir(exePath), "config.json")
}

// Load loads the configuration from config.json next to the executable.
// If the file does not exist, it creates a default configuration.
// If reading fails, it falls back to defaults without erroring out.
func Load() *Config {
	return LoadFromFile(ConfigFilePath())
}

// LoadFromFile loads the configuration from a specific file path.
func LoadFromFile(path string) *Config {
	cfg := Default()
	cfg.path = path

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Save default configuration so the user has a template file
			_ = cfg.saveLocked()
		}
		return cfg
	}

	var disk struct {
		MenuMode        *string                  `json:"menu_mode"`
		UpdateCheck     *bool                    `json:"update_check"`
		Language        *string                  `json:"language"`
		AutoConnectMode *string                  `json:"auto_connect_mode"`
		AutoHide        *bool                    `json:"auto_hide"`
		Devices         map[string]DeviceOptions `json:"devices"`
	}

	if err := json.Unmarshal(data, &disk); err == nil {
		if disk.MenuMode != nil && (*disk.MenuMode == MenuModeNative || *disk.MenuMode == MenuModeCustom) {
			cfg.MenuMode = *disk.MenuMode
		}
		if disk.UpdateCheck != nil {
			cfg.UpdateCheck = *disk.UpdateCheck
		}
		if disk.Language != nil && IsSupportedLanguage(*disk.Language) {
			cfg.Language = *disk.Language
		}
		if disk.AutoConnectMode != nil && (*disk.AutoConnectMode == AutoConnectOnEvent || *disk.AutoConnectMode == AutoConnectWatchdog) {
			cfg.AutoConnectMode = *disk.AutoConnectMode
		}
		if disk.AutoHide != nil {
			cfg.AutoHide = *disk.AutoHide
		}
		for addr, opts := range disk.Devices {
			if addr != "" {
				cfg.Devices[addr] = opts
			}
		}
	}

	return cfg
}

// GetMenuMode returns the tray interface mode ("native" or "custom").
func (c *Config) GetMenuMode() string {
	if c == nil {
		return MenuModeNative
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.MenuMode == MenuModeCustom {
		return MenuModeCustom
	}
	return MenuModeNative
}

// IsCustomMenuEnabled reports whether the custom window is used on tray click.
func (c *Config) IsCustomMenuEnabled() bool {
	return c.GetMenuMode() == MenuModeCustom
}

// SetMenuMode updates the tray interface mode and saves to disk.
// Unknown modes fall back to the native popup menu.
func (c *Config) SetMenuMode(mode string) error {
	if c == nil {
		return nil
	}
	if mode != MenuModeCustom {
		mode = MenuModeNative
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.MenuMode = mode
	return c.saveLocked()
}

// IsUpdateCheckEnabled reports whether automatic update checks are enabled.
func (c *Config) IsUpdateCheckEnabled() bool {
	if c == nil {
		return true
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.UpdateCheck
}

// SetUpdateCheckEnabled updates the automatic update check setting and saves to disk.
func (c *Config) SetUpdateCheckEnabled(enabled bool) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.UpdateCheck = enabled
	return c.saveLocked()
}

// GetLanguage returns the saved UI language ("ru", "en", "tt", "zh-Hant") or
// "" when the language should follow the system default.
func (c *Config) GetLanguage() string {
	if c == nil {
		return ""
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if IsSupportedLanguage(c.Language) {
		return c.Language
	}
	return ""
}

// SetLanguage saves the UI language; any unsupported value resets to the
// system default.
func (c *Config) SetLanguage(lang string) error {
	if c == nil {
		return nil
	}
	if !IsSupportedLanguage(lang) {
		lang = ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Language = lang
	return c.saveLocked()
}

// GetAutoConnectMode returns the auto-connect strategy.
func (c *Config) GetAutoConnectMode() string {
	if c == nil {
		return AutoConnectOnEvent
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.AutoConnectMode == AutoConnectWatchdog {
		return AutoConnectWatchdog
	}
	return AutoConnectOnEvent
}

// SetAutoConnectMode updates the auto-connect strategy and saves to disk.
func (c *Config) SetAutoConnectMode(mode string) error {
	if c == nil {
		return nil
	}
	if mode != AutoConnectWatchdog {
		mode = AutoConnectOnEvent
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.AutoConnectMode = mode
	return c.saveLocked()
}

// IsAutoHideEnabled reports whether the main window hides after a successful
// manual connection.
func (c *Config) IsAutoHideEnabled() bool {
	if c == nil {
		return false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.AutoHide
}

// SetAutoHideEnabled updates the auto-hide setting and saves to disk.
func (c *Config) SetAutoHideEnabled(enabled bool) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.AutoHide = enabled
	return c.saveLocked()
}

// GetDeviceOptions returns the saved preferences for a device address.
func (c *Config) GetDeviceOptions(addr string) DeviceOptions {
	if c == nil || addr == "" {
		return DeviceOptions{}
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Devices[addr]
}

// UpdateDeviceOptions mutates and saves the preferences for a device address.
func (c *Config) UpdateDeviceOptions(addr string, mutate func(*DeviceOptions)) error {
	if c == nil || addr == "" || mutate == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Devices == nil {
		c.Devices = make(map[string]DeviceOptions)
	}
	opts := c.Devices[addr]
	mutate(&opts)
	c.Devices[addr] = opts
	return c.saveLocked()
}

// Save saves the current configuration to disk.
func (c *Config) Save() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.saveLocked()
}

func (c *Config) saveLocked() error {
	if c.path == "" {
		c.path = ConfigFilePath()
	}

	mode := c.MenuMode
	if mode != MenuModeCustom {
		mode = MenuModeNative
	}

	lang := c.Language
	if !IsSupportedLanguage(lang) {
		lang = ""
	}

	autoConnectMode := c.AutoConnectMode
	if autoConnectMode != AutoConnectWatchdog {
		autoConnectMode = AutoConnectOnEvent
	}

	devices := c.Devices
	if len(devices) == 0 {
		devices = nil
	}

	data, err := json.MarshalIndent(struct {
		MenuMode        string                   `json:"menu_mode"`
		UpdateCheck     bool                     `json:"update_check"`
		Language        string                   `json:"language"`
		AutoConnectMode string                   `json:"auto_connect_mode"`
		AutoHide        bool                     `json:"auto_hide"`
		Devices         map[string]DeviceOptions `json:"devices,omitempty"`
	}{
		MenuMode:        mode,
		UpdateCheck:     c.UpdateCheck,
		Language:        lang,
		AutoConnectMode: autoConnectMode,
		AutoHide:        c.AutoHide,
		Devices:         devices,
	}, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(c.path, data, 0644)
}
