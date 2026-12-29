package config

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestResolvePaths(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	paths, err := ResolvePaths()
	if err != nil {
		t.Fatalf("ResolvePaths: %v", err)
	}
	if paths.Dir == "" {
		t.Fatal("expected non-empty dir")
	}
	if !strings.Contains(paths.Dir, filepath.Join(".config", AppDirName)) {
		t.Fatalf("dir %q should be under .config/%s", paths.Dir, AppDirName)
	}
	if filepath.Base(paths.Credentials) != CredentialsFileName {
		t.Fatalf("credentials base = %q", filepath.Base(paths.Credentials))
	}
	if filepath.Base(paths.Token) != TokenFileName {
		t.Fatalf("token base = %q", filepath.Base(paths.Token))
	}
	if filepath.Base(paths.Config) != ConfigFileName {
		t.Fatalf("config base = %q", filepath.Base(paths.Config))
	}
	if filepath.Dir(paths.Credentials) != paths.Dir {
		t.Fatalf("credentials not under dir: %q vs %q", paths.Credentials, paths.Dir)
	}
}

func TestSaveLoadAppConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), ConfigFileName)
	want := AppConfig{CalendarIDs: []string{"a@example.com", "b@example.com"}, PollInterval: "5m"}
	if err := SaveAppConfig(path, want); err != nil {
		t.Fatalf("SaveAppConfig: %v", err)
	}
	got, err := LoadAppConfig(path)
	if err != nil {
		t.Fatalf("LoadAppConfig: %v", err)
	}
	if len(got.CalendarIDs) != 2 || got.CalendarIDs[0] != "a@example.com" {
		t.Fatalf("unexpected config: %+v", got)
	}
	if got.PollDuration() != 5*time.Minute {
		t.Fatalf("poll = %v", got.PollDuration())
	}
	if !got.HasCalendarSelection() {
		t.Fatal("expected HasCalendarSelection true")
	}
}

func TestLoadAppConfigMissing(t *testing.T) {
	got, err := LoadAppConfig(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
	if len(got.CalendarIDs) != 0 {
		t.Fatalf("expected empty config, got %+v", got)
	}
}

func TestHasCalendarSelection(t *testing.T) {
	if (AppConfig{CalendarIDs: []string{"one"}}).HasCalendarSelection() {
		t.Fatal("one calendar should be insufficient")
	}
	if !(AppConfig{CalendarIDs: []string{"a", "b"}}).HasCalendarSelection() {
		t.Fatal("two calendars should be enough")
	}
}
