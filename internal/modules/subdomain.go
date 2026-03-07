package modules

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/ReconixLabs/reconix/internal/utils"
)

// SubdomainResult holds the result of a subdomain enumeration.
type SubdomainResult struct {
	Subdomain string
	IPs       []string
}

// EnumerateSubdomains discovers subdomains for the given target using the
// provided wordlist and concurrency settings.
func EnumerateSubdomains(target, wordlistPath string, concurrency int, logger *utils.Logger) []SubdomainResult {
	words, err := loadWordlist(wordlistPath)
	if err != nil {
		logger.Warnf("Could not load wordlist %s: %v", wordlistPath, err)
		return nil
	}

	results := make([]SubdomainResult, 0)
	mu := &sync.Mutex{}
	sem := make(chan struct{}, concurrency)
	wg := &sync.WaitGroup{}

	for _, word := range words {
		word := strings.TrimSpace(word)
		if word == "" || strings.HasPrefix(word, "#") {
			continue
		}
		fqdn := fmt.Sprintf("%s.%s", word, target)
		wg.Add(1)
		sem <- struct{}{}
		go func(host string) {
			defer wg.Done()
			defer func() { <-sem }()
			addrs, err := net.LookupHost(host)
			if err == nil {
				mu.Lock()
				results = append(results, SubdomainResult{Subdomain: host, IPs: addrs})
				mu.Unlock()
				logger.Infof("Found subdomain: %s -> %v", host, addrs)
			}
		}(fqdn)
	}
	wg.Wait()
	return results
}

func loadWordlist(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}
