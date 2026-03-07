package output

import (
	"fmt"
	"strings"
)

// PrintTable prints the results in a human-readable table format to stdout.
func PrintTable(r *Results) {
	sep := strings.Repeat("─", 60)

	fmt.Printf("\n%s\n", sep)
	fmt.Printf("  reconix results for: %s\n", r.Target)
	fmt.Printf("%s\n\n", sep)

	// Subdomains
	fmt.Println("[ Subdomains ]")
	if len(r.Subdomains) == 0 {
		fmt.Println("  (none found)")
	} else {
		for _, s := range r.Subdomains {
			fmt.Printf("  %-40s %s\n", s.Subdomain, strings.Join(s.IPs, ", "))
		}
	}

	// DNS
	fmt.Println("\n[ DNS ]")
	fmt.Printf("  A:     %s\n", strings.Join(r.DNS.A, ", "))
	fmt.Printf("  AAAA:  %s\n", strings.Join(r.DNS.AAAA, ", "))
	fmt.Printf("  MX:    %s\n", strings.Join(r.DNS.MX, ", "))
	fmt.Printf("  NS:    %s\n", strings.Join(r.DNS.NS, ", "))
	fmt.Printf("  CNAME: %s\n", r.DNS.CNAME)

	// Ports
	fmt.Println("\n[ Open Ports ]")
	openPorts := 0
	for _, p := range r.Ports {
		if p.Open {
			fmt.Printf("  %d/%s  open\n", p.Port, p.Proto)
			openPorts++
		}
	}
	if openPorts == 0 {
		fmt.Println("  (none found)")
	}

	// HTTP
	fmt.Println("\n[ HTTP Probes ]")
	if len(r.HTTP) == 0 {
		fmt.Println("  (no response)")
	} else {
		for _, h := range r.HTTP {
			fmt.Printf("  %-40s [%d] server: %s\n", h.URL, h.StatusCode, h.Server)
		}
	}

	// WHOIS
	fmt.Println("\n[ WHOIS ]")
	if r.Whois.Registrar != "" {
		fmt.Printf("  Registrar: %s\n", r.Whois.Registrar)
	} else {
		fmt.Println("  (no data)")
	}

	fmt.Printf("\n%s\n", sep)
}
