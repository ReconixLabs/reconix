package scanner

import (
	"fmt"
	"net"
	"time"
)

func ScanPort(host string, port int) {

	address := net.JoinHostPort(host, fmt.Sprintf("%d", port))

	conn, err := net.DialTimeout("tcp", address, 2*time.Second)

	if err != nil {
		return
	}

	defer conn.Close()

	fmt.Println("[OPEN PORT]", port)
}
