# Reconix

## Layout

- cmd/reconix: CLI entrypoint
- internal/core: engine and pipeline orchestration
- internal/modules: recon modules (subdomain, DNS, ports, HTTP, WHOIS)
- internal/utils: shared utilities (logging, config)
- pkg/output: result output helpers (JSON, table)
- configs: configuration files
- wordlists: built-in wordlists (e.g., subdomains)
- assets: required images and other assets