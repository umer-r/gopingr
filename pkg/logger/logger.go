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
func SetupLogger(logPath, format, level string) (*slog.Logger, func() error, error) {
	var (
        writer io.Writer = os.Stdout
        file   *os.File
    )

	if logPath != "" {
        var err error
        file, err = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
        if err != nil {
            return nil, nil, err
        }
        writer = io.MultiWriter(os.Stdout, file)
    }

	// if logPath == "" {
	// 	writer = os.Stdout
	// } else {
	// 	// Open log file
	// 	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	writer = io.MultiWriter(os.Stdout, file)
	// }

	var logLevel slog.Level
	switch level {
	case "error":
		logLevel = slog.LevelError
	case "warn":
		logLevel = slog.LevelWarn
	case "info":
		logLevel = slog.LevelInfo
	case "debug":
		logLevel = slog.LevelDebug
	default:
		logLevel = slog.LevelInfo
	}

	var handler slog.Handler
	switch strings.ToLower(format) {
	case "json":
		handler = slog.NewJSONHandler(writer, &slog.HandlerOptions{
			Level: logLevel,
		})
	default:
		handler = slog.NewTextHandler(writer, &slog.HandlerOptions{
			Level: logLevel,
		})
	}

	logger := slog.New(handler)

	closeFn := func() error {
        if file != nil {
            return file.Close()
        }
        return nil
    }

	return logger, closeFn, nil
}
