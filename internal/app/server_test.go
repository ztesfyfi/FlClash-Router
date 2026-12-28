package app

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fakeMihomo(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "mihomo")
	script := `#!/bin/sh
if [ "$1" = "-t" ]; then
  case "$(cat "$5" 2>/dev/null)" in
    *invalid*) echo "invalid config" >&2; exit 2 ;;
  esac
  exit 0
fi
exec sleep 0.2
`
	if err := os.WriteFile(path, []byte(script), 0755); err != nil { t.Fatal(err) }
	return path
}

func TestSaveValidatedConfigKeepsOldConfigOnFailure(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("old: true\n"), 0600); err != nil { t.Fatal(err) }
	cfg := DefaultConfig()
	cfg.MihomoBinary = fakeMihomo(t)
	cfg.MihomoHome = dir
	cfg.ConfigFile = cfgPath
	s := &Server{cfg: cfg, core: NewSupervisor(cfg)}

	err := s.saveValidatedConfig([]byte("invalid: true\n# invalid\n"))
	if err == nil || !strings.Contains(err.Error(), "validation failed") { t.Fatalf("expected validation error, got %v", err) }
	got, err := os.ReadFile(cfgPath)
	if err != nil { t.Fatal(err) }
	if string(got) != "old: true\n" { t.Fatalf("old config changed after invalid candidate: %q", got) }
}

func TestSaveValidatedConfigAtomicallyReplacesValidConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("old: true\n"), 0600); err != nil { t.Fatal(err) }
	cfg := DefaultConfig()
	cfg.MihomoBinary = fakeMihomo(t)
	cfg.MihomoHome = dir
	cfg.ConfigFile = cfgPath
	s := &Server{cfg: cfg, core: NewSupervisor(cfg)}

	if err := s.saveValidatedConfig([]byte("new: true\n")); err != nil { t.Fatal(err) }
	got, err := os.ReadFile(cfgPath)
	if err != nil { t.Fatal(err) }
	if string(got) != "new: true\n" { t.Fatalf("unexpected config: %q", got) }
}

func TestSupervisorStartStopRestart(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MihomoBinary = fakeMihomo(t)
	cfg.MihomoHome = t.TempDir()
	cfg.ConfigFile = filepath.Join(cfg.MihomoHome, "config.yaml")
	if err := os.WriteFile(cfg.ConfigFile, []byte("test: true\n"), 0600); err != nil { t.Fatal(err) }
	s := NewSupervisor(cfg)
	if err := s.Start(); err != nil { t.Fatal(err) }
	if !s.Status()["running"].(bool) { t.Fatal("expected running after Start") }
	if err := s.Restart(); err != nil { t.Fatal(err) }
	if !s.Status()["running"].(bool) { t.Fatal("expected running after Restart") }
	if err := s.Stop(); err != nil { t.Fatal(err) }
	deadline := time.Now().Add(time.Second)
	for s.Status()["running"].(bool) && time.Now().Before(deadline) { time.Sleep(10*time.Millisecond) }
	if s.Status()["running"].(bool) { t.Fatal("process still reported running after Stop") }
}

func TestConfigPutRejectsInvalidCandidate(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	_ = os.WriteFile(cfgPath, []byte("old: true\n"), 0600)
	cfg := DefaultConfig()
	cfg.MihomoBinary, cfg.MihomoHome, cfg.ConfigFile = fakeMihomo(t), dir, cfgPath
	s := &Server{cfg: cfg, core: NewSupervisor(cfg)}
	req := httptest.NewRequest("PUT", "/api/v1/config", strings.NewReader("invalid: true\n"))
	rec := httptest.NewRecorder()
	s.config(rec, req)
	if rec.Code != 400 { t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String()) }
	got, _ := os.ReadFile(cfgPath)
	if string(got) != "old: true\n" { t.Fatalf("invalid PUT changed active config: %q", got) }
}
