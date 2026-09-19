package templates

import (
	"io"
	"regexp"
	"strings"

	"reconix/internal/httpclient"
	"reconix/internal/scanner"
)

// Execute runs all requests defined in a template against baseURL and prints
// any matches to stdout.
func Execute(t Template, baseURL string) []scanner.Observation {
	var observations []scanner.Observation

	for _, req := range t.Requests {

		for _, p := range req.Path {

			targetURL := buildURL(baseURL, p)

			request, err := httpclient.NewRequest(req.Method, targetURL)
			if err != nil {
				continue
			}

			resp, err := httpclient.Client.Do(request)
			if err != nil {
				continue
			}

			bodyBytes, err := io.ReadAll(resp.Body)
			_ = resp.Body.Close()

			if err != nil {
				continue
			}

			body := string(bodyBytes)

			if matchTemplate(t, targetURL, resp.StatusCode, body) {
				observations = append(observations, scanner.Observation{Type: "template", Evidence: map[string]any{"id": t.ID, "name": t.Info.Name, "severity": t.Info.Severity, "url": targetURL}})
			}
		}
	}
	return observations
}

func buildURL(base string, path string) string {

	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}

	return strings.TrimRight(base, "/") + path
}

func matchTemplate(t Template, url string, status int, body string) bool {
	matched := false

	for _, m := range t.Matchers {

		switch m.Type {

		case "word":

			for _, w := range m.Words {
				if strings.Contains(body, w) {
					printMatch(t, url)
					matched = true
				}
			}

		case "status":

			for _, s := range m.Status {
				if status == s {
					printMatch(t, url)
					matched = true
				}
			}

		case "regex":

			for _, pattern := range m.Regex {
				re, err := regexp.Compile(pattern)
				if err != nil {
					continue
				}
				if re.MatchString(body) {
					printMatch(t, url)
					matched = true
				}
			}
		}
	}
	return matched
}

func printMatch(t Template, url string) {
	scanner.Println("[MATCH]")
	scanner.Println("  Template:", t.ID)
	scanner.Println("  Name:    ", t.Info.Name)
	scanner.Println("  Severity:", t.Info.Severity)
	scanner.Println("  URL:     ", url)
	scanner.Println()
}
