package scanner

import (
	"crypto/tls"
	"fmt"
	"net"
	"time"
)

// RunSSLEnum connects to the domain on port 443 and parses the TLS certificate for SANs.
func RunSSLEnum(domain string) {
	conf := &tls.Config{
		InsecureSkipVerify: true,
	}

	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
	}

	conn, err := tls.DialWithDialer(dialer, "tcp", domain+":443", conf)
	if err != nil {
		return
	}
	defer conn.Close()

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return
	}

	cert := certs[0]

	// De-duplicate SANs
	seen := make(map[string]bool)
	for _, san := range cert.DNSNames {
		if !seen[san] && san != domain {
			seen[san] = true
			fmt.Printf("[SSL SAN] %s\n", san)
		}
	}
}
