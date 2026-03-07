package modules

import (
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/ReconixLabs/reconix/internal/utils"
)

// WhoisResult holds basic WHOIS information for a domain.
type WhoisResult struct {
	Domain     string
	Registrar  string
	RawData    string
}

// LookupWhois retrieves raw WHOIS data for the given domain via the default
// WHOIS server (whois.iana.org on port 43).
func LookupWhois(domain string, logger *utils.Logger) WhoisResult {
	result := WhoisResult{Domain: domain}

	raw, err := queryWhois(domain, "whois.iana.org")
	if err != nil {
		logger.Warnf("WHOIS lookup failed for %s: %v", domain, err)
		return result
	}
	result.RawData = raw

	for _, line := range strings.Split(raw, "\n") {
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "registrar:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				result.Registrar = strings.TrimSpace(parts[1])
			}
		}
	}

	logger.Infof("WHOIS lookup complete for %s", domain)
	return result
}

func queryWhois(domain, server string) (string, error) {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:43", server), 10*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	fmt.Fprintf(conn, "%s\r\n", domain)

	buf := new(strings.Builder)
	tmp := make([]byte, 4096)
	for {
		n, err := conn.Read(tmp)
		if n > 0 {
			buf.Write(tmp[:n])
		}
		if err != nil {
			break
		}
	}
	return buf.String(), nil
}
