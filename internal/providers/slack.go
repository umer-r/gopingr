package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

var slackTemplate string = "slack.tmpl"

type SlackProvider struct {
	webhookURL string
	client     *http.Client
	logger     *slog.Logger
}

func NewSlackSender(webhookURL string, logger *slog.Logger, client *http.Client) *SlackProvider {
	return &SlackProvider{webhookURL: webhookURL, logger: logger, client: client}
}

type slackPayload struct {
	Text string `json:"text"`
}

func (s *SlackProvider) Send(ctx context.Context, data any) error {
	msg, err := RenderTemplate(slackTemplate, data)
	if err != nil {
		return err
	}

	p := slackPayload{Text: msg}
	b, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.webhookURL, bytes.NewBuffer(b))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("http: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack webhook returned %d", resp.StatusCode)
	}

	s.logger.Info("slack alert sent")
	return nil
}

func (s *SlackProvider) Name() string {
	return "slack"
}
