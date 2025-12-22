package config

import (
	"os"
	"gopkg.in/yaml.v3"
)

// AppConfig holds all configurable values
type AppConfig struct {
	Browser BrowserConfig 		`yaml:"browser"`
	Timing TimingConfig 		`yaml:"timing"`
	Limits LimitsConfig 		`yaml:"limits"`
	Logging LogConfig 			`yaml:"logging"`
	Search SearchConfig 		`yaml:"search"`
	Messaging MessagingConfig 	`yaml:"messaging"`
}

// BrowserConfig controls browser behavior
type BrowserConfig struct {
	Headless bool `yaml:"headless"`
	ChromePath string `yaml:"chrome_path"`
}

// TimingCong controls delays and randomness
type TimingConfig struct {
	MinDelayMs int `yaml:"min_delay_ms"`
	MaxDelayMs int `yaml:"max_delay_ms"`
}

// LimitsConfig controls rate limiting
type LimitsConfig struct {
	MaxConnectionsPerDay int `yaml:"max_connections_per_day"`
}

type LogConfig struct {
	Mode string `yaml:"mode"`
}

type SearchConfig struct {
	Keywords string  `yaml:"keywords"`
	Locations string  `yaml:"locations"`
}

type MessagingConfig struct {
	DryRun bool `yaml:"dry_run"`
}


// LoadConfig loads yaml config from file
func LoadConfig(path string) (*AppConfig, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg AppConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

