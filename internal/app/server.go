package app

import (
	"embed"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

//go:embed web/*
var dashboard embed.FS

type Server struct {
	cfg Config
	core *Supervisor
	configMu sync.Mutex
}

func Run(cfg Config) error {
	if err := os.MkdirAll(cfg.MihomoHome, 0755); err != nil { return err }
	if _, err := os.Stat(cfg.ConfigFile); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(cfg.ConfigFile), 0755); err != nil { return err }
		if err := os.WriteFile(cfg.ConfigFile, []byte(defaultYAML), 0600); err != nil { return err }
	}
	core := NewSupervisor(cfg)
	if cfg.StartupCore {
		if err := core.Start(); err != nil { core.SetError(err); log.Printf("Mihomo startup: %v", err) }
	}
	s := &Server{cfg: cfg, core: core}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/status", s.status)
	mux.HandleFunc("/api/v1/core/start", s.start)
	mux.HandleFunc("/api/v1/core/stop", s.stop)
	mux.HandleFunc("/api/v1/core/restart", s.restart)
	mux.HandleFunc("/api/v1/traffic", s.traffic)
	mux.HandleFunc("/api/v1/logs", s.logs)
	mux.HandleFunc("/api/v1/config", s.config)
	mux.HandleFunc("/api/v1/config/validate", s.validate)
	mux.HandleFunc("/", s.index)
	srv := &http.Server{Addr: cfg.Listen, Handler: headers(mux), ReadHeaderTimeout: 5*time.Second}
	log.Printf("FlClash-Router dashboard listening on %s", cfg.Listen)
	ctx, stopSignals := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSignals()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		_ = core.Stop()
		_ = srv.Shutdown(shutdownCtx)
	}()
	err := srv.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func only(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method != method {
		w.Header().Set("Allow", method)
		reply(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return false
	}
	return true
}
func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	if !only(w, r, http.MethodGet) { return }
	v := s.core.Status()
	v["version"] = "0.2.0-dev"
	reply(w, http.StatusOK, v)
}
func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	if !only(w, r, http.MethodPost) { return }
	if err := s.core.Start(); err != nil { s.core.SetError(err); reply(w, 500, map[string]string{"error": err.Error()}); return }
	reply(w, 200, s.core.Status())
}
func (s *Server) stop(w http.ResponseWriter, r *http.Request) {
	if !only(w, r, http.MethodPost) { return }
	if err := s.core.Stop(); err != nil { s.core.SetError(err); reply(w, 500, map[string]string{"error": err.Error()}); return }
	reply(w, 200, s.core.Status())
}
func (s *Server) restart(w http.ResponseWriter, r *http.Request) {
	if !only(w, r, http.MethodPost) { return }
	if err := s.core.Restart(); err != nil { s.core.SetError(err); reply(w, 500, map[string]string{"error": err.Error()}); return }
	reply(w, 200, s.core.Status())
}
func (s *Server) traffic(w http.ResponseWriter, r *http.Request) {
	if !only(w, r, http.MethodGet) { return }
	reply(w, http.StatusNotImplemented, map[string]string{"error": "Mihomo WebSocket /traffic adapter is not implemented"})
}
func (s *Server) logs(w http.ResponseWriter, r *http.Request) {
	if !only(w, r, http.MethodGet) { return }
	reply(w, http.StatusNotImplemented, map[string]string{"error": "Mihomo WebSocket /logs adapter is not implemented"})
}
func (s *Server) config(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		b, err := os.ReadFile(s.cfg.ConfigFile)
		if err != nil { reply(w, 500, map[string]string{"error": err.Error()}); return }
		w.Header().Set("Content-Type", "text/yaml; charset=utf-8")
		_, _ = w.Write(b)
	case http.MethodPut:
		s.configMu.Lock()
		defer s.configMu.Unlock()
		b, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
		if err != nil { reply(w, 400, map[string]string{"error": err.Error()}); return }
		if err := s.saveValidatedConfig(b); err != nil { reply(w, 400, map[string]string{"error": err.Error()}); return }
		reply(w, 200, map[string]bool{"saved": true, "restart_required": true})
	default:
		w.Header().Set("Allow", "GET, PUT")
		reply(w, 405, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) saveValidatedConfig(data []byte) error {
	if len(data) == 0 { return fmt.Errorf("configuration must not be empty") }
	if err := os.MkdirAll(filepath.Dir(s.cfg.ConfigFile), 0755); err != nil { return err }
	tmp, err := os.CreateTemp(filepath.Dir(s.cfg.ConfigFile), ".config-validate-*.yaml")
	if err != nil { return err }
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err := tmp.Chmod(0600); err != nil { _ = tmp.Close(); return err }
	if _, err := tmp.Write(data); err != nil { _ = tmp.Close(); return err }
	if err := tmp.Sync(); err != nil { _ = tmp.Close(); return err }
	if err := tmp.Close(); err != nil { return err }
	if err := s.core.ValidateConfig(tmpPath); err != nil { return err }
	if err := os.Rename(tmpPath, s.cfg.ConfigFile); err != nil { return err }
	return nil
}

func (s *Server) validate(w http.ResponseWriter, r *http.Request) {
	if !only(w, r, http.MethodPost) { return }
	if err := s.core.ValidateConfig(s.cfg.ConfigFile); err != nil {
		reply(w, 400, map[string]string{"error": err.Error(), "valid": "false"})
		return
	}
	reply(w, 200, map[string]bool{"valid": true})
}
func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" { http.NotFound(w, r); return }
	b, err := dashboard.ReadFile("web/index.html")
	if err != nil { http.Error(w, "dashboard unavailable", 500); return }
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}
const defaultYAML = `mixed-port: 7890
allow-lan: false
mode: rule
log-level: info
ipv6: false
external-controller: 127.0.0.1:9090
`
