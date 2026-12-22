// Package server puts the user service's gRPC API on the shared gRPC server.
package server

import (
	"fmt"

	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/user/internal/transport/grpc/handler"
)

// New returns the gRPC server that serves UserService through h. verifier checks
// which service is calling.
func New(
	cfg sharedgrpc.ServerConfig, l *zap.Logger, verifier *auth.ServiceVerifier, h userv1.UserServiceServer,
) (*sharedgrpc.Server, error) {
	srv, err := sharedgrpc.NewServer(cfg, l, verifier, handler.MapError, &userv1.UserService_ServiceDesc, h)
	if err != nil {
		return nil, fmt.Errorf("build user grpc server: %w", err)
	}

	return srv, nil
}
