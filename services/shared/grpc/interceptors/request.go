// Package interceptors holds what every gRPC call between services goes through.
//
// On the server, from the outside in: RequestContext (request ID and logger),
// MapErrors (errors to statuses), LogCalls, Recover (panics) and Authorize (who is
// calling, and whether they may). On the client: ForwardRequestID.
//
// Only unary calls are covered, and CallersOf refuses a service with a streaming
// one: it would run without any of them, Authorize included.
package interceptors

import (
	"context"

	"github.com/google/uuid"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/selector"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	healthv1 "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/estmaxime/parkly/services/shared/logger"
)

// requestIDKey is the metadata key that carries the request ID between services.
const requestIDKey = "x-request-id"

// RequestContext gives every call the request ID its caller sent, or a new one,
// and puts a logger tagged with it in the context.
func RequestContext(base *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		ctx = logger.WithCtx(ctx, base)

		return handler(logger.WithRequestID(ctx, incomingRequestID(ctx)), req)
	}
}

// ForwardRequestID sends the request ID in the context along with a call, so one
// ID follows a request through every service.
func ForwardRequestID() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context, method string, req, reply any,
		cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption,
	) error {
		if requestID, ok := logger.RequestIDFromCtx(ctx); ok {
			ctx = metadata.AppendToOutgoingContext(ctx, requestIDKey, requestID.String())
		}

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// incomingRequestID returns the caller's request ID, or a new one when it sent
// none or something that isn't a UUID.
func incomingRequestID(ctx context.Context) uuid.UUID {
	if values := metadata.ValueFromIncomingContext(ctx, requestIDKey); len(values) > 0 {
		if requestID, err := uuid.Parse(values[0]); err == nil {
			return requestID
		}
	}

	return uuid.New()
}

// exceptHealth runs i for every call but the standard health checks, which
// Kubernetes sends without a token every few seconds.
func exceptHealth(i grpc.UnaryServerInterceptor) grpc.UnaryServerInterceptor {
	return selector.UnaryServerInterceptor(i, selector.MatchFunc(
		func(_ context.Context, call interceptors.CallMeta) bool {
			return call.Service != healthv1.Health_ServiceDesc.ServiceName
		}))
}
