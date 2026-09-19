package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"reconix/internal/config"
	"reconix/internal/engine"
	"reconix/internal/httpclient"
	"reconix/internal/logger"
	"reconix/internal/scanner"
	"reconix/pkg/output"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("reconix", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", "config/config.yaml", "path to config file")
	jsonOutput := flags.Bool("json", false, "write one machine-readable JSON result to stdout")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if !*jsonOutput {
		logger.PrintBanner()
	}

	positional := flags.Args()
	if len(positional) < 1 {
		if *jsonOutput {
			return writeJSONError(stdout, stderr, "", fmt.Errorf("target is required"))
		}
		fmt.Fprintln(stdout, "Usage: reconix [flags] <target>")
		fmt.Fprintln(stdout)
		flags.SetOutput(stdout)
		flags.PrintDefaults()
		return fmt.Errorf("target is required")
	}
	target := engine.ParseTarget(positional[0])

	cfg, err := config.Load(*configPath)
	if err != nil {
		if *jsonOutput {
			return writeJSONError(stdout, stderr, target.Input, fmt.Errorf("failed to load config: %w", err))
		}
		fmt.Fprintln(stdout, "[!] Failed to load config:", err)
		return err
	}

	// Apply the configured HTTP timeout to the shared client.
	httpclient.SetTimeout(cfg.Timeout)

	e := engine.NewEngineWithConfig(cfg)

	if *jsonOutput {
		engine.SetOutput(stderr)
		result, err := e.RunResult(target)
		if err != nil {
			return writeJSONError(stdout, stderr, target.Input, err)
		}
		if err := output.WriteJSON(stdout, result); err != nil {
			fmt.Fprintln(stderr, "[!] Failed to encode result:", err)
			return err
		}
		return nil
	}

	engine.SetOutput(stdout)
	if err := e.Run(target); err != nil {
		fmt.Fprintln(stdout, "[!] Error:", err)
		return err
	}
	return nil
}

func writeJSONError(stdout, stderr io.Writer, target string, err error) error {
	now := time.Now().UTC()
	result := engine.ScanResult{
		SchemaVersion: "1.0",
		Scan:          engine.ScanMetadata{Target: target, StartedAt: now, CompletedAt: now},
		Results:       map[string][]scanner.Observation{},
		Error:         err.Error(),
	}
	if encodeErr := output.WriteJSON(stdout, result); encodeErr != nil {
		fmt.Fprintln(stderr, "[!] Failed to encode error result:", encodeErr)
		return err
	}
	fmt.Fprintln(stderr, "[!] Error:", err)
	return err
}
