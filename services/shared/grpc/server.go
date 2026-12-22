// Package grpc builds the gRPC servers and clients the services call each other
// with. Both sides prove and check who is calling with service tokens
// (auth.ServiceSigner and auth.ServiceVerifier); see interceptors for what every
// call goes through.
package grpc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc/filters"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/keepalive"

	healthv1 "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/grpc/interceptors"
)

const (
	// maxConnectionAge makes clients reconnect now and then. They look the
	// address up again when they do, which is how they find new pods.
	maxConnectionAge      = 5 * time.Minute
	maxConnectionAgeGrace = 10 * time.Second
)

// Server is a service's gRPC server.
type Server struct {
	cfg    ServerConfig
	srv    *grpc.Server
	health *health.Server
}

// NewServer returns a Server for the generated service desc, implemented by impl.
// verifier checks who calls, mapErr turns the service's own errors into statuses.
//
// It fails when a method of desc doesn't say who may call it (allowed_callers in
// its .proto file). It also answers the standard health checks, without a token,
// for Kubernetes probes. Every other call is traced and measured.
func NewServer(
	cfg ServerConfig,
	l *zap.Logger,
	verifier *auth.ServiceVerifier,
	mapErr interceptors.ErrorMapper,
	desc *grpc.ServiceDesc,
	impl any,
) (*Server, error) {
	callers, err := interceptors.CallersOf(desc)
	if err != nil {
		return nil, fmt.Errorf("read who may call %s: %w", desc.ServiceName, err)
	}

	srv := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler(otelgrpc.WithFilter(filters.Not(filters.HealthCheck())))),
		grpc.ChainUnaryInterceptor(
			interceptors.RequestContext(l),
			interceptors.MapErrors(mapErr),
			interceptors.LogCalls(l, mapErr),
			interceptors.Recover(),
			interceptors.Authorize(verifier, callers),
		),
		grpc.KeepaliveParams(keepalive.ServerParameters{ //nolint:exhaustruct // the rest keep gRPC's defaults
			MaxConnectionAge:      maxConnectionAge,
			MaxConnectionAgeGrace: maxConnectionAgeGrace,
		}),
	)
	srv.RegisterService(desc, impl)

	checks := health.NewServer()
	healthv1.RegisterHealthServer(srv, checks)

	return &Server{cfg: cfg, srv: srv, health: checks}, nil
}

// Run serves until Shutdown is called, which makes it return nil.
func (s *Server) Run() error {
	var lc net.ListenConfig

	lis, err := lc.Listen(context.Background(), "tcp", net.JoinHostPort(s.cfg.Host, s.cfg.Port))
	if err != nil {
		return fmt.Errorf("listen for grpc: %w", err)
	}

	return s.Serve(lis)
}

// Serve is Run on an open listener, which it closes.
func (s *Server) Serve(lis net.Listener) error {
	if err := s.srv.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		return fmt.Errorf("serve grpc: %w", err)
	}

	return nil
}

// Shutdown reports the service as not serving, stops accepting calls and waits
// for the running ones. When ctx ends first, it cancels them.
func (s *Server) Shutdown(ctx context.Context) error {
	s.health.Shutdown()

	stopped := make(chan struct{})

	go func() {
		defer close(stopped)

		s.srv.GracefulStop()
	}()

	select {
	case <-stopped:
		return nil
	case <-ctx.Done():
		s.srv.Stop()
		<-stopped

		return fmt.Errorf("shut down grpc server: %w", ctx.Err())
	}
}
