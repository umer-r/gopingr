package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/umer-r/gopingr/internal/config"
	"github.com/umer-r/gopingr/internal/monitor"
)

// Notifier handles sending notifications to Discord and Slack
type Notifier struct {
	config *config.Config
	logger *slog.Logger
	client *http.Client
}

// SlackPayload represents the payload structure for Slack webhooks
type SlackPayload struct {
	Text string `json:"text"`
}

// DiscordPayload represents the payload structure for Discord webhooks
type DiscordPayload struct {
	Content string `json:"content"`
}

// NewNotifier creates a new notifier instance
func NewNotifier(cfg *config.Config, logger *slog.Logger) *Notifier {
	return &Notifier{
		config: cfg,
		logger: logger,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SendAlert sends an alert for a failed service check
func (n *Notifier) SendAlert(ctx context.Context, result monitor.CheckResult) error {
	message := n.formatAlertMessage(result)

	var errors []string

	// Send to Slack if enabled
	if n.config.Slack.Enabled {
		if err := n.sendSlackAlert(ctx, message); err != nil {
			errors = append(errors, fmt.Sprintf("slack: %v", err))
		}
	}

	// Send to Discord if enabled
	if n.config.Discord.Enabled {
		if err := n.sendDiscordAlert(ctx, message); err != nil {
			errors = append(errors, fmt.Sprintf("discord: %v", err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to send some notifications: %s", strings.Join(errors, ", "))
	}

	return nil
}

// SendAlerts sends alerts for multiple failed service checks
func (n *Notifier) SendAlerts(ctx context.Context, results []monitor.CheckResult) error {
	if len(results) == 0 {
		return nil
	}

	var errors []string

	for _, result := range results {
		if err := n.SendAlert(ctx, result); err != nil {
			errors = append(errors, fmt.Sprintf("service %s: %v", result.Service.URL, err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to send some alerts: %s", strings.Join(errors, ", "))
	}

	return nil
}

// formatAlertMessage formats the alert message according to the specified format
func (n *Notifier) formatAlertMessage(result monitor.CheckResult) string {
	var message strings.Builder

	message.WriteString(fmt.Sprintf("Alert: `%s` is Down!\n", result.Service.URL))
	message.WriteString(fmt.Sprintf("expected status code: %d\n", result.Service.ExpectedStatus))

	if result.Error != nil {
		message.WriteString(fmt.Sprintf("got: %s\n", result.Error.Error()))
	} else {
		message.WriteString(fmt.Sprintf("got: %d\n", result.StatusCode))
	}

	if len(result.Service.IgnoreStatuses) > 0 {
		message.WriteString(fmt.Sprintf("ignored status codes: \"%s\"", strings.Join(result.Service.IgnoreStatuses, "\", \"")))
	}

	return message.String()
}

// sendSlackAlert sends an alert to Slack
func (n *Notifier) sendSlackAlert(ctx context.Context, message string) error {
	payload := SlackPayload{
		Text: message,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal slack payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", n.config.Slack.Webhook, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create slack request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send slack request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack webhook returned status %d", resp.StatusCode)
	}

	n.logger.Info("Slack alert sent successfully")
	return nil
}

// sendDiscordAlert sends an alert to Discord
func (n *Notifier) sendDiscordAlert(ctx context.Context, message string) error {
	payload := DiscordPayload{
		Content: message,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal discord payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", n.config.Discord.Webhook, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create discord request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send discord request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("discord webhook returned status %d", resp.StatusCode)
	}

	n.logger.Info("Discord alert sent successfully")
	return nil
}
