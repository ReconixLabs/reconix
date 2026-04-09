package scanner

import (
	"fmt"
	"strings"

	"github.com/likexian/whois"
)

func RunWhois(domain string) {

	result, err := whois.Whois(domain)
	if err != nil {
		fmt.Println("[WHOIS] error:", err)
		return
	}

	lines := strings.Split(result, "\n")

	fmt.Println("[WHOIS]")

	for _, line := range lines {

		if strings.Contains(line, "Domain Name:") ||
			strings.Contains(line, "Registrar:") ||
			strings.Contains(line, "Creation Date:") ||
			strings.Contains(line, "Registry Expiry Date:") ||
			strings.Contains(line, "Name Server:") {

			fmt.Println(strings.TrimSpace(line))
		}
	}

	fmt.Println()
}