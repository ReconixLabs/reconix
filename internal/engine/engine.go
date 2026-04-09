package engine

import (
	"fmt"
	"os"

	"reconix/internal/config"
	"reconix/internal/scanner"
	"reconix/internal/templates"
)

// Engine orchestrates all reconnaissance phases against a target.
type Engine struct {
	Config *config.Config
}

// NewEngine returns an Engine with default configuration.
func NewEngine() *Engine {
	return &Engine{Config: config.Default()}
}

// NewEngineWithConfig returns an Engine using the provided configuration.
func NewEngineWithConfig(cfg *config.Config) *Engine {
	return &Engine{Config: cfg}
}

// Run executes all recon phases sequentially.
func (e *Engine) Run(target Target) error {

	threads := e.Config.Threads

	// ── Phase 1: Passive recon (DNS, WHOIS, subdomain brute-force) ─────────
	fmt.Println("[*] Phase 1: Passive recon")

	RunWorkers([]func(){
		func() { scanner.RunDNS(target.Domain) },
		func() { scanner.RunWhois(target.Domain) },
		func() { scanner.RunSubdomain(target.Domain) },
	}, threads)

	// ── Phase 2: Port scan ──────────────────────────────────────────────────
	fmt.Println("[*] Phase 2: Port scan")
 
	var portJobs []func()
	for _, p := range e.Config.Ports {
		port := p
		portJobs = append(portJobs, func() {
			scanner.ScanPort(target.Domain, port)
		})
	}
	RunWorkers(portJobs, threads)

	// ── Phase 3: HTTP probe ─────────────────────────────────────────────────
	fmt.Println("[*] Phase 3: HTTP probe")
	scanner.Fetch(target.BaseURL) 

	// ── Phase 4: Crawl ──────────────────────────────────────────────────────
	fmt.Println("[*] Phase 4: Crawl")
	links := scanner.Crawl(target.BaseURL)

	// Extract params from all crawled URLs that carry a query string.
	for _, link := range links {
		if scanner.HasQueryParams(link) {
			scanner.ExtractParams(link)
		}
	}

	// ── Phase 5: JS endpoint extraction ────────────────────────────────────
	fmt.Println("[*] Phase 5: JS extraction")

	var jsJobs []func()
	for _, link := range links {
		if scanner.IsJSURL(link) {
			l := link
			jsJobs = append(jsJobs, func() { scanner.ExtractJS(l) })
		}
	}
	RunWorkers(jsJobs, threads)

	// ── Phase 6: Path fuzzing ───────────────────────────────────────────────
	fmt.Println("[*] Phase 6: Fuzz")

	wordlistContent := ""
	// If a custom wordlist file is configured, read it; otherwise the empty
	// string signals RunFuzz to fall back to its embedded default.
	if e.Config.FuzzWordlist != "" {
		data, err := os.ReadFile(e.Config.FuzzWordlist)
		if err == nil {
			wordlistContent = string(data)
		}
	}
	scanner.RunFuzz(target.BaseURL, wordlistContent)

	// ── Phase 7: Template-based vulnerability checks ────────────────────────
	fmt.Println("[*] Phase 7: Template scan")

	templatesList, err := templates.LoadTemplates(e.Config.TemplatesDir)
	if err != nil {
		// Non-fatal: log and continue if templates directory is missing/empty.
		fmt.Println("[!] Templates:", err)
	} else {
		var templateJobs []func()
		for _, t := range templatesList {
			tmpl := t
			templateJobs = append(templateJobs, func() {
				templates.Execute(tmpl, target.BaseURL)
			})
		}
		RunWorkers(templateJobs, threads)
	}

	// ── Phase 8: Infrastructure & Cloud ─────────────────────────────────────
	fmt.Println("[*] Phase 8: Cloud & Infrastructure")

	RunWorkers([]func(){
		func() { scanner.RunSSLEnum(target.Domain) },
		func() { scanner.RunCloudEnum(target.Domain) },
	}, threads)

	return nil
}
