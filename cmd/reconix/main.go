package main

import (
	"flag"
	"fmt"
	"os"

	"reconix/internal/config"
	"reconix/internal/engine"
	"reconix/internal/httpclient"
	"reconix/internal/logger"
)

func main() {

	logger.PrintBanner()

	configPath := flag.String("config", "config/config.yaml", "path to config file")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("Usage: reconix [flags] <target>")
		fmt.Println()
		flag.PrintDefaults()
		os.Exit(1)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Println("[!] Failed to load config:", err)
		os.Exit(1)
	}

	// Apply the configured HTTP timeout to the shared client.
	httpclient.SetTimeout(cfg.Timeout)

	target := engine.ParseTarget(args[0])

	e := engine.NewEngineWithConfig(cfg)

	if err := e.Run(target); err != nil {
		fmt.Println("[!] Error:", err)
		os.Exit(1)
	}
}
