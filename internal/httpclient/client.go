package httpclient

import (
	"net/http"
	"time"
)

// Client wraps the standard http.Client with Reconix defaults.
type Client struct {
	HTTP *http.Client
}

// New returns a Client with sane defaults for reconnaissance workloads.
func New() *Client {
	return &Client{
		HTTP: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}
