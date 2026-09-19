package scanner

import (
	_ "embed"
	"strings"

	"reconix/internal/httpclient"
)

var defaultPaths string

// RunFuzz probes common paths against baseURL using the embedded wordlist.
// Pass a non-empty wordlistContent to override the embedded default.
func RunFuzz(baseURL string, wordlistContent string) []Observation {

	if wordlistContent == "" {
		wordlistContent = defaultPaths
	}

	lines := strings.Split(wordlistContent, "\n")
	var observations []Observation

	for _, word := range lines {

		word = strings.TrimSpace(word)

		if word == "" || strings.HasPrefix(word, "#") {
			continue
		}

		targetURL := strings.TrimRight(baseURL, "/") + "/" + word

		resp, err := httpclient.Client.Get(targetURL)
		if err != nil {
			continue
		}

		_ = resp.Body.Close()

		if resp.StatusCode == 200 || resp.StatusCode == 403 || resp.StatusCode == 401 {
			Println("[FUZZ FOUND]", targetURL, "Status:", resp.StatusCode)
			observations = append(observations, Observation{Type: "fuzzing", Evidence: map[string]any{"url": targetURL, "status": resp.StatusCode}})
		}
	}
	return observations
}
