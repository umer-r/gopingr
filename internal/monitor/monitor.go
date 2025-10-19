package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/umer-r/gopingr/internal/config"
)

// Monitor handles service monitoring
type Monitor struct {
	config *config.Config
	logger *slog.Logger
	client *http.Client
}

// CheckResult represents the result of a service check
type CheckResult struct {
	Service      config.Service
	StatusCode   int
	ResponseTime time.Duration
	Error        error
	IsHealthy    bool
	ShouldAlert  bool
}

// NewMonitor creates a new monitor instance
func NewMonitor(cfg *config.Config, logger *slog.Logger) *Monitor {
	return &Monitor{
		config: cfg,
		logger: logger,
		client: &http.Client{
			Timeout: 30 * time.Second, // Default timeout, will be overridden per request
		},
	}
}

// CheckService checks a single service
func (m *Monitor) CheckService(ctx context.Context, service config.Service) CheckResult {
	start := time.Now()

	// Create request with timeout
	req, err := http.NewRequestWithContext(ctx, "GET", service.URL, nil)
	if err != nil {
		return CheckResult{
			Service:     service,
			Error:       fmt.Errorf("failed to create request: %w", err),
			IsHealthy:   false,
			ShouldAlert: true,
		}
	}

	// Set timeout for this specific request
	timeout := time.Duration(service.Timeout) * time.Second
	client := &http.Client{Timeout: timeout}

	resp, err := client.Do(req)
	responseTime := time.Since(start)

	if err != nil {
		return CheckResult{
			Service:      service,
			Error:        fmt.Errorf("request failed: %w", err),
			ResponseTime: responseTime,
			IsHealthy:    false,
			ShouldAlert:  true,
		}
	}
	defer resp.Body.Close()

	// Check if status code is expected
	isExpected := resp.StatusCode == service.ExpectedStatus

	// Check if status code should be ignored
	shouldIgnore := false
	statusStr := strconv.Itoa(resp.StatusCode)
	for _, ignored := range service.IgnoreStatuses {
		if ignored == statusStr {
			shouldIgnore = true
			break
		}
	}

	// Determine if service is healthy
	isHealthy := isExpected || shouldIgnore
	shouldAlert := !isHealthy

	return CheckResult{
		Service:      service,
		StatusCode:   resp.StatusCode,
		ResponseTime: responseTime,
		IsHealthy:    isHealthy,
		ShouldAlert:  shouldAlert,
	}
}

// CheckAllServices checks all configured services
func (m *Monitor) CheckAllServices(ctx context.Context) []CheckResult {
	results := make([]CheckResult, 0, len(m.config.Services))

	for _, service := range m.config.Services {
		m.logger.Debug("Checking service", "url", service.URL)

		result := m.CheckService(ctx, service)
		results = append(results, result)

		if result.Error != nil {
			m.logger.Error("Service check failed",
				"url", service.URL,
				"error", result.Error,
				"response_time", result.ResponseTime)
		} else {
			m.logger.Info("Service check completed",
				"url", service.URL,
				"status_code", result.StatusCode,
				"expected", service.ExpectedStatus,
				"healthy", result.IsHealthy,
				"response_time", result.ResponseTime)
		}
	}

	return results
}

// GetFailedServices returns only the services that failed their health checks
func (m *Monitor) GetFailedServices(results []CheckResult) []CheckResult {
	var failed []CheckResult
	for _, result := range results {
		if result.ShouldAlert {
			failed = append(failed, result)
		}
	}
	return failed
}
