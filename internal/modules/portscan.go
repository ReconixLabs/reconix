package modules

import (
	"fmt"
	"net"
	"time"

	"github.com/ReconixLabs/reconix/internal/utils"
)

// PortResult represents the state of a single port.
type PortResult struct {
	Port  int
	Open  bool
	Proto string
}

// ScanPorts checks whether the given TCP ports are open on the target host.
func ScanPorts(host string, ports []int, timeoutSec int, logger *utils.Logger) []PortResult {
	timeout := time.Duration(timeoutSec) * time.Second
	results := make([]PortResult, 0, len(ports))

	for _, port := range ports {
		address := fmt.Sprintf("%s:%d", host, port)
		conn, err := net.DialTimeout("tcp", address, timeout)
		if err == nil {
			conn.Close()
			logger.Infof("Port %d open on %s", port, host)
			results = append(results, PortResult{Port: port, Open: true, Proto: "tcp"})
		} else {
			results = append(results, PortResult{Port: port, Open: false, Proto: "tcp"})
		}
	}
	return results
}
