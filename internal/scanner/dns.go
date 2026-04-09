package scanner

import (
	"fmt"
	"net"
)

func RunDNS(domain string) {

	ips, err := net.LookupHost(domain)

	if err != nil {
		return
	}

	for _, ip := range ips {
		fmt.Println("[DNS]", ip)
	}
}