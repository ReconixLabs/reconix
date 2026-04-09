package scanner

import (
	_ "embed"
	"fmt"
	"net"
	"strings"
)

//go:embed data/subdomains.txt
var defaultSubdomains string

func RunSubdomain(domain string) {

	lines := strings.Split(defaultSubdomains, "\n")

	for _, sub := range lines {

		sub = strings.TrimSpace(sub)

		if sub == "" || strings.HasPrefix(sub, "#") {
			continue
		}

		host := sub + "." + domain

		_, err := net.LookupHost(host)

		if err == nil {
			fmt.Println("[SUBDOMAIN]", host)
		}
	}
}
