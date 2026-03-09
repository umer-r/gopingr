package main

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/umer-r/gopingr/internal/health"
	"github.com/umer-r/gopingr/internal/notifier"
	"github.com/umer-r/gopingr/pkg/genid"
)

func (app *application) runOneCycle(ctx context.Context) error {
	cycleID, err := genid.New()
	if err != nil {
		app.log.Error("failed to generate cycle id", "err", err)
		cycleID = fmt.Sprintf("fallback-%d", time.Now().UnixNano())
	}

	cycleLog := app.log.With("cycle_id", cycleID)
	cycleLog.Info("starting monitoring cycle")

	var alerts []notifier.AlertPayload

	for _, svc := range app.services {
		target := health.Target{
			URL:            svc.URL,
			Timeout:        svc.Timeout,
			ExpectedStatus: svc.ExpectedStatus,
			IgnoreStatuses: svc.IgnoreStatuses,
		}

		result := app.checker.Check(ctx, target)

		app.logCheckResult(cycleLog, svc, result)
		app.recordMetrics(svc, result)

		if !result.IsHealthy {
			alerts = append(alerts, buildAlertPayload(svc, result, cycleID))
		}
	}

	if len(alerts) > 0 {
		cycleLog.Warn("some services are down", "count", len(alerts))
		if err := app.notifier.SendAlerts(ctx, alerts); err != nil {
			cycleLog.Error("failed to send alerts", "err", err)
		}
	} else {
		cycleLog.Info("all services are healthy")
	}

	if app.metricsHandle != nil {
		app.metricsHandle.NoOfServicesGauge.Set(float64(len(app.services)))
		app.metricsHandle.MonitoringCyclesCount.Inc()
	}

	cycleLog.Info("monitoring cycle completed")
	return nil
}

func (app *application) logCheckResult(log *slog.Logger, svc Service, r health.Result) {
	if r.Err != nil {
		log.Error("service check failed",
			"name", svc.Name,
			"url", svc.URL,
			"error", r.Err,
			"response_time_ms", r.ResponseTime.Milliseconds())
		return
	}

	log.Info("service check completed",
		"name", svc.Name,
		"url", svc.URL,
		"status_code", r.StatusCode,
		"expected", svc.ExpectedStatus,
		"healthy", r.IsHealthy,
		"response_time_ms", r.ResponseTime.Milliseconds())
}

func (app *application) recordMetrics(svc Service, r health.Result) {
	if app.metricsHandle == nil {
		return
	}

	outcome := "success"
	if !r.IsHealthy {
		outcome = "failure"
	}

	app.metricsHandle.RequestDuration.WithLabelValues(svc.Name, outcome).Observe(r.ResponseTime.Seconds())

	if r.IsHealthy {
		app.metricsHandle.CurrentlyUpServices.WithLabelValues(svc.Name).Set(1)
	} else {
		app.metricsHandle.CurrentlyUpServices.WithLabelValues(svc.Name).Set(0)
	}
}

func buildAlertPayload(svc Service, r health.Result, cycleID string) notifier.AlertPayload {
	errMsg := ""
	if r.Err != nil {
		errMsg = r.Err.Error()
	}

	name := ""
	if svc.Name != svc.URL {
		name = svc.Name
	}

	return notifier.AlertPayload{
		Name:           name,
		URL:            svc.URL,
		ExpectedStatus: svc.ExpectedStatus,
		Error:          errMsg,
		StatusCode:     r.StatusCode,
		IgnoreStatuses: svc.IgnoreStatuses,
		CycleID:        cycleID,
		ResponseTime:   strconv.FormatInt(r.ResponseTime.Milliseconds(), 10),
		IsHealthy:      r.IsHealthy,
	}
}
