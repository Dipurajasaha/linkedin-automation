package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// AppConfig holds all configurable values
type AppConfig struct {
	Browser   BrowserConfig   `yaml:"browser"`
	Timing    TimingConfig    `yaml:"timing"`
	Limits    LimitsConfig    `yaml:"limits"`
	Logging   LogConfig       `yaml:"logging"`
	Search    SearchConfig    `yaml:"search"`
	Messaging MessagingConfig `yaml:"messaging"`
	Typing    TypingConfig    `yaml:"typing"`
	Schedule  ScheduleConfig  `yaml:"schedule"`
	RateLimit RateLimitConfig `yaml:"rate_limit"`
}

// BrowserConfig controls browser behavior
type BrowserConfig struct {
	Headless       bool   `yaml:"headless"`
	ChromePath     string `yaml:"chrome_path"`
	PersistSession bool   `yaml:"persist_session"`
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

// LogConfig controls logging behavior
type LogConfig struct {
	Mode string `yaml:"mode"`
}

// SearchConfig holds search parameters
type SearchConfig struct {
	Keywords  string `yaml:"keywords"`
	Locations string `yaml:"locations"`
}

// MessagingConfig holds messaging parameters
type MessagingConfig struct {
	DryRun bool `yaml:"dry_run"`
}

// TypingConfig controls typing simulation
type TypingConfig struct {
	Enabled    bool `yaml:"enabled"`
	MinDelayMs int  `yaml:"min_delay_ms"`
	MaxDelayMs int  `yaml:"max_delay_ms"`
}

// ScheduleConfig controls operation schedule
type ScheduleConfig struct {
	StartHour int `yaml:"start_hour"`
	EndHour   int `yaml:"end_hour"`
}

// RateLimitConfig controls action rate limits
type RateLimitConfig struct {
	MaxPerHour  int `yaml:"max_per_hour"`
	MaxPerDay   int `yaml:"max_per_day"`
	CooldownSec int `yaml:"cooldown_sec"`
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
