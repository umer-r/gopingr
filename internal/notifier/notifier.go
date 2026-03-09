package notifier

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/umer-r/gopingr/internal/providers"
)

type Notifier struct {
	logger    *slog.Logger
	providers []providers.Provider
}

func NewNotifier(providerList []providers.Provider, logger *slog.Logger) *Notifier {
	return &Notifier{
		providers: providerList,
		logger:    logger,
	}
}

type AlertPayload struct {
	Name           string
	URL            string
	ExpectedStatus int
	Error          string
	StatusCode     int
	IgnoreStatuses []int
	CycleID        string
	ResponseTime   string
	IsHealthy      bool
}

func (n *Notifier) SendAlert(ctx context.Context, payload AlertPayload) error {
	var errs []string
	for _, p := range n.providers {
		if err := p.Send(ctx, payload); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", p.Name(), err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("failed to send some notifications: %s", strings.Join(errs, ", "))
	}
	return nil
}

func (n *Notifier) SendAlerts(ctx context.Context, payloads []AlertPayload) error {
	if len(payloads) == 0 {
		return nil
	}

	var errs []string
	for _, p := range payloads {
		if err := n.SendAlert(ctx, p); err != nil {
			errs = append(errs, fmt.Sprintf("service %s: %v", p.URL, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("failed to send some alerts: %s", strings.Join(errs, ", "))
	}
	return nil
}
