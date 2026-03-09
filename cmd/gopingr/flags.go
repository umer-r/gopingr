package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/umer-r/gopingr/internal/health"
	"github.com/umer-r/gopingr/internal/metrics"
	"github.com/umer-r/gopingr/internal/notifier"
	"github.com/umer-r/gopingr/pkg/logger"
	"github.com/umer-r/gopingr/pkg/timeutil"
)

func initAppFromFlags() (*application, func() error, error) {
	interval := flag.String("interval", "10m", "monitoring cycle interval (e.g. \"60s\", \"10m\", \"1h\")")
	configPath := flag.String("config", "./configs/config.yaml", "path to configuration file")
	logPath := flag.String("logfile", "", "file path to store logs (e.g. /var/log/gopingr/gopingr.log)")
	logFormat := flag.String("format", "text", "log format (json|text)")
	logLevel := flag.String("level", "info", "log level (debug|info|warn|error)")
	showHelp := flag.Bool("help", false, "show help")

	flag.Parse()

	if *showHelp {
		flag.Usage()
		os.Exit(0)
	}

	cfg, err := LoadConfig(*configPath)
	if err != nil {
		return nil, nil, fmt.Errorf("load config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, nil, fmt.Errorf("validate config: %w", err)
	}

	log, closeLogger, err := logger.SetupLogger(*logPath, *logFormat, strings.ToLower(*logLevel))
	if err != nil {
		return nil, nil, fmt.Errorf("setup logger: %w", err)
	}

	sleepDuration, err := timeutil.GetSleepDuration(*interval)
	if err != nil {
		if closeLogger != nil {
			_ = closeLogger()
		}
		return nil, nil, fmt.Errorf("invalid interval %q: %w", *interval, err)
	}

	// --- metrics ---
	var reg *prometheus.Registry
	var metricsHandle *metrics.Metrics
	var metricsServer *metrics.Server

	if cfg.Metrics.Enabled {
		reg = prometheus.NewRegistry()
		metricsHandle = metrics.NewMetrics(reg)
		metricsServer = metrics.NewServer(reg, cfg.Metrics.Address, log)
	} else {
		log.Info("metrics disabled")
	}

	// --- health checker ---
	checker := health.NewChecker()

	// --- notification providers ---
	notifProviders := buildProviders(cfg, log)
	notif := notifier.NewNotifier(notifProviders, log)

	app := &application{
		log:           log,
		checker:       checker,
		notifier:      notif,
		metricsHandle: metricsHandle,
		metricsServer: metricsServer,
		services:      cfg.Services,
		sleepDuration: sleepDuration,
	}

	cleanup := func() error {
		if closeLogger != nil {
			return closeLogger()
		}
		return nil
	}

	return app, cleanup, nil
}
