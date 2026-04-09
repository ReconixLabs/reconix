package httpclient

import (
	"net/http"
	"time"
)

// Client is the shared HTTP client used across all scanner and template modules.
// Its timeout can be changed at startup via SetTimeout.
var Client = &http.Client{
	Timeout: 10 * time.Second,
}

// SetTimeout updates the shared client's request timeout.
func SetTimeout(seconds int) {
	if seconds > 0 {
		Client.Timeout = time.Duration(seconds) * time.Second
	}
}

// Get is a convenience wrapper around Client.Get.
func Get(url string) (*http.Response, error) {
	return Client.Get(url)
}

// NewRequest creates an *http.Request ready to be sent via Client.Do.
func NewRequest(method, url string) (*http.Request, error) {
	return http.NewRequest(method, url, nil)
}
