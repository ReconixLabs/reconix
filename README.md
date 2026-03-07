# reconix

> Fast, modular reconnaissance toolkit written in Go.

reconix automates common recon tasks — subdomain enumeration, DNS lookups, port
scanning, HTTP probing and WHOIS queries — into a single, easy-to-use binary.

---

## Features

- **Subdomain enumeration** — wordlist-based brute-force with concurrent resolution
- **DNS lookups** — A, AAAA, MX, NS, TXT and CNAME records
- **Port scanning** — TCP connect scan across configurable port lists
- **HTTP probing** — detects live web services on HTTP and HTTPS
- **WHOIS** — retrieves raw WHOIS data and extracts the registrar

---

## Project structure

```
reconix/
├── cmd/reconix/main.go        # CLI entry point
├── internal/
│   ├── core/
│   │   ├── engine.go          # Orchestration engine
│   │   └── pipeline.go        # Sequential module pipeline
│   ├── modules/
│   │   ├── subdomain.go       # Subdomain enumeration
│   │   ├── dns.go             # DNS lookup
│   │   ├── portscan.go        # TCP port scan
│   │   ├── http.go            # HTTP probe
│   │   └── whois.go           # WHOIS lookup
│   └── utils/
│       ├── logger.go          # Structured logger
│       └── config.go          # YAML config loader
├── pkg/output/
│   ├── json.go                # JSON output formatter
│   └── table.go               # Table output formatter
├── configs/config.yaml        # Default configuration
├── wordlists/subdomains.txt   # Subdomain wordlist
├── go.mod
├── README.md
└── LICENSE
```

---

## Installation

```bash
git clone https://github.com/ReconixLabs/reconix.git
cd reconix
go build -o reconix ./cmd/reconix
```

---

## Usage

```bash
# Basic recon with table output (default)
./reconix -target example.com

# JSON output
./reconix -target example.com -output json

# Custom config
./reconix -target example.com -config /path/to/config.yaml
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-target` | *(required)* | Target domain |
| `-output` | `table` | Output format: `table` or `json` |
| `-config` | `configs/config.yaml` | Path to YAML configuration file |

---

## Configuration

Edit `configs/config.yaml` to customise resolvers, ports, timeouts and the
concurrency level.

```yaml
wordlist: "wordlists/subdomains.txt"
concurrency: 50

dns:
  resolvers: ["8.8.8.8", "1.1.1.1"]
  timeout: 5

port_scan:
  ports: [80, 443, 8080, 8443]
  timeout: 3

http:
  timeout: 10
  user_agents: ["reconix/1.0"]
```

---

## License

MIT — see [LICENSE](LICENSE).
