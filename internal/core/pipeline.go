package core

import (
	"github.com/ReconixLabs/reconix/internal/modules"
	"github.com/ReconixLabs/reconix/internal/utils"
	"github.com/ReconixLabs/reconix/pkg/output"
)

// Pipeline runs the full sequence of recon modules and collects results.
type Pipeline struct {
	cfg    *utils.Config
	logger *utils.Logger
}

// NewPipeline creates a new Pipeline with the provided configuration and logger.
func NewPipeline(cfg *utils.Config, logger *utils.Logger) *Pipeline {
	return &Pipeline{cfg: cfg, logger: logger}
}

// Execute runs all recon modules in sequence and returns the aggregated results.
func (p *Pipeline) Execute(target string) (*output.Results, error) {
	results := &output.Results{Target: target}

	p.logger.Infof("Running subdomain enumeration...")
	results.Subdomains = modules.EnumerateSubdomains(
		target, p.cfg.Wordlist, p.cfg.Concurrency, p.logger,
	)

	p.logger.Infof("Running DNS lookup...")
	results.DNS = modules.LookupDNS(
		target, p.cfg.DNS.Resolvers, p.cfg.DNS.Timeout, p.logger,
	)

	p.logger.Infof("Running port scan...")
	results.Ports = modules.ScanPorts(
		target, p.cfg.PortScan.Ports, p.cfg.PortScan.Timeout, p.logger,
	)

	p.logger.Infof("Running HTTP probe...")
	results.HTTP = modules.ProbeHTTP(
		target, p.cfg.HTTP.Timeout, p.cfg.HTTP.UserAgents, p.logger,
	)

	p.logger.Infof("Running WHOIS lookup...")
	results.Whois = modules.LookupWhois(target, p.logger)

	p.logger.Infof("Pipeline complete for %s", target)
	return results, nil
}
