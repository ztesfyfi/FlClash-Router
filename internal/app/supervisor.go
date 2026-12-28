package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

type Supervisor struct {
	cfg Config
	opMu sync.Mutex
	mu sync.Mutex
	cmd *exec.Cmd
	startedAt time.Time
	lastError string
	waitCh chan struct{}
}

func NewSupervisor(cfg Config) *Supervisor { return &Supervisor{cfg: cfg} }

func (s *Supervisor) Start() error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	return s.startLocked()
}

func (s *Supervisor) startLocked() error {
	s.mu.Lock()
	if s.cmd != nil {
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()

	if _, err := os.Stat(s.cfg.MihomoBinary); err != nil {
		return fmt.Errorf("Mihomo binary unavailable: %w", err)
	}
	if err := os.MkdirAll(s.cfg.MihomoHome, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.cfg.ConfigFile), 0755); err != nil {
		return err
	}
	cmd := exec.Command(s.cfg.MihomoBinary, "-d", s.cfg.MihomoHome, "-f", s.cfg.ConfigFile)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return err
	}

	waitCh := make(chan struct{})
	s.mu.Lock()
	s.cmd, s.waitCh, s.startedAt, s.lastError = cmd, waitCh, time.Now(), ""
	s.mu.Unlock()

	go func() {
		err := cmd.Wait()
		s.mu.Lock()
		if s.cmd == cmd {
			s.cmd = nil
			s.waitCh = nil
			s.startedAt = time.Time{}
			if err != nil {
				s.lastError = err.Error()
			}
		}
		s.mu.Unlock()
		close(waitCh)
	}()
	return nil
}

func (s *Supervisor) Stop() error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	return s.stopLocked()
}

func (s *Supervisor) stopLocked() error {
	s.mu.Lock()
	cmd, waitCh := s.cmd, s.waitCh
	s.mu.Unlock()
	if cmd == nil || cmd.Process == nil {
		return nil
	}

	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil && err != os.ErrProcessDone {
		// A concurrent process exit is handled by the waiter below.
	}
	if waitCh != nil {
		select {
		case <-waitCh:
		case <-time.After(8 * time.Second):
			_ = cmd.Process.Kill()
			<-waitCh
		}
	}
	return nil
}

func (s *Supervisor) Restart() error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	if err := s.stopLocked(); err != nil {
		return err
	}
	return s.startLocked()
}

func (s *Supervisor) Status() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	running := s.cmd != nil
	v := map[string]any{"running": running, "pid": 0, "started_at": nil, "last_error": s.lastError, "engine": "mihomo"}
	if running {
		v["pid"] = s.cmd.Process.Pid
		v["started_at"] = s.startedAt.UTC().Format(time.RFC3339)
	}
	return v
}

func (s *Supervisor) ValidateConfig(path string) error {
	cmd := exec.Command(s.cfg.MihomoBinary, "-t", "-d", s.cfg.MihomoHome, "-f", path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("Mihomo config validation failed: %w: %s", err, string(out))
	}
	return nil
}

func (s *Supervisor) ConfigPath() string { return s.cfg.ConfigFile }

func (s *Supervisor) SetError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.lastError = err.Error()
	}
}
