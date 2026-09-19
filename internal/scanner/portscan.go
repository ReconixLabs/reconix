package scanner

import (
	"fmt"
	"net"
	"time"
)

func ScanPort(host string, port int) []Observation {

	address := net.JoinHostPort(host, fmt.Sprintf("%d", port))

	conn, err := net.DialTimeout("tcp", address, 2*time.Second)

	if err != nil {
		return nil
	}

	defer conn.Close()

	Println("[OPEN PORT]", port)
	return []Observation{{Type: "port", Evidence: map[string]any{"host": host, "port": port, "state": "open"}}}
}
