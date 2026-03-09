package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

var discordTemplateDown string = "discord_down.tmpl"

type DiscordProvider struct {
	webhookURL string
	client     *http.Client
	logger     *slog.Logger
}

func NewDiscordSender(webhookURL string, logger *slog.Logger, client *http.Client) *DiscordProvider {
	return &DiscordProvider{webhookURL: webhookURL, logger: logger, client: client}
}

type discordPayload struct {
	Content string `json:"content"`
}

func (d *DiscordProvider) Send(ctx context.Context, data any) error {
	msg, err := RenderTemplate(discordTemplateDown, data)
	if err != nil {
		return err
	}

	payload := discordPayload{Content: msg}
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.webhookURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("http: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("discord webhook returned %d", resp.StatusCode)
	}

	d.logger.Info("discord alert sent")
	return nil
}

func (d *DiscordProvider) Name() string {
	return "discord"
}
