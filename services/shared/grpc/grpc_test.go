package grpc_test

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/shared/auth"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"
	"github.com/estmaxime/parkly/services/shared/grpc/grpctest"
	"github.com/estmaxime/parkly/services/shared/logger"
)

const secretEmail = "driver@example.com"

var errNoSuchUser = errors.New("no such user in table users")

// fakeUsers is a user service: getEmail answers GetEmail, and the rest is unimplemented.
type fakeUsers struct {
	userv1.UnimplementedUserServiceServer

	getEmail func(ctx context.Context) (string, error)
}

func (f fakeUsers) GetEmail(ctx context.Context, _ *userv1.GetEmailRequest) (*userv1.GetEmailResponse, error) {
	email, err := f.getEmail(ctx)
	if err != nil {
		return nil, err
	}

	return &userv1.GetEmailResponse{Email: email}, nil
}

func mapErr(err error) (*status.Status, bool) {
	if errors.Is(err, errNoSuchUser) {
		return status.New(codes.NotFound, "user not found"), true
	}

	return nil, false
}

func serverConfig() sharedgrpc.ServerConfig {
	return sharedgrpc.ServerConfig{Host: "127.0.0.1", Port: "0"}
}

// newServer returns a server of a fake user service.
func newServer(
	t *testing.T, l *zap.Logger, verifier *auth.ServiceVerifier, getEmail func(ctx context.Context) (string, error),
) *sharedgrpc.Server {
	t.Helper()

	srv, err := sharedgrpc.NewServer(serverConfig(), l, verifier, mapErr, &userv1.UserService_ServiceDesc,
		fakeUsers{UnimplementedUserServiceServer: userv1.UnimplementedUserServiceServer{}, getEmail: getEmail})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	return srv
}

// listen serves srv on a local port and returns its address and Serve's result.
func listen(t *testing.T, srv *sharedgrpc.Server) (string, <-chan error) {
	t.Helper()

	lis, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}

	served := make(chan error, 1)

	go func() { served <- srv.Serve(lis) }()

	return lis.Addr().String(), served
}

// shutdown stops srv when the test ends.
func shutdown(t *testing.T, srv *sharedgrpc.Server) {
	t.Helper()

	t.Cleanup(func() {
		// t.Context() is already cancelled here.
		if err := srv.Shutdown(context.Background()); err != nil {
			t.Errorf("Shutdown: %v", err)
		}
	})
}

// connect returns a client that calls a fake user service as caller, and the
// server's log.
func connect(
	t *testing.T, caller auth.Service, getEmail func(ctx context.Context) (string, error),
) (*grpc.ClientConn, *observer.ObservedLogs) {
	t.Helper()

	core, logs := observer.New(zapcore.DebugLevel)
	signer, verifier := grpctest.Keys(t, auth.ServiceUser, caller)

	srv := newServer(t, zap.New(core), verifier, getEmail)

	return grpctest.Connect(t, srv, auth.ServiceUser, signer), logs
}

func email(context.Context) (string, error) { return secretEmail, nil }

func TestCall(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		caller   auth.Service
		getEmail func(ctx context.Context) (string, error)
		want     codes.Code
		message  string
		logged   string
	}{
		{name: "allowed", caller: auth.ServiceBookingPayment, getEmail: email, want: codes.OK, message: "", logged: "booking-payment"},
		{
			name: "a service that may not call it", caller: auth.ServiceChatting, getEmail: email,
			want: codes.PermissionDenied, message: "chatting may not call this method", logged: "chatting",
		},
		{
			name: "mapped error", caller: auth.ServiceBookingPayment,
			getEmail: func(context.Context) (string, error) { return "", errNoSuchUser },
			want:     codes.NotFound, message: "user not found", logged: "in table users",
		},
		{
			name: "unknown error hides its text", caller: auth.ServiceBookingPayment,
			getEmail: func(context.Context) (string, error) { return "", errors.New("password=hunter2") },
			want:     codes.Internal, message: "internal error", logged: "hunter2",
		},
		{
			name: "panic", caller: auth.ServiceBookingPayment,
			getEmail: func(context.Context) (string, error) { panic("boom") },
			want:     codes.Internal, message: "internal error", logged: "boom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			conn, logs := connect(t, tt.caller, tt.getEmail)

			resp, err := userv1.NewUserServiceClient(conn).GetEmail(t.Context(), &userv1.GetEmailRequest{UserId: uuid.NewString()})
			if status.Code(err) != tt.want || status.Convert(err).Message() != tt.message {
				t.Fatalf("got %v, want %s %q", err, tt.want, tt.message)
			}

			if tt.want == codes.OK && resp.GetEmail() != secretEmail {
				t.Errorf("email = %q", resp.GetEmail())
			}

			assertLogged(t, logs, tt.want, tt.logged)
		})
	}
}

// assertLogged checks the one line the call logged: its code, the cause or caller
// in it, and no message contents.
func assertLogged(t *testing.T, logs *observer.ObservedLogs, code codes.Code, contains string) {
	t.Helper()

	if logs.Len() != 1 {
		t.Fatalf("logged %d lines, want 1", logs.Len())
	}

	line, err := zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()).EncodeEntry(logs.All()[0].Entry, logs.All()[0].Context)
	if err != nil {
		t.Fatalf("EncodeEntry: %v", err)
	}

	if got := line.String(); !strings.Contains(got, `"grpc.code":"`+code.String()+`"`) || !strings.Contains(got, contains) {
		t.Errorf("logged %s, want code %s and %q", got, code, contains)
	}

	if strings.Contains(line.String(), secretEmail) {
		t.Error("the log holds the response")
	}
}

func TestCall_WithoutValidToken(t *testing.T) {
	t.Parallel()

	_, verifier := grpctest.Keys(t, auth.ServiceUser, auth.ServiceBookingPayment)
	stranger, _ := grpctest.Keys(t, auth.ServiceUser, auth.ServiceBookingPayment)

	srv := newServer(t, zap.NewNop(), verifier, email)
	address, _ := listen(t, srv)
	shutdown(t, srv)

	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	forged, err := stranger.Sign(auth.ServiceUser)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	for name, header := range map[string]string{"none": "", "forged": "Bearer " + forged, "other scheme": "Basic abc"} {
		ctx := t.Context()
		if header != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "authorization", header)
		}

		_, callErr := userv1.NewUserServiceClient(conn).GetEmail(ctx, &userv1.GetEmailRequest{UserId: ""})
		if status.Code(callErr) != codes.Unauthenticated {
			t.Errorf("%s: got %v, want Unauthenticated", name, callErr)
		}
	}

	health, err := grpc_health_v1.NewHealthClient(conn).Check(t.Context(), &grpc_health_v1.HealthCheckRequest{Service: ""})
	if err != nil || health.GetStatus() != grpc_health_v1.HealthCheckResponse_SERVING {
		t.Errorf("health check without a token: %v, %v", health, err)
	}
}

func TestCall_CarriesRequestID(t *testing.T) {
	t.Parallel()

	got := make(chan uuid.UUID, 1)
	conn, _ := connect(t, auth.ServiceBookingPayment, func(ctx context.Context) (string, error) {
		requestID, _ := logger.RequestIDFromCtx(ctx)
		got <- requestID

		return secretEmail, nil
	})

	want := uuid.New()

	_, err := userv1.NewUserServiceClient(conn).GetEmail(
		logger.WithRequestID(t.Context(), want), &userv1.GetEmailRequest{UserId: ""})
	if err != nil {
		t.Fatalf("GetEmail: %v", err)
	}

	if requestID := <-got; requestID != want {
		t.Errorf("request id = %s, want %s", requestID, want)
	}
}

func TestClient_RetriesOnlyUnavailable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		code codes.Code
		want int32
	}{
		{name: "unavailable", code: codes.Unavailable, want: 3},
		{name: "not found", code: codes.NotFound, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32

			conn, _ := connect(t, auth.ServiceBookingPayment, func(context.Context) (string, error) {
				calls.Add(1)

				return "", status.Error(tt.code, "no")
			})

			_, err := userv1.NewUserServiceClient(conn).GetEmail(t.Context(), &userv1.GetEmailRequest{UserId: ""})
			if status.Code(err) != tt.code || calls.Load() != tt.want {
				t.Errorf("got %v after %d calls, want %s after %d", err, calls.Load(), tt.code, tt.want)
			}

			if sharedgrpc.Unavailable(err) != (tt.code == codes.Unavailable) {
				t.Errorf("Unavailable(%v) is wrong", err)
			}
		})
	}
}

func TestClient_NoServer(t *testing.T) {
	t.Parallel()

	// A listener closed right away leaves an address nothing answers on.
	lis, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}

	address := lis.Addr().String()
	_ = lis.Close()

	signer, _ := grpctest.Keys(t, auth.ServiceUser, auth.ServiceBookingPayment)

	conn, err := sharedgrpc.NewClient(sharedgrpc.ClientConfig{Address: address, Timeout: time.Second}, auth.ServiceUser, signer)
	if err != nil {
		t.Fatalf("NewClient must not need the server: %v", err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	if _, err := userv1.NewUserServiceClient(conn).GetEmail(t.Context(), &userv1.GetEmailRequest{UserId: ""}); !sharedgrpc.Unavailable(err) {
		t.Errorf("got %v, want an unavailable error", err)
	}
}

// untilCancelled is a GetEmail that runs until its call is cancelled.
func untilCancelled(started chan<- struct{}) func(ctx context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		close(started)
		<-ctx.Done()

		return "", ctx.Err()
	}
}

func TestClient_Timeout(t *testing.T) {
	t.Parallel()

	signer, verifier := grpctest.Keys(t, auth.ServiceUser, auth.ServiceBookingPayment)

	srv := newServer(t, zap.NewNop(), verifier, untilCancelled(make(chan struct{})))
	address, _ := listen(t, srv)
	shutdown(t, srv)

	conn, err := sharedgrpc.NewClient(
		sharedgrpc.ClientConfig{Address: address, Timeout: 100 * time.Millisecond}, auth.ServiceUser, signer)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	start := time.Now()

	_, err = userv1.NewUserServiceClient(conn).GetEmail(t.Context(), &userv1.GetEmailRequest{UserId: ""})
	if status.Code(err) != codes.DeadlineExceeded || time.Since(start) > 2*time.Second {
		t.Errorf("got %v after %s, want DeadlineExceeded after 100ms", err, time.Since(start))
	}
}

func TestShutdown_CancelsCallsWhenTimeRunsOut(t *testing.T) {
	t.Parallel()

	signer, verifier := grpctest.Keys(t, auth.ServiceUser, auth.ServiceBookingPayment)
	started := make(chan struct{})

	srv := newServer(t, zap.NewNop(), verifier, untilCancelled(started))
	address, served := listen(t, srv)

	conn, err := sharedgrpc.NewClient(sharedgrpc.ClientConfig{Address: address, Timeout: time.Minute}, auth.ServiceUser, signer)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	called := make(chan error, 1)

	go func() {
		_, callErr := userv1.NewUserServiceClient(conn).GetEmail(t.Context(), &userv1.GetEmailRequest{UserId: ""})
		called <- callErr
	}()

	<-started

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	if err := srv.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Shutdown = %v, want DeadlineExceeded", err)
	}

	if err := <-served; err != nil {
		t.Errorf("Serve = %v, want nil after Shutdown", err)
	}

	if err := <-called; err == nil {
		t.Error("the running call must fail")
	}
}

// The health service sets no allowed_callers and has a streaming method, so it
// stands in for a contract that forgot its access rule.
func TestNewServer_NeedsAllowedCallers(t *testing.T) {
	t.Parallel()

	_, verifier := grpctest.Keys(t, auth.ServiceUser, auth.ServiceBookingPayment)

	_, err := sharedgrpc.NewServer(serverConfig(), zap.NewNop(), verifier, mapErr,
		&grpc_health_v1.Health_ServiceDesc, grpc_health_v1.UnimplementedHealthServer{})
	if err == nil || !strings.Contains(err.Error(), "allowed_callers") {
		t.Errorf("got %v, want an error about allowed_callers", err)
	}
}
