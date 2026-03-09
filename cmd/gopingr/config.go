package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Application-level config types. These are the "clean" domain types
// used throughout the application. Parsing and defaults happen once
// during LoadConfig; every consumer receives exactly what it needs.

type Config struct {
	Slack    SlackConfig
	Discord  DiscordConfig
	SMTP     SMTPConfig
	Metrics  MetricsConfig
	Services []Service
}

type SlackConfig struct {
	Enabled bool
	Webhook string
}

type DiscordConfig struct {
	Enabled bool
	Webhook string
}

type SMTPConfig struct {
	Enabled      bool
	Host         string
	Port         int
	AuthRequired bool
	Username     string
	Password     string
	From         string
	To           string
}

type MetricsConfig struct {
	Enabled bool
	Address string
}

type Service struct {
	Name           string
	URL            string
	Timeout        time.Duration
	ExpectedStatus int
	IgnoreStatuses []int
}

// rawConfig is the 1:1 mapping of the YAML file. Unexported so it
// never leaks outside this file.
type rawConfig struct {
	Slack   rawSlack     `yaml:"slack"`
	Discord rawDiscord   `yaml:"discord"`
	SMTP    rawSMTP      `yaml:"smtp"`
	Metrics rawMetrics   `yaml:"metrics"`
	Services []rawService `yaml:"services"`
}

type rawSlack struct {
	Enabled bool   `yaml:"enabled"`
	Webhook string `yaml:"webhook"`
}

type rawDiscord struct {
	Enabled bool   `yaml:"enabled"`
	Webhook string `yaml:"webhook"`
}

type rawSMTP struct {
	Enabled      bool   `yaml:"enabled"`
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	AuthRequired bool   `yaml:"auth_required"`
	Username     string `yaml:"username"`
	Password     string `yaml:"password"`
	From         string `yaml:"from"`
	To           string `yaml:"to"`
}

type rawMetrics struct {
	Enabled bool   `yaml:"enabled"`
	Address string `yaml:"address"`
}

type rawService struct {
	Name           string   `yaml:"name"`
	URL            string   `yaml:"url"`
	Timeout        int      `yaml:"timeout"`
	ExpectedStatus int      `yaml:"expectedStatus"`
	IgnoreStatuses []string `yaml:"ignoreStatuses"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var raw rawConfig
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	return buildConfig(raw)
}

func buildConfig(raw rawConfig) (*Config, error) {
	cfg := &Config{
		Slack: SlackConfig{
			Enabled: raw.Slack.Enabled,
			Webhook: strings.TrimSpace(raw.Slack.Webhook),
		},
		Discord: DiscordConfig{
			Enabled: raw.Discord.Enabled,
			Webhook: strings.TrimSpace(raw.Discord.Webhook),
		},
		SMTP: SMTPConfig{
			Enabled:      raw.SMTP.Enabled,
			Host:         raw.SMTP.Host,
			Port:         raw.SMTP.Port,
			AuthRequired: raw.SMTP.AuthRequired,
			Username:     raw.SMTP.Username,
			Password:     raw.SMTP.Password,
			From:         raw.SMTP.From,
			To:           raw.SMTP.To,
		},
		Metrics: MetricsConfig{
			Enabled: raw.Metrics.Enabled,
			Address: raw.Metrics.Address,
		},
	}

	if cfg.Metrics.Enabled && cfg.Metrics.Address == "" {
		cfg.Metrics.Address = ":9090"
	}

	services, err := buildServices(raw.Services)
	if err != nil {
		return nil, err
	}
	cfg.Services = services

	return cfg, nil
}

func buildServices(raw []rawService) ([]Service, error) {
	out := make([]Service, 0, len(raw))

	for i, rs := range raw {
		url := strings.TrimSpace(rs.URL)

		timeout := time.Duration(rs.Timeout) * time.Second
		if timeout == 0 {
			timeout = 30 * time.Second
		}

		expectedStatus := rs.ExpectedStatus
		if expectedStatus == 0 {
			expectedStatus = 200
		}

		name := strings.TrimSpace(rs.Name)
		if name == "" {
			name = url
		}

		ignoreStatuses, err := parseIgnoreStatuses(rs.IgnoreStatuses)
		if err != nil {
			return nil, fmt.Errorf("service %d (%s): %w", i, url, err)
		}

		out = append(out, Service{
			Name:           name,
			URL:            url,
			Timeout:        timeout,
			ExpectedStatus: expectedStatus,
			IgnoreStatuses: ignoreStatuses,
		})
	}

	return out, nil
}

func parseIgnoreStatuses(raw []string) ([]int, error) {
	out := make([]int, 0, len(raw))
	for _, s := range raw {
		code, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			return nil, fmt.Errorf("invalid ignore status %q: %w", s, err)
		}
		out = append(out, code)
	}
	return out, nil
}

func (c *Config) Validate() error {
	if len(c.Services) == 0 {
		return fmt.Errorf("no services configured")
	}

	for i, svc := range c.Services {
		if svc.URL == "" {
			return fmt.Errorf("service %d: URL is required", i)
		}
		if svc.Timeout <= 0 {
			return fmt.Errorf("service %d: timeout must be positive", i)
		}
	}

	if c.Slack.Enabled && c.Slack.Webhook == "" {
		return fmt.Errorf("slack enabled but webhook not configured")
	}

	if c.Discord.Enabled && c.Discord.Webhook == "" {
		return fmt.Errorf("discord enabled but webhook not configured")
	}

	if !c.Slack.Enabled && !c.Discord.Enabled && !c.SMTP.Enabled {
		return fmt.Errorf("at least one notification provider must be enabled")
	}

	return nil
}
