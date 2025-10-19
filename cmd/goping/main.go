package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/umer-r/gopingr/internal/config"
	"github.com/umer-r/gopingr/internal/monitor"
	"github.com/umer-r/gopingr/internal/notifier"
	"github.com/umer-r/gopingr/pkg/logger"
)

func main() {
	// Parse command line flags
	logFormat := flag.String("format", "text", "Log format (json|text)")
	configPath := flag.String("config", "config.yaml", "Path to configuration file")
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Invalid configuration: %v\n", err)
		os.Exit(1)
	}

	// Setup logger
	log, err := logger.SetupLogger(cfg.LogPath, *logFormat)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to setup logger: %v\n", err)
		os.Exit(1)
	}

	log.Info("Starting goping service monitor", "config", *configPath)

	// Create monitor and notifier
	mon := monitor.NewMonitor(cfg, log)
	notif := notifier.NewNotifier(cfg, log)

	// Parse sleep duration
	sleepDuration, err := cfg.GetSleepDuration()
	if err != nil {
		log.Error("Invalid sleep duration", "duration", cfg.SleepDuration, "error", err)
		os.Exit(1)
	}

	log.Info("Configuration loaded successfully",
		"services", len(cfg.Services),
		"sleep_duration", sleepDuration,
		"slack_enabled", cfg.Slack.Enabled,
		"discord_enabled", cfg.Discord.Enabled)

	// Create context that can be cancelled
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start monitoring loop in a goroutine
	go func() {
		ticker := time.NewTicker(sleepDuration)
		defer ticker.Stop()

		// Run initial check
		runMonitoringCycle(ctx, mon, notif, log)

		// Continue with periodic checks
		for {
			select {
			case <-ctx.Done():
				log.Info("Monitoring stopped")
				return
			case <-ticker.C:
				runMonitoringCycle(ctx, mon, notif, log)
			}
		}
	}()

	// Wait for shutdown signal
	<-sigChan
	log.Info("Received shutdown signal, stopping...")
	cancel()

	// Give some time for graceful shutdown
	time.Sleep(2 * time.Second)
	log.Info("goping stopped")
}

// runMonitoringCycle runs a single monitoring cycle
func runMonitoringCycle(ctx context.Context, mon *monitor.Monitor, notif *notifier.Notifier, log *slog.Logger) {
	log.Info("Starting monitoring cycle")

	// Check all services
	results := mon.CheckAllServices(ctx)

	// Get failed services
	failedServices := mon.GetFailedServices(results)

	if len(failedServices) > 0 {
		log.Warn("Some services are down", "failed_count", len(failedServices))

		// Send alerts for failed services
		if err := notif.SendAlerts(ctx, failedServices); err != nil {
			log.Error("Failed to send alerts", "error", err)
		}
	} else {
		log.Info("All services are healthy")
	}

	log.Info("Monitoring cycle completed")
}
