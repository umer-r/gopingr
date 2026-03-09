package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/umer-r/gopingr/internal/providers"
)

func buildProviders(cfg *Config, log *slog.Logger) []providers.Provider {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	var list []providers.Provider

	if cfg.Slack.Enabled {
		list = append(list, providers.NewSlackSender(cfg.Slack.Webhook, log, httpClient))
	}
	if cfg.Discord.Enabled {
		list = append(list, providers.NewDiscordSender(cfg.Discord.Webhook, log, httpClient))
	}
	if cfg.SMTP.Enabled {
		list = append(list, providers.NewSMTPSender(providers.SMTPConfig{
			Host:         cfg.SMTP.Host,
			Port:         cfg.SMTP.Port,
			AuthRequired: cfg.SMTP.AuthRequired,
			Username:     cfg.SMTP.Username,
			Password:     cfg.SMTP.Password,
			From:         cfg.SMTP.From,
			To:           cfg.SMTP.To,
		}, log))
	}

	return list
}
