package main

import (
	"flag"
	"log"
	"os"

	"github.com/ztesfyfi/FlClash-Router/internal/app"
)

func main() {
	configPath := flag.String("config", "/etc/flclash-router/config.json", "routerd config path")
	flag.Parse()
	cfg, err := app.LoadConfig(*configPath)
	if err != nil { log.Printf("configuration: %v", err); os.Exit(1) }
	if err := app.Run(cfg); err != nil { log.Printf("routerd: %v", err); os.Exit(1) }
}
