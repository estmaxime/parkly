// Package server puts the booking-payment service's gRPC API on the shared gRPC
// server.
package server

import (
	"fmt"

	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"
)

// New returns the gRPC server that serves BookingPaymentService through h.
// verifier checks which service is calling. No error mapper is needed: the only
// service errors its two reads return are internal ones.
func New(
	cfg sharedgrpc.ServerConfig,
	l *zap.Logger,
	verifier *auth.ServiceVerifier,
	h bookingpaymentv1.BookingPaymentServiceServer,
) (*sharedgrpc.Server, error) {
	srv, err := sharedgrpc.NewServer(cfg, l, verifier, nil, &bookingpaymentv1.BookingPaymentService_ServiceDesc, h)
	if err != nil {
		return nil, fmt.Errorf("build booking-payment grpc server: %w", err)
	}

	return srv, nil
}
