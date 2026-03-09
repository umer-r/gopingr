# builder stage
FROM golang:1.25-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /src

# copy modules, download dependencies (speeds rebuilds)
COPY go.mod go.sum ./
RUN go mod download

# copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /gopingr ./cmd/gopingr

# final minimal image
FROM alpine:3.22

COPY --from=builder /gopingr /app/gopingr

WORKDIR /app

# Default: expect config at /app/configs/config.yaml inside container
# (override with runtime arg)

ENTRYPOINT ["/app/gopingr"]
CMD ["-config", "/app/configs/config.yaml"]
