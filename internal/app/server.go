package app

import (
	"embed"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

//go:embed web/*
var dashboard embed.FS

type Server struct{ cfg Config; core *Supervisor }

func Run(cfg Config)error{
	if err:=os.MkdirAll(cfg.CoreHome,0755);err!=nil{return err}
	if _,err:=os.Stat(cfg.ConfigFile);os.IsNotExist(err){
		if err:=os.MkdirAll(filepath.Dir(cfg.ConfigFile),0755);err!=nil{return err}
		if err:=os.WriteFile(cfg.ConfigFile,[]byte(defaultYAML),0600);err!=nil{return err}
	}
	core:=NewSupervisor(cfg)
	if cfg.StartupCore{if err:=core.Start();err!=nil{core.SetError(err);log.Printf("Core startup: %v",err)}}
	s:=&Server{cfg:cfg,core:core};mux:=http.NewServeMux()
	mux.HandleFunc("/api/v1/status",s.status);mux.HandleFunc("/api/v1/core/start",s.start);mux.HandleFunc("/api/v1/core/stop",s.stop);mux.HandleFunc("/api/v1/core/restart",s.restart)
	mux.HandleFunc("/api/v1/traffic",s.traffic);mux.HandleFunc("/api/v1/logs",s.logs);mux.HandleFunc("/api/v1/config",s.config);mux.HandleFunc("/api/v1/config/validate",s.validate);mux.HandleFunc("/",s.index)
	srv:=&http.Server{Addr:cfg.Listen,Handler:headers(mux),ReadHeaderTimeout:5*time.Second}
	log.Printf("FlClash-Router dashboard listening on %s",cfg.Listen)
	return srv.ListenAndServe()
}
func headers(next http.Handler)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("X-Frame-Options","DENY");w.Header().Set("Referrer-Policy","no-referrer");next.ServeHTTP(w,r)})}
func reply(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(v)}
func only(w http.ResponseWriter,r *http.Request,m string)bool{if r.Method!=m{w.Header().Set("Allow",m);reply(w,405,map[string]string{"error":"method not allowed"});return false};return true}
func(s *Server)status(w http.ResponseWriter,r *http.Request){if !only(w,r,"GET"){return};v:=s.core.Status();v["version"]="0.1.0-dev";reply(w,200,v)}
func(s *Server)start(w http.ResponseWriter,r *http.Request){if !only(w,r,"POST"){return};if err:=s.core.Start();err!=nil{s.core.SetError(err);reply(w,500,map[string]string{"error":err.Error()});return};reply(w,200,s.core.Status())}
func(s *Server)stop(w http.ResponseWriter,r *http.Request){if !only(w,r,"POST"){return};_ = s.core.Stop();reply(w,200,s.core.Status())}
func(s *Server)restart(w http.ResponseWriter,r *http.Request){if !only(w,r,"POST"){return};if err:=s.core.Restart();err!=nil{s.core.SetError(err);reply(w,500,map[string]string{"error":err.Error()});return};reply(w,200,s.core.Status())}
func(s *Server)traffic(w http.ResponseWriter,r *http.Request){if !only(w,r,"GET"){return};var v any;if err:=s.core.Call("traffic.current",map[string]bool{"only-proxy":false},&v);err!=nil{reply(w,503,map[string]string{"error":err.Error()});return};reply(w,200,v)}
func(s *Server)logs(w http.ResponseWriter,r *http.Request){if !only(w,r,"GET"){return};reply(w,200,map[string]any{"available":false,"message":"Core event streaming is scheduled for the next milestone; process logs are available through logread."})}
func(s *Server)config(w http.ResponseWriter,r *http.Request){
	switch r.Method{
	case "GET":b,err:=os.ReadFile(s.cfg.ConfigFile);if err!=nil{reply(w,500,map[string]string{"error":err.Error()});return};w.Header().Set("Content-Type","text/yaml; charset=utf-8");_,_=w.Write(b)
	case "PUT":b,err:=io.ReadAll(io.LimitReader(r.Body,2<<20));if err!=nil{reply(w,400,map[string]string{"error":err.Error()});return};tmp:=s.cfg.ConfigFile+".tmp";if err=os.WriteFile(tmp,b,0600);err!=nil{reply(w,500,map[string]string{"error":err.Error()});return};if err=os.Rename(tmp,s.cfg.ConfigFile);err!=nil{reply(w,500,map[string]string{"error":err.Error()});return};reply(w,200,map[string]bool{"saved":true})
	default:w.Header().Set("Allow","GET, PUT");reply(w,405,map[string]string{"error":"method not allowed"})
	}
}
func(s *Server)validate(w http.ResponseWriter,r *http.Request){if !only(w,r,"POST"){return};if err:=s.core.ValidateConfig(s.cfg.ConfigFile);err!=nil{reply(w,400,map[string]string{"error":err.Error(),"valid":"false"});return};reply(w,200,map[string]bool{"valid":true})}
func(s *Server)index(w http.ResponseWriter,r *http.Request){if r.URL.Path!="/"&&r.URL.Path!="/index.html"{http.NotFound(w,r);return};b,err:=dashboard.ReadFile("web/index.html");if err!=nil{http.Error(w,"dashboard unavailable",500);return};w.Header().Set("Content-Type","text/html; charset=utf-8");_,_=w.Write(b)}
const defaultYAML=`mixed-port: 7890
allow-lan: false
mode: rule
log-level: info
ipv6: false
external-controller: 127.0.0.1:9090
`
