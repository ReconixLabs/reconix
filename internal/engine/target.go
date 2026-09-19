package engine

import (
	"net/url"
)

type Target struct {
	Input   string
	Domain  string
	BaseURL string
}

func ParseTarget(input string) Target {

	u, err := url.Parse(input)

	if err != nil || u.Host == "" {
		return Target{
			Input:   input,
			Domain:  input,
			BaseURL: "http://" + input,
		}
	}

	return Target{
		Input:   input,
		Domain:  u.Host,
		BaseURL: u.Scheme + "://" + u.Host,
	}
}
