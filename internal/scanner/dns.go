package scanner

import (
	"net"
)

func RunDNS(domain string) []Observation {
	var observations []Observation

	ips, err := net.LookupHost(domain)

	if err != nil {
		return observations
	}

	for _, ip := range ips {
		Println("[DNS]", ip)
		observations = append(observations, Observation{Type: "dns", Evidence: map[string]any{"domain": domain, "ip": ip}})
	}
	return observations
}
