package core

import (
	"github.com/ReconixLabs/reconix/internal/modules"
	"github.com/ReconixLabs/reconix/internal/utils"
	"github.com/ReconixLabs/reconix/pkg/output"
)

// Engine orchestrates the full reconnaissance pipeline.
type Engine struct {
	cfg    *utils.Config
	logger *utils.Logger
}

// NewEngine creates a new Engine with the provided configuration and logger.
func NewEngine(cfg *utils.Config, logger *utils.Logger) *Engine {
	return &Engine{cfg: cfg, logger: logger}
}

// Run executes all recon modules against the target and returns the aggregated results.
func (e *Engine) Run(target string) (*output.Results, error) {
	e.logger.Infof("Starting recon on target: %s", target)

	pipeline := NewPipeline(e.cfg, e.logger)
	return pipeline.Execute(target)
}

// RunModules allows selectively running specific modules (subdomain, dns, ports, http, whois).
func (e *Engine) RunModules(target string, selected []string) (*output.Results, error) {
	results := &output.Results{Target: target}

	for _, mod := range selected {
		switch mod {
		case "subdomain":
			results.Subdomains = modules.EnumerateSubdomains(
				target, e.cfg.Wordlist, e.cfg.Concurrency, e.logger,
			)
		case "dns":
			results.DNS = modules.LookupDNS(
				target, e.cfg.DNS.Resolvers, e.cfg.DNS.Timeout, e.logger,
			)
		case "ports":
			results.Ports = modules.ScanPorts(
				target, e.cfg.PortScan.Ports, e.cfg.PortScan.Timeout, e.logger,
			)
		case "http":
			results.HTTP = modules.ProbeHTTP(
				target, e.cfg.HTTP.Timeout, e.cfg.HTTP.UserAgents, e.logger,
			)
		case "whois":
			results.Whois = modules.LookupWhois(target, e.logger)
		default:
			e.logger.Warnf("Unknown module: %s", mod)
		}
	}
	return results, nil
}
