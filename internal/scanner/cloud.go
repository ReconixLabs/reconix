package scanner

import (
	"fmt"
	"reconix/internal/httpclient"
	"strings"
)

// cloudPrefixes represents common naming environments
var cloudPrefixes = []string{
	"",
	"-dev",
	"-prod",
	"-staging",
	"-test",
	"-backup",
	"-assets",
	"dev-",
	"prod-",
	"staging-",
	"test-",
	"backup-",
}

// RunCloudEnum checks common cloud providers for exposed buckets related to the domain.
func RunCloudEnum(domain string) []Observation {
	var observations []Observation
	// Extract basic hostname (e.g., example.com -> example)
	parts := strings.Split(domain, ".")
	if len(parts) == 0 {
		return observations
	}
	base := parts[0]

	for _, prefix := range cloudPrefixes {
		var name string
		if strings.HasSuffix(prefix, "-") {
			name = prefix + base
		} else {
			name = base + prefix
		}

		urls := []string{
			fmt.Sprintf("https://%s.s3.amazonaws.com", name),
			fmt.Sprintf("https://storage.googleapis.com/%s", name),
			fmt.Sprintf("https://%s.blob.core.windows.net", name),
		}

		for _, url := range urls {
			resp, err := httpclient.Get(url)
			if err != nil {
				continue
			}

			// A 404 typically means NoSuchBucket or not found.
			// AWS might return 400 (Bad Request), 403 (Access Denied) which means it exists but is protected.
			// 200 means public and accessible.
			// GCP/Azure often return 404 for non-existent.
			if resp.StatusCode != 404 {
				Printf("[CLOUD BUCKET] %s (Status: %d)\n", url, resp.StatusCode)
				observations = append(observations, Observation{Type: "cloud", Evidence: map[string]any{"url": url, "status": resp.StatusCode}})
			}
			// Close body to prevent connection leaks
			if resp.Body != nil {
				resp.Body.Close()
			}
		}
	}
	return observations
}
