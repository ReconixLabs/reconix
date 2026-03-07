package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/ReconixLabs/reconix/internal/core"
	"github.com/ReconixLabs/reconix/internal/utils"
)

func main() {
	target := flag.String("target", "", "Target domain to recon (required)")
	configPath := flag.String("config", "configs/config.yaml", "Path to config file")
	outputFormat := flag.String("output", "table", "Output format: json or table")
	flag.Parse()

	if *target == "" {
		fmt.Fprintln(os.Stderr, "Error: -target flag is required")
		flag.Usage()
		os.Exit(1)
	}

	logger := utils.NewLogger()
	cfg, err := utils.LoadConfig(*configPath)
	if err != nil {
		logger.Warnf("Could not load config from %s, using defaults: %v", *configPath, err)
		cfg = utils.DefaultConfig()
	}

	engine := core.NewEngine(cfg, logger)
	results, err := engine.Run(*target)
	if err != nil {
		logger.Errorf("Engine error: %v", err)
		os.Exit(1)
	}

	if err := results.Print(*outputFormat); err != nil {
		logger.Errorf("Output error: %v", err)
		os.Exit(1)
	}
}
