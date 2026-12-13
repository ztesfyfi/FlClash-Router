package app

import (
	"errors"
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
	mu sync.Mutex
	cmd *exec.Cmd
	startedAt time.Time
	lastError string
	waitCh chan struct{}
}
func NewSupervisor(cfg Config)*Supervisor{return &Supervisor{cfg:cfg}}
func(s *Supervisor)Start()error{
	s.mu.Lock();defer s.mu.Unlock()
	if s.cmd!=nil{return nil}
	if _,err:=os.Stat(s.cfg.MihomoBinary);err!=nil{return fmt.Errorf("Mihomo binary unavailable: %w",err)}
	if err:=os.MkdirAll(s.cfg.MihomoHome,0755);err!=nil{return err}
	if err:=os.MkdirAll(filepath.Dir(s.cfg.ConfigFile),0755);err!=nil{return err}
	cmd:=exec.Command(s.cfg.MihomoBinary,"-d",s.cfg.MihomoHome,"-f",s.cfg.ConfigFile)
	cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr;cmd.SysProcAttr=&syscall.SysProcAttr{Setpgid:true}
	if err:=cmd.Start();err!=nil{return err}
	s.cmd=cmd;s.startedAt=time.Now();s.lastError="";s.waitCh=make(chan struct{});waitCh:=s.waitCh
	go func(){err:=cmd.Wait();s.mu.Lock();if s.cmd==cmd{s.cmd=nil;s.startedAt=time.Time{};if err!=nil{s.lastError=err.Error()}};s.mu.Unlock();close(waitCh)}()
	return nil
}
func(s *Supervisor)Stop()error{
	s.mu.Lock();cmd,waitCh:=s.cmd,s.waitCh;s.cmd=nil;s.waitCh=nil;s.startedAt=time.Time{};s.mu.Unlock()
	if cmd!=nil&&cmd.Process!=nil{_ = cmd.Process.Signal(syscall.SIGTERM);if waitCh!=nil{select{case <-waitCh:case <-time.After(8*time.Second):_ = cmd.Process.Kill();<-waitCh}}}
	return nil
}
func(s *Supervisor)Restart()error{_ = s.Stop();return s.Start()}
func(s *Supervisor)Status()map[string]any{
	s.mu.Lock();defer s.mu.Unlock();running:=s.cmd!=nil
	v:=map[string]any{"running":running,"pid":0,"started_at":nil,"last_error":s.lastError,"engine":"mihomo"}
	if running{v["pid"]=s.cmd.Process.Pid;v["started_at"]=s.startedAt.UTC().Format(time.RFC3339)};return v
}
func(s *Supervisor)ValidateConfig(path string)error{
	cmd:=exec.Command(s.cfg.MihomoBinary,"-t","-d",s.cfg.MihomoHome,"-f",path)
	out,err:=cmd.CombinedOutput();if err!=nil{return fmt.Errorf("Mihomo config validation failed: %w: %s",err,string(out))};return nil
}
func(s *Supervisor)ConfigPath()string{return s.cfg.ConfigFile}
func(s *Supervisor)SetError(err error){s.mu.Lock();defer s.mu.Unlock();if err!=nil{s.lastError=err.Error()}}
func(s *Supervisor)ErrStopped()error{return errors.New("Mihomo is stopped")}
