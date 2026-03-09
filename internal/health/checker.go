package health

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// HTTP health checker. given a URL, timeout, expected status, and ignore list, make a request and return a result.

type Target struct {
	URL            string
	Timeout        time.Duration
	ExpectedStatus int
	IgnoreStatuses []int
}

type Result struct {
	StatusCode   int
	ResponseTime time.Duration
	Err          error
	IsHealthy    bool
}

type Checker struct {
	client *http.Client
}

func NewChecker() *Checker {
	return &Checker{
		client: &http.Client{},
	}
}

func (c *Checker) Check(ctx context.Context, t Target) Result {
	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.URL, nil)
	if err != nil {
		return Result{Err: fmt.Errorf("create request: %w", err)}
	}

	client := &http.Client{Timeout: t.Timeout}
	resp, err := client.Do(req)
	elapsed := time.Since(start)

	if err != nil {
		return Result{
			ResponseTime: elapsed,
			Err:          fmt.Errorf("request failed: %w", err),
		}
	}
	defer resp.Body.Close()

	healthy := resp.StatusCode == t.ExpectedStatus
	if !healthy {
		for _, code := range t.IgnoreStatuses {
			if resp.StatusCode == code {
				healthy = true
				break
			}
		}
	}

	return Result{
		StatusCode:   resp.StatusCode,
		ResponseTime: elapsed,
		IsHealthy:    healthy,
	}
}
