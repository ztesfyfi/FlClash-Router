package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigRejectsNonLoopbackManagementListener(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"listen":"0.0.0.0:9099"}`), 0600); err != nil { t.Fatal(err) }
	_, err := LoadConfig(path)
	if err == nil || !strings.Contains(err.Error(), "loopback") { t.Fatalf("expected loopback restriction, got %v", err) }
}

func TestLoadConfigAllowsIPv6Loopback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"listen":"[::1]:9099"}`), 0600); err != nil { t.Fatal(err) }
	cfg, err := LoadConfig(path)
	if err != nil { t.Fatal(err) }
	if cfg.Listen != "[::1]:9099" { t.Fatalf("unexpected listen address %q", cfg.Listen) }
}
