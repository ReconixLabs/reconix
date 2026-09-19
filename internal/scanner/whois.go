package scanner

import (
	"strings"

	"github.com/likexian/whois"
)

func RunWhois(domain string) []Observation {
	var observations []Observation

	result, err := whois.Whois(domain)
	if err != nil {
		Println("[WHOIS] error:", err)
		return observations
	}

	lines := strings.Split(result, "\n")

	Println("[WHOIS]")

	for _, line := range lines {

		if strings.Contains(line, "Domain Name:") ||
			strings.Contains(line, "Registrar:") ||
			strings.Contains(line, "Creation Date:") ||
			strings.Contains(line, "Registry Expiry Date:") ||
			strings.Contains(line, "Name Server:") {

			line = strings.TrimSpace(line)
			Println(line)
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				observations = append(observations, Observation{Type: "whois", Evidence: map[string]any{"field": strings.TrimSpace(parts[0]), "value": strings.TrimSpace(parts[1])}})
			}
		}
	}

	Println()
	return observations
}
