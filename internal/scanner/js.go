package scanner

import (
	"io"
	"regexp"

	"reconix/internal/httpclient"
)

// endpointRegex matches quoted path strings like "/api/v1/users" inside JS.
var endpointRegex = regexp.MustCompile(`["` + "`" + `'](/[a-zA-Z0-9_\-/]+)["` + "`" + `']`)

// ExtractJS fetches a JS file at url and prints all path-like string literals found.
func ExtractJS(url string) []Observation {

	resp, err := httpclient.Get(url)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	matches := endpointRegex.FindAllStringSubmatch(string(body), -1)

	seen := make(map[string]bool)
	var observations []Observation

	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		endpoint := m[1]
		if !seen[endpoint] {
			seen[endpoint] = true
			Println("[JS ENDPOINT]", endpoint)
			observations = append(observations, Observation{Type: "javascript", Evidence: map[string]any{"source_url": url, "endpoint": endpoint}})
		}
	}
	return observations
}
