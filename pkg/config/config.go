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

// Config represents the application settings stored on disk.
type Config struct {
	MenuMode    string `json:"menu_mode"`
	UpdateCheck bool   `json:"update_check"`
	Language    string `json:"language"`

	path string
	mu   sync.RWMutex
}

// Default returns a Config with default options.
func Default() *Config {
	return &Config{
		MenuMode:    MenuModeNative,
		UpdateCheck: true,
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
	path := ConfigFilePath()
	return LoadFromFile(path)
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

	var diskConfig struct {
		MenuMode    *string `json:"menu_mode"`
		UpdateCheck *bool   `json:"update_check"`
		Language    *string `json:"language"`
	}

	if err := json.Unmarshal(data, &diskConfig); err == nil {
		if diskConfig.MenuMode != nil && (*diskConfig.MenuMode == MenuModeNative || *diskConfig.MenuMode == MenuModeCustom) {
			cfg.MenuMode = *diskConfig.MenuMode
		}
		if diskConfig.UpdateCheck != nil {
			cfg.UpdateCheck = *diskConfig.UpdateCheck
		}
		if diskConfig.Language != nil && (*diskConfig.Language == "ru" || *diskConfig.Language == "en") {
			cfg.Language = *diskConfig.Language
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

// GetLanguage returns the saved UI language ("ru", "en") or "" when the
// language should follow the system default.
func (c *Config) GetLanguage() string {
	if c == nil {
		return ""
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	switch c.Language {
	case "ru", "en":
		return c.Language
	}
	return ""
}

// SetLanguage saves the UI language ("ru" or "en"); any other value resets
// to the system default.
func (c *Config) SetLanguage(lang string) error {
	if c == nil {
		return nil
	}
	if lang != "ru" && lang != "en" {
		lang = ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Language = lang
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
	if lang != "ru" && lang != "en" {
		lang = ""
	}

	data, err := json.MarshalIndent(struct {
		MenuMode    string `json:"menu_mode"`
		UpdateCheck bool   `json:"update_check"`
		Language    string `json:"language"`
	}{
		MenuMode:    mode,
		UpdateCheck: c.UpdateCheck,
		Language:    lang,
	}, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(c.path, data, 0644)
}
