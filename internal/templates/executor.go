package templates

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"reconix/internal/httpclient"
)

// Execute runs all requests defined in a template against baseURL and prints
// any matches to stdout.
func Execute(t Template, baseURL string) {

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

			matchTemplate(t, targetURL, resp.StatusCode, body)
		}
	}
}

func buildURL(base string, path string) string {

	
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}

	return strings.TrimRight(base, "/") + path
}

func matchTemplate(t Template, url string, status int, body string) {

	for _, m := range t.Matchers {

		switch m.Type {

		case "word":

			for _, w := range m.Words {
				if strings.Contains(body, w) {
					printMatch(t, url)
				}
			}

		case "status":

			for _, s := range m.Status {
				if status == s {
					printMatch(t, url)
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
				}
			}
		}
	}
}

func printMatch(t Template, url string) {
	fmt.Println("[MATCH]")
	fmt.Println("  Template:", t.ID)
	fmt.Println("  Name:    ", t.Info.Name)
	fmt.Println("  Severity:", t.Info.Severity)
	fmt.Println("  URL:     ", url)
	fmt.Println()
}
