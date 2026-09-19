package scanner

import (
	"reconix/internal/httpclient"
)

func Fetch(url string) []Observation {

	resp, err := httpclient.Get(url)

	if err != nil {
		return nil
	}

	Println("[HTTP STATUS]", resp.StatusCode)
	_ = resp.Body.Close()
	return []Observation{{Type: "http", Evidence: map[string]any{"url": url, "status": resp.StatusCode}}}
}
