package scanner

import (
	"net/url"

	"reconix/internal/httpclient"

	"github.com/PuerkitoBio/goquery"
)

// Crawl fetches baseURL, extracts all links (a href, script src) on the same
// host, resolves them to absolute URLs, and returns the de-duplicated list.
func Crawl(baseURL string) ([]string, []Observation) {

	resp, err := httpclient.Get(baseURL)
	if err != nil {
		return nil, nil
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, nil
	}

	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, nil
	}

	seen := make(map[string]bool)
	var links []string
	var observations []Observation

	doc.Find("a[href], script[src]").Each(func(_ int, s *goquery.Selection) {

		ref, exists := s.Attr("href")
		if !exists {
			ref, exists = s.Attr("src")
		}
		if !exists || ref == "" {
			return
		}

		resolved, err := base.Parse(ref)
		if err != nil {
			return
		}

		// only follow same-host links
		if resolved.Host != base.Host {
			return
		}

		// strip fragment; keep query so ExtractParams can use it
		resolved.Fragment = ""
		link := resolved.String()

		if !seen[link] {
			seen[link] = true
			links = append(links, link)
			Println("[CRAWL]", link)
			observations = append(observations, Observation{Type: "crawl", Evidence: map[string]any{"url": link}})
		}
	})

	return links, observations
}

// IsJSURL returns true when the URL path ends with ".js".
func IsJSURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	p := u.Path
	return len(p) > 3 && p[len(p)-3:] == ".js"
}

// HasQueryParams returns true when the URL contains at least one query param.
func HasQueryParams(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	return len(u.RawQuery) > 0
}
