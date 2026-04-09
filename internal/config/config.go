package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds global runtime settings for reconix.
type Config struct {
	// Threads controls the size of the worker pool used for concurrent jobs.
	Threads int `yaml:"threads"`

	// Timeout is the HTTP request timeout in seconds.
	Timeout int `yaml:"timeout"`

	// TemplatesDir is the path to the directory containing YAML templates.
	// Defaults to "templates" relative to the working directory.
	TemplatesDir string `yaml:"templates_dir"`

	// FuzzWordlist is an optional path to a custom wordlist for path fuzzing.
	// When empty the built-in embedded wordlist is used.
	FuzzWordlist string `yaml:"fuzz_wordlist"`

	// Ports is the list of TCP ports to probe during the port-scan phase.
	// Defaults to a set of common web ports when empty.
	Ports []int `yaml:"ports"`
}

// Default returns a Config populated with sensible default values.
func Default() *Config {
	return &Config{
		Threads:      20,
		Timeout:      10,
		TemplatesDir: "templates",
		Ports:        []int{80, 443, 8080, 8443, 8000, 3000},
	}
}

// Load reads and parses a YAML config file, then overlays any zero-value
// fields with the defaults returned by Default().
func Load(path string) (*Config, error) {

	cfg := Default()

	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		// Config file is optional – return defaults on a missing file.
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}

	err = yaml.Unmarshal(data, cfg)
	if err != nil {
		return nil, err
	}

	// Re-apply defaults for any fields that were left at their zero value.
	if cfg.Threads <= 0 {
		cfg.Threads = 20
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10
	}
	if cfg.TemplatesDir == "" {
		cfg.TemplatesDir = "templates"
	}
	if len(cfg.Ports) == 0 {
		cfg.Ports = []int{80, 443, 8080, 8443, 8000, 3000}
	}

	return cfg, nil
}
