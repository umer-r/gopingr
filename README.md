# gopingrr - Service Health Monitor

A Go-based service monitoring tool that checks the health of HTTP endpoints and sends alerts via Discord or Slack webhooks when services are down.

## Features

- Monitor multiple HTTP endpoints with configurable timeouts
- Support for expected status codes and ignored status codes
- Discord and Slack webhook notifications
- Structured logging with slog
- Configurable monitoring intervals
- Graceful shutdown handling

## Installation

1. Clone the repository:
```bash
git clone https://github.com/umer-r/gopingrr
cd gopingrr
```

2. Install dependencies:
```bash
go mod tidy
```

3. Build the application:
```bash
go build -o gopingr cmd/gopingr/main.go
```

## Configuration

Create a `config.yaml` file (see `configs/config.yaml` for an example):

```yaml
logPath: /var/log/gopingr.log # if not specified just send to stdout/stderr
slack:
  enabled: false
  webhook: "https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK"
discord: 
  enabled: true
  webhook: "https://discord.com/api/webhooks/YOUR/DISCORD/WEBHOOK"
sleepDuration: "10m" #s/m/h
services:
- url: https://myservice.com/health/
  timeout: 30
  expectedStatus: 200 #default 200
  ignoreStatuses: ["401"]
```

### Configuration Options

- `logPath`: Path to log file (optional, defaults to stdout)
- `slack.enabled`: Enable Slack notifications
- `slack.webhook`: Slack webhook URL
- `discord.enabled`: Enable Discord notifications
- `discord.webhook`: Discord webhook URL
- `sleepDuration`: Time between monitoring cycles (e.g., "10m", "30s", "1h")
- `services`: List of services to monitor
  - `url`: Service endpoint URL
  - `timeout`: Request timeout in seconds (default: 30)
  - `expectedStatus`: Expected HTTP status code (default: 200)
  - `ignoreStatuses`: List of status codes to ignore (e.g., ["401", "403"])

## Usage

Run the application with a configuration file:

```bash
./gopingr -config config.yaml
```

Or specify a different config file:

```bash
./gopingr -config /path/to/your/config.yaml
```

## Alert Format

When a service is down, alerts are sent in the following format:

```
Alert: `https://myservice.com/health/` is Down!
expected status code: 200 
got: 500
ignored status codes: "401"
```

## Project Structure

```
gopingr/
├── cmd/gopingr/          # Main application
├── internal/
│   ├── config/          # Configuration handling
│   ├── monitor/         # Service monitoring logic
│   └── notifier/        # Notification system
├── pkg/logger/          # Logging utilities
├── configs/             # Example configuration files
└── go.mod              # Go module file
```