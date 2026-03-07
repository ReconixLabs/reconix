# Reconix

## Layout

- cmd/reconix: CLI entrypoint
- internal/engine: engine and pipeline orchestration
- internal/scanner: recon scanners (subdomain, DNS, ports, HTTP, WHOIS)
- internal/httpclient: shared HTTP client with sane defaults
- internal/templates: template loading and parsing
- internal/config: configuration handling
- internal/logger: logging helpers
- internal/wordlists: built-in wordlists (e.g., subdomains)
- pkg/output: result output helpers (JSON, table, markdown) via Formatter interface
- config: configuration files
- assets: required images and other assets
- templates: external vulnerability templates (exposures, misconfig, CVEs)