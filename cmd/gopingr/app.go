package main

import (
	"context"
	"errors"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/umer-r/gopingr/internal/health"
	"github.com/umer-r/gopingr/internal/metrics"
	"github.com/umer-r/gopingr/internal/notifier"
)

type application struct {
	log           *slog.Logger
	checker       *health.Checker
	notifier      *notifier.Notifier
	metricsHandle *metrics.Metrics
	metricsServer *metrics.Server
	services      []Service
	sleepDuration time.Duration
}

func (app *application) Run(parentCtx context.Context) error {
	ctx, stop := signal.NotifyContext(parentCtx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	g, ctx := errgroup.WithContext(ctx)

	// start metrics server if enabled
	if app.metricsServer != nil {
		g.Go(func() error {
			return app.metricsServer.Start(ctx)
		})
	}

	g.Go(func() error {
		return app.runMonitoringLoop(ctx)
	})

	if err := g.Wait(); err != nil {
		if errors.Is(err, context.Canceled) {
			app.log.Info("shutdown requested")
			return nil
		}
		app.log.Error("run failed", "err", err)
		return err
	}
	app.log.Info("app stopped")
	return nil
}

func (app *application) runMonitoringLoop(ctx context.Context) error {
	if err := app.runOneCycle(ctx); err != nil {
		app.log.Error("initial monitoring cycle failed", "err", err)
	}

	ticker := time.NewTicker(app.sleepDuration)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			app.log.Info("monitor loop shutting down")
			return nil
		case <-ticker.C:
			if err := app.runOneCycle(ctx); err != nil {
				app.log.Error("monitoring cycle error", "err", err)
			}
		}
	}
}
