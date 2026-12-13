package app

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	coreipc "github.com/ztesfyfi/FlClash-Router/internal/core"
)

type Supervisor struct {
	cfg Config
	mu sync.Mutex
	cmd *exec.Cmd
	listener *net.UnixListener
	client *coreipc.Client
	startedAt time.Time
	lastError string
	waitCh chan struct{}
}
func NewSupervisor(cfg Config)*Supervisor{return &Supervisor{cfg:cfg}}
func(s *Supervisor)Start()error{
	s.mu.Lock();defer s.mu.Unlock()
	if s.client!=nil{return nil}
	if _,err:=os.Stat(s.cfg.CoreBinary);err!=nil{return fmt.Errorf("FlClash Core binary unavailable: %w",err)}
	if err:=os.MkdirAll(s.cfg.CoreHome,0755);err!=nil{return err}
	if err:=os.MkdirAll(filepath.Dir(s.cfg.CoreSocket),0755);err!=nil{return err}
	_ = os.Remove(s.cfg.CoreSocket)
	ln,err:=net.ListenUnix("unix",&net.UnixAddr{Name:s.cfg.CoreSocket,Net:"unix"});if err!=nil{return err}
	_ = os.Chmod(s.cfg.CoreSocket,0600);_ = ln.SetDeadline(time.Now().Add(15*time.Second))
	cmd:=exec.Command(s.cfg.CoreBinary,s.cfg.CoreSocket);cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr;cmd.SysProcAttr=&syscall.SysProcAttr{Setpgid:true}
	if err=cmd.Start();err!=nil{_ = ln.Close();return err}
	conn,err:=ln.AcceptUnix()
	if err!=nil{_ = cmd.Process.Kill();_ = cmd.Wait();_ = ln.Close();return fmt.Errorf("accept Core IPC: %w",err)}
	_ = ln.SetDeadline(time.Time{});client:=coreipc.NewClient(conn)
	cleanup:=func(){_ = client.Close();_ = cmd.Process.Kill();_ = cmd.Wait();_ = ln.Close()}
	if err=client.Call("core.init",map[string]any{"home-dir":s.cfg.CoreHome,"version":0},nil);err!=nil{cleanup();return fmt.Errorf("core.init: %w",err)}
	setup:=map[string]any{"selected-map":map[string]string{},"options":map[string]any{"test-url":"","skip-cert-verify":false,"delay-test-timeout":0,"mitm-capture":false}}
	if err=client.Call("config.setup",setup,nil);err!=nil{cleanup();return fmt.Errorf("config.setup: %w",err)}
	if err=client.Call("listener.start",nil,nil);err!=nil{cleanup();return fmt.Errorf("listener.start: %w",err)}
	s.listener=ln;s.cmd=cmd;s.client=client;s.startedAt=time.Now();s.lastError="";s.waitCh=make(chan struct{})
	waitCh:=s.waitCh
	go func(){_ = cmd.Wait();s.mu.Lock();if s.cmd==cmd{s.client=nil;s.cmd=nil;s.listener=nil;s.startedAt=time.Time{}};s.mu.Unlock();close(waitCh)}()
	return nil
}
func(s *Supervisor)Stop()error{
	s.mu.Lock();client,cmd,ln,waitCh:=s.client,s.cmd,s.listener,s.waitCh;s.client=nil;s.cmd=nil;s.listener=nil;s.startedAt=time.Time{};s.waitCh=nil;s.mu.Unlock()
	if client!=nil{_ = client.Call("listener.stop",nil,nil);_ = client.Close()}
	if cmd!=nil&&cmd.Process!=nil{_ = cmd.Process.Signal(syscall.SIGTERM);if waitCh!=nil{select{case <-waitCh:case <-time.After(3*time.Second):_ = cmd.Process.Kill();<-waitCh}}}
	if ln!=nil{_ = ln.Close()};_ = os.Remove(s.cfg.CoreSocket);return nil
}
func(s *Supervisor)Restart()error{_ = s.Stop();return s.Start()}
func(s *Supervisor)Call(method string,args,out any)error{s.mu.Lock();c:=s.client;s.mu.Unlock();if c==nil{return errors.New("FlClash Core is stopped")};return c.Call(method,args,out)}
func(s *Supervisor)Status()map[string]any{
	s.mu.Lock();defer s.mu.Unlock();running:=s.client!=nil&&s.cmd!=nil
	v:=map[string]any{"running":running,"pid":0,"started_at":nil,"last_error":s.lastError}
	if running{v["pid"]=s.cmd.Process.Pid;v["started_at"]=s.startedAt.UTC().Format(time.RFC3339)};return v
}
func(s *Supervisor)ValidateConfig(path string)error{
	var message *string;if err:=s.Call("config.validate",map[string]string{"path":path},&message);err!=nil{return err};if message!=nil{return errors.New(*message)};return nil
}
func(s *Supervisor)ConfigPath()string{return s.cfg.ConfigFile}
func(s *Supervisor)SetError(err error){s.mu.Lock();defer s.mu.Unlock();if err!=nil{s.lastError=err.Error()}}
