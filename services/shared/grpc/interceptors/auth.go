package interceptors

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/auth"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	authv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/auth/v1"

	sharedauth "github.com/estmaxime/parkly/services/shared/auth"
)

var (
	errNotAService      = errors.New("not a service in the generated descriptors")
	errStreaming        = errors.New("streaming calls are not supported: no interceptor would check them")
	errNoAllowedCallers = errors.New("allowed_callers is not set")
	errUnknownCaller    = errors.New("allowed_callers names an unknown service")
)

// Callers maps each full method name ("/package.Service/Method") to the services
// that may call it.
type Callers map[string][]sharedauth.Service

// CallersOf reads who may call each method of desc from the allowed_callers option
// in its .proto file. It fails when a method doesn't set it or is streaming.
func CallersOf(desc *grpc.ServiceDesc) (Callers, error) {
	found, err := protoregistry.GlobalFiles.FindDescriptorByName(protoreflect.FullName(desc.ServiceName))
	if err != nil {
		return nil, fmt.Errorf("find descriptor: %w", err)
	}

	service, ok := found.(protoreflect.ServiceDescriptor)
	if !ok {
		return nil, errNotAService
	}

	callers := make(Callers, service.Methods().Len())

	for i := range service.Methods().Len() {
		method := service.Methods().Get(i)

		allowed, err := allowedCallers(method)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", method.Name(), err)
		}

		callers["/"+desc.ServiceName+"/"+string(method.Name())] = allowed
	}

	return callers, nil
}

// Authorize lets a call through only with a valid service token of a service in
// callers: UNAUTHENTICATED without one, PERMISSION_DENIED for any other service.
// Health checks need no token.
func Authorize(verifier *sharedauth.ServiceVerifier, callers Callers) grpc.UnaryServerInterceptor {
	return exceptHealth(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		token, err := auth.AuthFromMD(ctx, "bearer")
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "a service token is required")
		}

		caller, err := verifier.Verify(token)
		if err != nil {
			logging.AddFields(ctx, logging.Fields{"auth.error", err.Error()})

			return nil, status.Error(codes.Unauthenticated, "the service token is invalid or expired")
		}

		logging.AddFields(ctx, logging.Fields{"caller", string(caller)})

		if !slices.Contains(callers[info.FullMethod], caller) {
			return nil, status.Errorf(codes.PermissionDenied, "%s may not call this method", caller)
		}

		return handler(ctx, req)
	})
}

// allowedCallers returns the services in the method's allowed_callers option.
func allowedCallers(method protoreflect.MethodDescriptor) ([]sharedauth.Service, error) {
	if method.IsStreamingClient() || method.IsStreamingServer() {
		return nil, errStreaming
	}

	listed, ok := proto.GetExtension(method.Options(), authv1.E_AllowedCallers).([]authv1.Service)
	if !ok || len(listed) == 0 {
		return nil, errNoAllowedCallers
	}

	allowed := make([]sharedauth.Service, 0, len(listed))

	for _, value := range listed {
		// SERVICE_BOOKING_PAYMENT is booking-payment.
		name := strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(value.String(), "SERVICE_")), "_", "-")
		if !slices.Contains(sharedauth.Services(), sharedauth.Service(name)) {
			return nil, fmt.Errorf("%w: %s", errUnknownCaller, value)
		}

		allowed = append(allowed, sharedauth.Service(name))
	}

	return allowed, nil
}
