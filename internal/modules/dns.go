package modules

import (
	"net"
	"time"

	"github.com/ReconixLabs/reconix/internal/utils"
)

// DNSResult holds the DNS lookup results for a host.
type DNSResult struct {
	Host   string
	A      []string
	AAAA   []string
	MX     []string
	NS     []string
	TXT    []string
	CNAME  string
}

// LookupDNS performs comprehensive DNS enumeration for the given host.
func LookupDNS(host string, resolvers []string, timeout int, logger *utils.Logger) DNSResult {
	result := DNSResult{Host: host}

	_ = resolvers // custom resolvers can be wired via net.Resolver in future
	_ = time.Duration(timeout) * time.Second

	if addrs, err := net.LookupHost(host); err == nil {
		for _, addr := range addrs {
			ip := net.ParseIP(addr)
			if ip == nil {
				continue
			}
			if ip.To4() != nil {
				result.A = append(result.A, addr)
			} else {
				result.AAAA = append(result.AAAA, addr)
			}
		}
	}

	if mxRecords, err := net.LookupMX(host); err == nil {
		for _, mx := range mxRecords {
			result.MX = append(result.MX, mx.Host)
		}
	}

	if nsRecords, err := net.LookupNS(host); err == nil {
		for _, ns := range nsRecords {
			result.NS = append(result.NS, ns.Host)
		}
	}

	if txtRecords, err := net.LookupTXT(host); err == nil {
		result.TXT = txtRecords
	}

	if cname, err := net.LookupCNAME(host); err == nil {
		result.CNAME = cname
	}

	logger.Infof("DNS lookup complete for %s", host)
	return result
}
