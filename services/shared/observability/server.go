package observability

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

const (
	metricsPath = "/metrics"
	// scrapeTimeout is Prometheus's own default.
	scrapeTimeout = 10 * time.Second
)

// metricsServer serves /metrics. Its zero value serves nothing.
type metricsServer struct {
	srv *http.Server
}

// serveMetrics serves what registry has collected, in the background.
func serveMetrics(ctx context.Context, cfg MetricsConfig, registry *prometheus.Registry, l *zap.Logger) *metricsServer {
	addr := net.JoinHostPort(cfg.Host, cfg.Port)

	var lc net.ListenConfig

	lis, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		l.Error("metrics are not served", zap.String("address", addr), zap.Error(err))

		return &metricsServer{srv: nil}
	}

	mux := http.NewServeMux()
	mux.Handle("GET "+metricsPath, promhttp.HandlerFor(registry, promhttp.HandlerOpts{ //nolint:exhaustruct // the defaults
		ErrorLog: zap.NewStdLog(l),
		// One metric that fails doesn't hide the others.
		ErrorHandling: promhttp.ContinueOnError,
		// Only this format carries exemplars: the trace of a request in a histogram's bucket.
		EnableOpenMetrics: true,
	}))

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: scrapeTimeout,
		ReadTimeout:       scrapeTimeout,
		WriteTimeout:      scrapeTimeout,
	}

	l.Info("serving metrics", zap.Stringer("address", lis.Addr()), zap.String("path", metricsPath))

	go func() {
		if err := srv.Serve(lis); !errors.Is(err, http.ErrServerClosed) {
			l.Error("metrics server stopped", zap.Error(err))
		}
	}()

	return &metricsServer{srv: srv}
}

func (s *metricsServer) shutdown(ctx context.Context) error {
	if s.srv == nil {
		return nil
	}

	if err := s.srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("stop the metrics server: %w", err)
	}

	return nil
}
