package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	AppDirName         = "term_calendar"
	CredentialsFileName = "credentials.json"
	TokenFileName      = "token.json"
	ConfigFileName     = "config.json"
	DefaultPollInterval = 5 * time.Minute
)

// Paths holds resolved filesystem locations for app data.
type Paths struct {
	Dir         string
	Credentials string
	Token       string
	Config      string
}

// AppConfig is persisted user preferences.
type AppConfig struct {
	CalendarIDs  []string `json:"calendarIds"`
	PollInterval string   `json:"pollInterval,omitempty"` // e.g. "5m"; empty means default
}

// Dir returns ~/.config/term_calendar (or $XDG_CONFIG_HOME/term_calendar).
// On macOS, os.UserConfigDir is Application Support; we intentionally use the
// XDG-style ~/.config path documented in the README.
func Dir() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, AppDirName), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", AppDirName), nil
}

// ResolvePaths returns standard file paths under the app config directory.
func ResolvePaths() (Paths, error) {
	dir, err := Dir()
	if err != nil {
		return Paths{}, err
	}
	return Paths{
		Dir:         dir,
		Credentials: filepath.Join(dir, CredentialsFileName),
		Token:       filepath.Join(dir, TokenFileName),
		Config:      filepath.Join(dir, ConfigFileName),
	}, nil
}

// EnsureDir creates the app config directory if it does not exist.
func EnsureDir() error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	return os.MkdirAll(dir, 0o700)
}

// LoadAppConfig reads config.json. Missing file returns empty config and nil error.
func LoadAppConfig(path string) (AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return AppConfig{}, nil
		}
		return AppConfig{}, fmt.Errorf("read config: %w", err)
	}
	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return AppConfig{}, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}

// SaveAppConfig writes config.json with restricted permissions.
func SaveAppConfig(path string, cfg AppConfig) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o600)
}

// PollDuration returns the configured poll interval or the default.
func (c AppConfig) PollDuration() time.Duration {
	if c.PollInterval == "" {
		return DefaultPollInterval
	}
	d, err := time.ParseDuration(c.PollInterval)
	if err != nil || d <= 0 {
		return DefaultPollInterval
	}
	return d
}

// HasCalendarSelection reports whether at least two calendars are configured.
func (c AppConfig) HasCalendarSelection() bool {
	return len(c.CalendarIDs) >= 2
}
