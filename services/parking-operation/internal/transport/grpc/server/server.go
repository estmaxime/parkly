// Package server puts the parking-operation service's gRPC API on the shared
// gRPC server.
package server

import (
	"fmt"

	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"

	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/grpc/handler"
)

// New returns the gRPC server that serves ParkingOperationService through h.
// verifier checks which service is calling.
func New(
	cfg sharedgrpc.ServerConfig,
	l *zap.Logger,
	verifier *auth.ServiceVerifier,
	h parkingoperationv1.ParkingOperationServiceServer,
) (*sharedgrpc.Server, error) {
	srv, err := sharedgrpc.NewServer(
		cfg, l, verifier, handler.MapError, &parkingoperationv1.ParkingOperationService_ServiceDesc, h)
	if err != nil {
		return nil, fmt.Errorf("build parking-operation grpc server: %w", err)
	}

	return srv, nil
}
