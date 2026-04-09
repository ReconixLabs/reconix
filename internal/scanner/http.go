package scanner

import (
	"fmt"
	"reconix/internal/httpclient"
)

func Fetch(url string) {

	resp, err := httpclient.Get(url)

	if err != nil {
		return
	}

	fmt.Println("[HTTP STATUS]", resp.StatusCode)
}