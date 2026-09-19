package scanner

import (
	_ "embed"
	"net"
	"strings"
)

//go:embed data/subdomains.txt
var defaultSubdomains string

func RunSubdomain(domain string) []Observation {
	var observations []Observation

	lines := strings.Split(defaultSubdomains, "\n")

	for _, sub := range lines {

		sub = strings.TrimSpace(sub)

		if sub == "" || strings.HasPrefix(sub, "#") {
			continue
		}

		host := sub + "." + domain

		_, err := net.LookupHost(host)

		if err == nil {
			Println("[SUBDOMAIN]", host)
			observations = append(observations, Observation{Type: "subdomain", Evidence: map[string]any{"hostname": host}})
		}
	}
	return observations
}
