package metrics

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Server hosts the metrics HTTP endpoint
type Server struct {
	addr     string
	registry *prometheus.Registry
	srv      *http.Server
	logger	 *slog.Logger
}

// NewServer returns a new metrics Server. Pass a prometheus.Registry that contains registered collectors.
func NewServer(reg *prometheus.Registry, addr string, logger *slog.Logger) *Server {
	return &Server{
		addr: addr,
		registry: reg,
		logger: logger,
	}
}

// Start blocks until the context is cancelled or the server returns an error.
func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(s.registry, promhttp.HandlerOpts{}))

	s.srv = &http.Server{
		Addr:    s.addr,
		Handler: mux,
	}

	errChan := make(chan error, 1)
	go func() {
		s.logger.Info("starting metrics server", "addr", s.addr)
		if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
		close(errChan)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.logger.Info("shutting down metrics server")
		return s.srv.Shutdown(shutdownCtx)
	case err := <-errChan:
		return err
	}
}
