package scanner

import (
	"fmt"
	"io"
	"regexp"

	"reconix/internal/httpclient"
)

// endpointRegex matches quoted path strings like "/api/v1/users" inside JS.
var endpointRegex = regexp.MustCompile(`["` + "`" + `'](/[a-zA-Z0-9_\-/]+)["` + "`" + `']`)

// ExtractJS fetches a JS file at url and prints all path-like string literals found.
func ExtractJS(url string) {

	resp, err := httpclient.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}  
 
	matches := endpointRegex.FindAllStringSubmatch(string(body), -1)

	seen := make(map[string]bool)

	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		endpoint := m[1]
		if !seen[endpoint] {
			seen[endpoint] = true
			fmt.Println("[JS ENDPOINT]", endpoint)
		}
	}
}
