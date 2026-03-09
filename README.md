# gopingr

Lightweight HTTP health-check monitor with Slack, Discord, and SMTP alerts. Exposes Prometheus metrics.

## Configuration

Create a YAML config (see `configs/config.yaml`):

```yaml
metrics:
  enabled: true
  address: ":9090"           # optional, defaults to :9090

slack:
  enabled: false
  webhook: "https://hooks.slack.com/services/..."

discord:
  enabled: true
  webhook: "https://discord.com/api/webhooks/..."

smtp:
  enabled: false
  host: "smtp.example.com"
  port: 587
  auth_required: true
  username: "user"
  password: "pass"
  from: "alerts@example.com"
  to: "oncall@example.com"

services:
  - name: "my-api"
    url: https://api.example.com/health
    timeout: 15              # seconds, default 30
    expectedStatus: 200      # default 200
    ignoreStatuses: ["401"]
```

At least one notification provider (slack, discord, or smtp) must be enabled.

## Flags

```
-config    path to config file       (default: ./configs/config.yaml)
-interval  monitoring cycle interval  (default: 10m, minimum: 10s)
-logfile   file path for logs         (default: stdout only)
-format    log format: json|text      (default: text)
-level     log level: debug|info|warn|error (default: info)
```

## Run as Binary

```bash
make build
./bin/gopingr -config ./configs/config.yaml -interval 5m
```

## Run with Docker

```bash
docker build -t gopingr .
docker run -v $(pwd)/configs:/app/configs gopingr -interval 5m
```

## Run with systemd

Create `/etc/systemd/system/gopingr.service`:

```ini
[Unit]
Description=gopingr health monitor
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/gopingr -config /etc/gopingr/config.yaml -interval 5m -format json
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
```

```bash
sudo cp bin/gopingr /usr/local/bin/
sudo mkdir -p /etc/gopingr && sudo cp configs/config.yaml /etc/gopingr/
sudo systemctl daemon-reload
sudo systemctl enable --now gopingr
```

## Run on Kubernetes

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: gopingr-config
data:
  config.yaml: |
    # paste your config here
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gopingr
spec:
  replicas: 1
  selector:
    matchLabels:
      app: gopingr
  template:
    metadata:
      labels:
        app: gopingr
    spec:
      containers:
        - name: gopingr
          image: gopingr:latest
          args: ["-config", "/etc/gopingr/config.yaml", "-interval", "5m", "-format", "json"]
          ports:
            - containerPort: 9090
              name: metrics
          volumeMounts:
            - name: config
              mountPath: /etc/gopingr
      volumes:
        - name: config
          configMap:
            name: gopingr-config
```

## Prometheus

When metrics are enabled, scrape `http://<host>:9090/metrics`. Exposed metrics:

| Metric | Type | Description |
|---|---|---|
| `gopingr_services_total` | gauge | Number of configured services |
| `gopingr_services_up` | gauge (per service) | 1 if healthy, 0 if down |
| `gopingr_request_latency_seconds` | histogram | Health check latency |
| `gopingr_monitoring_cycles_total` | counter | Completed monitoring cycles |

## Project Structure

```
cmd/gopingr/          application entry point + orchestration
internal/health/      pure HTTP health checker
internal/notifier/    alert dispatcher
internal/providers/   notification providers (slack, discord, smtp)
internal/metrics/     prometheus metrics + server
pkg/                  shared utilities (logger, genid, timeutil)
```
