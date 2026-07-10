package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoginLoadsOnLaterCommandAndClearRemovesIt(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("WELLSKY_DATA_DIR", dataDir)
	t.Setenv("WELLSKY_USERNAME", "")
	t.Setenv("WELLSKY_PASSWORD", "")
	t.Setenv("WELLSKY_SESSION_COOKIE", "")

	if err := SaveLogin("operator@example.com", "test-password"); err != nil {
		t.Fatalf("SaveLogin() error = %v", err)
	}
	path := filepath.Join(dataDir, "credentials.toml")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("saved credentials missing: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("credentials mode = %o, want 600", mode)
	}

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Username != "operator@example.com" || cfg.Password != "test-password" {
		t.Fatalf("loaded credentials = (%q, %q)", cfg.Username, cfg.Password)
	}

	if err := ClearLogin(); err != nil {
		t.Fatalf("ClearLogin() error = %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("credentials file still exists: %v", err)
	}
}
