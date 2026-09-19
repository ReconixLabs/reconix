package scanner

import (
	"net/url"
)

func ExtractParams(rawURL string) []Observation {

	u, err := url.Parse(rawURL)
	if err != nil {
		return nil
	}

	query := u.Query()
	observations := make([]Observation, 0, len(query))

	for key := range query {

		Println("[PARAM]", key)
		observations = append(observations, Observation{Type: "parameter", Evidence: map[string]any{"url": rawURL, "name": key}})

	}
	return observations
}
