package scanner

import (
	"crypto/tls"
	"net"
	"time"
)

// RunSSLEnum connects to the domain on port 443 and parses the TLS certificate for SANs.
func RunSSLEnum(domain string) []Observation {
	conf := &tls.Config{
		InsecureSkipVerify: true,
	}

	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
	}

	conn, err := tls.DialWithDialer(dialer, "tcp", domain+":443", conf)
	if err != nil {
		return nil
	}
	defer conn.Close()

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return nil
	}

	cert := certs[0]

	// De-duplicate SANs
	seen := make(map[string]bool)
	var observations []Observation
	for _, san := range cert.DNSNames {
		if !seen[san] && san != domain {
			seen[san] = true
			Printf("[SSL SAN] %s\n", san)
			observations = append(observations, Observation{Type: "ssl", Evidence: map[string]any{"domain": domain, "san": san}})
		}
	}
	return observations
}
