package utils

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds the application configuration.
type Config struct {
	Wordlist    string          `yaml:"wordlist"`
	DNS         DNSConfig       `yaml:"dns"`
	PortScan    PortScanConfig  `yaml:"port_scan"`
	HTTP        HTTPConfig      `yaml:"http"`
	Concurrency int             `yaml:"concurrency"`
}

// DNSConfig holds DNS-related configuration.
type DNSConfig struct {
	Resolvers []string `yaml:"resolvers"`
	Timeout   int      `yaml:"timeout"`
}

// PortScanConfig holds port scanning configuration.
type PortScanConfig struct {
	Ports   []int `yaml:"ports"`
	Timeout int   `yaml:"timeout"`
}

// HTTPConfig holds HTTP probing configuration.
type HTTPConfig struct {
	Timeout    int      `yaml:"timeout"`
	UserAgents []string `yaml:"user_agents"`
}

// LoadConfig reads and parses a YAML configuration file.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// DefaultConfig returns a Config populated with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Wordlist: "wordlists/subdomains.txt",
		DNS: DNSConfig{
			Resolvers: []string{"8.8.8.8", "1.1.1.1"},
			Timeout:   5,
		},
		PortScan: PortScanConfig{
			Ports:   []int{21, 22, 80, 443, 8080, 8443},
			Timeout: 3,
		},
		HTTP: HTTPConfig{
			Timeout:    10,
			UserAgents: []string{"reconix/1.0"},
		},
		Concurrency: 50,
	}
}
