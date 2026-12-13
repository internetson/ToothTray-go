package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigCreatesDefaultFile(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	cfg := LoadFromFile(configPath)
	if cfg.GetMenuMode() != MenuModeNative {
		t.Fatalf("expected native menu mode by default, got %q", cfg.GetMenuMode())
	}

	if _, err := os.Stat(configPath); err != nil {
		t.Fatalf("expected config.json to be created: %v", err)
	}
}

func TestConfigMenuMode(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	// 1. Native popup menu is the default.
	cfg := LoadFromFile(configPath)
	if cfg.GetMenuMode() != MenuModeNative {
		t.Fatalf("expected native menu mode by default, got %q", cfg.GetMenuMode())
	}
	if cfg.IsCustomMenuEnabled() {
		t.Fatalf("expected custom menu to be disabled by default")
	}

	// 2. Switching to the custom window persists to disk.
	if err := cfg.SetMenuMode(MenuModeCustom); err != nil {
		t.Fatalf("SetMenuMode failed: %v", err)
	}
	if !cfg.IsCustomMenuEnabled() {
		t.Fatalf("expected custom menu to be enabled")
	}
	if got := LoadFromFile(configPath).GetMenuMode(); got != MenuModeCustom {
		t.Fatalf("expected reloaded config to have custom mode, got %q", got)
	}

	// 3. Unknown modes fall back to the native menu.
	if err := cfg.SetMenuMode("unknown"); err != nil {
		t.Fatalf("SetMenuMode failed: %v", err)
	}
	if got := cfg.GetMenuMode(); got != MenuModeNative {
		t.Fatalf("expected unknown mode to fall back to native, got %q", got)
	}

	// 4. Invalid mode stored on disk is ignored.
	if err := os.WriteFile(configPath, []byte(`{"menu_mode":"weird"}`), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if got := LoadFromFile(configPath).GetMenuMode(); got != MenuModeNative {
		t.Fatalf("expected invalid disk mode to fall back to native, got %q", got)
	}
}

// Old config files may still contain the removed notifications setting;
// loading them must keep working.
func TestLegacyNotificationsFieldIgnored(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	if err := os.WriteFile(configPath, []byte(`{"notifications_enabled": false, "menu_mode": "custom"}`), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	cfg := LoadFromFile(configPath)
	if got := cfg.GetMenuMode(); got != MenuModeCustom {
		t.Fatalf("expected custom mode from legacy config, got %q", got)
	}
}

func TestConfigUpdateCheck(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	cfg := LoadFromFile(configPath)
	if !cfg.IsUpdateCheckEnabled() {
		t.Fatalf("expected update check to be enabled by default")
	}

	if err := cfg.SetUpdateCheckEnabled(false); err != nil {
		t.Fatalf("SetUpdateCheckEnabled failed: %v", err)
	}
	if LoadFromFile(configPath).IsUpdateCheckEnabled() {
		t.Fatalf("expected update check to be disabled after reload")
	}

	if err := cfg.SetUpdateCheckEnabled(true); err != nil {
		t.Fatalf("SetUpdateCheckEnabled failed: %v", err)
	}
	if !LoadFromFile(configPath).IsUpdateCheckEnabled() {
		t.Fatalf("expected update check to be enabled after reload")
	}
}

func TestConfigLanguage(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	cfg := LoadFromFile(configPath)
	if got := cfg.GetLanguage(); got != "" {
		t.Fatalf("expected language to follow the system by default, got %q", got)
	}

	if err := cfg.SetLanguage("en"); err != nil {
		t.Fatalf("SetLanguage failed: %v", err)
	}
	if got := LoadFromFile(configPath).GetLanguage(); got != "en" {
		t.Fatalf("expected reloaded language to be en, got %q", got)
	}

	if err := cfg.SetLanguage("zh-Hant"); err != nil {
		t.Fatalf("SetLanguage failed: %v", err)
	}
	if got := LoadFromFile(configPath).GetLanguage(); got != "zh-Hant" {
		t.Fatalf("expected reloaded language to be zh-Hant, got %q", got)
	}

	// Unsupported values reset to the system default.
	if err := cfg.SetLanguage("de"); err != nil {
		t.Fatalf("SetLanguage failed: %v", err)
	}
	if got := cfg.GetLanguage(); got != "" {
		t.Fatalf("expected unsupported language to reset, got %q", got)
	}
}

func TestConfigDeviceOptions(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	cfg := LoadFromFile(configPath)
	addr := "AA:BB:CC:DD:EE:FF"
	if opts := cfg.GetDeviceOptions(addr); opts != (DeviceOptions{}) {
		t.Fatalf("expected zero options, got %+v", opts)
	}

	if err := cfg.UpdateDeviceOptions(addr, func(o *DeviceOptions) {
		o.Pinned = true
		o.AutoConnect = true
	}); err != nil {
		t.Fatalf("UpdateDeviceOptions failed: %v", err)
	}

	opts := LoadFromFile(configPath).GetDeviceOptions(addr)
	if !opts.Pinned || !opts.AutoConnect || opts.Hidden {
		t.Fatalf("unexpected reloaded options: %+v", opts)
	}
}

func TestConfigAutoSettings(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	cfg := LoadFromFile(configPath)
	if got := cfg.GetAutoConnectMode(); got != AutoConnectOnEvent {
		t.Fatalf("expected on_event by default, got %q", got)
	}
	if cfg.IsAutoHideEnabled() {
		t.Fatalf("expected auto-hide to be disabled by default")
	}

	if err := cfg.SetAutoConnectMode(AutoConnectWatchdog); err != nil {
		t.Fatalf("SetAutoConnectMode failed: %v", err)
	}
	if err := cfg.SetAutoHideEnabled(true); err != nil {
		t.Fatalf("SetAutoHideEnabled failed: %v", err)
	}

	reloaded := LoadFromFile(configPath)
	if got := reloaded.GetAutoConnectMode(); got != AutoConnectWatchdog {
		t.Fatalf("expected watchdog after reload, got %q", got)
	}
	if !reloaded.IsAutoHideEnabled() {
		t.Fatalf("expected auto-hide enabled after reload")
	}
}
