package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the main configuration structure
type Config struct {
	LogPath       string    `yaml:"logPath"`
	Slack         Slack     `yaml:"slack"`
	Discord       Discord   `yaml:"discord"`
	SleepDuration string    `yaml:"sleepDuration"`
	Services      []Service `yaml:"services"`
}

// Slack configuration
type Slack struct {
	Enabled bool   `yaml:"enabled"`
	Webhook string `yaml:"webhook"`
}

// Discord configuration
type Discord struct {
	Enabled bool   `yaml:"enabled"`
	Webhook string `yaml:"webhook"`
}

// Service represents a service to monitor
type Service struct {
	URL            string   `yaml:"url"`
	Timeout        int      `yaml:"timeout"`
	ExpectedStatus int      `yaml:"expectedStatus"`
	IgnoreStatuses []string `yaml:"ignoreStatuses"`
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Set defaults
	if config.SleepDuration == "" {
		config.SleepDuration = "10m"
	}

	// Set default expected status for services
	for i := range config.Services {
		if config.Services[i].ExpectedStatus == 0 {
			config.Services[i].ExpectedStatus = 200
		}
		if config.Services[i].Timeout == 0 {
			config.Services[i].Timeout = 30
		}
	}

	return &config, nil
}

// GetSleepDuration parses the sleep duration string and returns a time.Duration
func (c *Config) GetSleepDuration() (time.Duration, error) {
	return time.ParseDuration(c.SleepDuration)
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if len(c.Services) == 0 {
		return fmt.Errorf("no services configured")
	}

	for i, service := range c.Services {
		if service.URL == "" {
			return fmt.Errorf("service %d: URL is required", i)
		}
		if service.Timeout <= 0 {
			return fmt.Errorf("service %d: timeout must be positive", i)
		}
	}

	if c.Slack.Enabled && c.Slack.Webhook == "" {
		return fmt.Errorf("slack is enabled but webhook is not configured")
	}

	if c.Discord.Enabled && c.Discord.Webhook == "" {
		return fmt.Errorf("discord is enabled but webhook is not configured")
	}

	if !c.Slack.Enabled && !c.Discord.Enabled {
		return fmt.Errorf("at least one notification service (slack or discord) must be enabled")
	}

	return nil
}
