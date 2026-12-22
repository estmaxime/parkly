package interceptors

import (
	"context"
	"errors"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrorMapper turns a service's own error into the status its caller gets. It
// returns false for errors it doesn't know, which become INTERNAL. A status must
// never carry internal error text.
type ErrorMapper func(err error) (*status.Status, bool)

// MapErrors answers a handler's plain error with a status. An error mapErr doesn't
// know is INTERNAL without its text; LogCalls logs the cause.
func MapErrors(mapErr ErrorMapper) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)
		if err != nil {
			return nil, toStatus(err, mapErr).Err()
		}

		return resp, nil
	}
}

// Recover turns a panic into an error that carries its stack, which is logged and
// answered as INTERNAL.
func Recover() grpc.UnaryServerInterceptor {
	return recovery.UnaryServerInterceptor()
}

// toStatus returns the status err is answered with.
func toStatus(err error, mapErr ErrorMapper) *status.Status {
	if err == nil {
		return status.New(codes.OK, "")
	}

	if mapErr != nil {
		if mapped, ok := mapErr(err); ok {
			return mapped
		}
	}

	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return status.FromContextError(err)
	}

	if st, ok := status.FromError(err); ok {
		return st
	}

	return status.New(codes.Internal, "internal error")
}
