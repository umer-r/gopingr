package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// SetupLogger configures the logger based on the log path and format.
// logPath: file path or empty string for stdout
// format: "json" or "text"
func SetupLogger(logPath, format string) (*slog.Logger, error) {
	var writer io.Writer

	if logPath == "" {
		// Default to stdout
		writer = os.Stdout
	} else {
		// Open log file
		file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, err
		}
		writer = file
	}

	var handler slog.Handler
	switch strings.ToLower(format) {
	case "json":
		handler = slog.NewJSONHandler(writer, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	case "text":
		handler = slog.NewTextHandler(writer, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	default:
		handler = slog.NewTextHandler(writer, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	}

	logger := slog.New(handler)
	return logger, nil
}
