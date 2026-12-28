package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

type Config struct {
	Listen       string `json:"listen"`
	MihomoBinary string `json:"mihomo_binary"`
	MihomoHome   string `json:"mihomo_home"`
	ConfigFile   string `json:"config_file"`
	StartupCore  bool   `json:"startup_core"`
	Controller   string `json:"controller"`
}

func DefaultConfig() Config {
	return Config{
		Listen:       "127.0.0.1:9099",
		MihomoBinary: "/usr/bin/mihomo",
		MihomoHome:   "/etc/flclash-router",
		ConfigFile:   "/etc/flclash-router/config.yaml",
		Controller:   "http://127.0.0.1:9090",
	}
}

func LoadConfig(path string) (Config, error) {
	cfg := DefaultConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	if cfg.Listen == "" || cfg.MihomoBinary == "" || cfg.MihomoHome == "" || cfg.ConfigFile == "" || cfg.Controller == "" {
		return cfg, errors.New("required path or listen setting is empty")
	}
	host, _, err := net.SplitHostPort(cfg.Listen)
	if err != nil {
		return cfg, fmt.Errorf("invalid management listen address: %w", err)
	}
	ip := net.ParseIP(host)
	if !strings.EqualFold(host, "localhost") && (ip == nil || !ip.IsLoopback()) {
		return cfg, errors.New("management API must bind to a loopback address until authentication and ACL are implemented")
	}
	return cfg, nil
}
