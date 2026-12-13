package app

import (
	"encoding/json"
	"errors"
	"os"
)

type Config struct {
	Listen string `json:"listen"`
	CoreBinary string `json:"core_binary"`
	CoreHome string `json:"core_home"`
	CoreSocket string `json:"core_socket"`
	ConfigFile string `json:"config_file"`
	StartupCore bool `json:"startup_core"`
}

func DefaultConfig() Config {
	return Config{Listen:"127.0.0.1:9099",CoreBinary:"/usr/bin/flclash-core",CoreHome:"/etc/flclash-router",CoreSocket:"/var/run/flclash-router/core.sock",ConfigFile:"/etc/flclash-router/config.yaml"}
}
func LoadConfig(path string) (Config,error) {
	cfg:=DefaultConfig()
	data,err:=os.ReadFile(path)
	if err!=nil { if errors.Is(err,os.ErrNotExist){return cfg,nil}; return cfg,err }
	if err=json.Unmarshal(data,&cfg);err!=nil{return cfg,err}
	if cfg.Listen==""||cfg.CoreBinary==""||cfg.CoreHome==""||cfg.CoreSocket==""||cfg.ConfigFile==""{return cfg,errors.New("required path or listen setting is empty")}
	return cfg,nil
}
