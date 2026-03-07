package output

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/ReconixLabs/reconix/internal/modules"
)

// Results aggregates findings from all recon modules.
type Results struct {
	Target    string                    `json:"target"`
	Subdomains []modules.SubdomainResult `json:"subdomains,omitempty"`
	DNS       modules.DNSResult         `json:"dns,omitempty"`
	Ports     []modules.PortResult      `json:"ports,omitempty"`
	HTTP      []modules.HTTPResult      `json:"http,omitempty"`
	Whois     modules.WhoisResult       `json:"whois,omitempty"`
}

// Print renders the results in the requested format ("json" or "table").
func (r *Results) Print(format string) error {
	switch format {
	case "json":
		return PrintJSON(r)
	case "table":
		PrintTable(r)
		return nil
	default:
		return fmt.Errorf("unknown output format: %s", format)
	}
}

// PrintJSON serialises the results to stdout as indented JSON.
func PrintJSON(r *Results) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}
