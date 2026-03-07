package modules

import (
	"fmt"
	"net/http"
	"time"

	"github.com/ReconixLabs/reconix/internal/utils"
)

// HTTPResult holds the HTTP probing result for a URL.
type HTTPResult struct {
	URL        string
	StatusCode int
	Title      string
	Server     string
}

// ProbeHTTP checks both HTTP and HTTPS endpoints for the given host.
func ProbeHTTP(host string, timeoutSec int, userAgents []string, logger *utils.Logger) []HTTPResult {
	client := &http.Client{
		Timeout: time.Duration(timeoutSec) * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	ua := "reconix/1.0"
	if len(userAgents) > 0 {
		ua = userAgents[0]
	}

	var results []HTTPResult
	for _, scheme := range []string{"http", "https"} {
		url := fmt.Sprintf("%s://%s", scheme, host)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", ua)

		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		resp.Body.Close()

		result := HTTPResult{
			URL:        url,
			StatusCode: resp.StatusCode,
			Server:     resp.Header.Get("Server"),
		}
		results = append(results, result)
		logger.Infof("HTTP probe %s -> %d", url, resp.StatusCode)
	}
	return results
}
