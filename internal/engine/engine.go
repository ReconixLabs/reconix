package engine

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"reconix/internal/config"
	"reconix/internal/scanner"
	"reconix/internal/templates"
)

var diagnosticOutput io.Writer = os.Stdout

func SetOutput(output io.Writer) {
	diagnosticOutput = output
	scanner.SetOutput(output)
}

func printDiagnostic(values ...any) { _, _ = fmt.Fprintln(diagnosticOutput, values...) }

// Engine orchestrates all reconnaissance phases against a target.
type Engine struct {
	Config *config.Config
}

func NewEngine() *Engine { return &Engine{Config: config.Default()} }

func NewEngineWithConfig(cfg *config.Config) *Engine { return &Engine{Config: cfg} }

// Run preserves the original CLI behavior and discards collected observations.
func (e *Engine) Run(target Target) error {
	_, err := e.RunResult(target)
	return err
}

// RunResult executes all phases and returns the same discoveries emitted by the CLI.
func (e *Engine) RunResult(target Target) (ScanResult, error) {
	started := time.Now().UTC()
	result := ScanResult{
		SchemaVersion: "1.0",
		Scan:          ScanMetadata{Target: target.Input, StartedAt: started},
		Results: map[string][]scanner.Observation{
			"dns": {}, "whois": {}, "subdomains": {}, "port": {}, "http": {},
			"crawl": {}, "parameters": {}, "javascript": {}, "fuzzing": {},
			"templates": {}, "ssl": {}, "cloud": {},
		},
	}
	threads := e.Config.Threads

	printDiagnostic("[*] Phase 1: Passive recon")
	var dns, whois, subdomains []scanner.Observation
	RunWorkers([]func(){
		func() { dns = scanner.RunDNS(target.Domain) },
		func() { whois = scanner.RunWhois(target.Domain) },
		func() { subdomains = scanner.RunSubdomain(target.Domain) },
	}, threads)
	result.Results["dns"] = dns
	result.Results["whois"] = whois
	result.Results["subdomains"] = subdomains

	printDiagnostic("[*] Phase 2: Port scan")
	var ports []scanner.Observation
	var portsMu sync.Mutex
	var portJobs []func()
	for _, p := range e.Config.Ports {
		port := p
		portJobs = append(portJobs, func() {
			observations := scanner.ScanPort(target.Domain, port)
			portsMu.Lock()
			ports = append(ports, observations...)
			portsMu.Unlock()
		})
	}
	RunWorkers(portJobs, threads)
	result.Results["port"] = ports

	printDiagnostic("[*] Phase 3: HTTP probe")
	result.Results["http"] = scanner.Fetch(target.BaseURL)

	printDiagnostic("[*] Phase 4: Crawl")
	links, crawl := scanner.Crawl(target.BaseURL)
	result.Results["crawl"] = crawl
	for _, link := range links {
		if scanner.HasQueryParams(link) {
			result.Results["parameters"] = append(result.Results["parameters"], scanner.ExtractParams(link)...)
		}
	}

	printDiagnostic("[*] Phase 5: JS extraction")
	var javascript []scanner.Observation
	var javascriptMu sync.Mutex
	var jsJobs []func()
	for _, link := range links {
		if scanner.IsJSURL(link) {
			jsURL := link
			jsJobs = append(jsJobs, func() {
				observations := scanner.ExtractJS(jsURL)
				javascriptMu.Lock()
				javascript = append(javascript, observations...)
				javascriptMu.Unlock()
			})
		}
	}
	RunWorkers(jsJobs, threads)
	result.Results["javascript"] = javascript

	printDiagnostic("[*] Phase 6: Fuzz")
	wordlistContent := ""
	if e.Config.FuzzWordlist != "" {
		data, err := os.ReadFile(e.Config.FuzzWordlist)
		if err == nil {
			wordlistContent = string(data)
		}
	}
	result.Results["fuzzing"] = scanner.RunFuzz(target.BaseURL, wordlistContent)

	printDiagnostic("[*] Phase 7: Template scan")
	templatesList, err := templates.LoadTemplates(e.Config.TemplatesDir)
	if err != nil {
		printDiagnostic("[!] Templates:", err)
	} else {
		var templateObservations []scanner.Observation
		var templateMu sync.Mutex
		var templateJobs []func()
		for _, template := range templatesList {
			tmpl := template
			templateJobs = append(templateJobs, func() {
				observations := templates.Execute(tmpl, target.BaseURL)
				templateMu.Lock()
				templateObservations = append(templateObservations, observations...)
				templateMu.Unlock()
			})
		}
		RunWorkers(templateJobs, threads)
		result.Results["templates"] = templateObservations
	}

	printDiagnostic("[*] Phase 8: Cloud & Infrastructure")
	var ssl, cloud []scanner.Observation
	RunWorkers([]func(){
		func() { ssl = scanner.RunSSLEnum(target.Domain) },
		func() { cloud = scanner.RunCloudEnum(target.Domain) },
	}, threads)
	result.Results["ssl"] = ssl
	result.Results["cloud"] = cloud
	result.Scan.CompletedAt = time.Now().UTC()
	return result, nil
}
