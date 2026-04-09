package scanner

import (
	_ "embed"
	"fmt"
	"strings"

	"reconix/internal/httpclient"
)

var defaultPaths string

// RunFuzz probes common paths against baseURL using the embedded wordlist.
// Pass a non-empty wordlistContent to override the embedded default.
func RunFuzz(baseURL string, wordlistContent string) {

	if wordlistContent == "" {
		wordlistContent = defaultPaths
	}

	lines := strings.Split(wordlistContent, "\n")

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
			fmt.Println("[FUZZ FOUND]", targetURL, "Status:", resp.StatusCode)
		}
	}
}
