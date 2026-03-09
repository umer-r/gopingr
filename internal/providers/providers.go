package providers

import (
	"context"
	"embed"
)

//go:embed "templates"
var FS embed.FS

type Provider interface {
	Send(ctx context.Context, data any) error
	Name() string
}
