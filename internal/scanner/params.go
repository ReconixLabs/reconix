package scanner

import (
	"fmt"
	"net/url"
)

func ExtractParams(rawURL string) {

	u, err := url.Parse(rawURL)
	if err != nil {
		return
	}

	query := u.Query()

	for key := range query {

		fmt.Println("[PARAM]", key)

	}
}