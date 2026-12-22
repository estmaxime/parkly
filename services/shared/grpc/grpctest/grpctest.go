// Package grpctest connects a test to a gRPC server in memory, through the real
// client, tokens and interceptors.
package grpctest

import (
	"context"
	"crypto/ed25519"
	"net"
	"testing"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"

	"github.com/estmaxime/parkly/services/shared/auth"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"
)

const (
	bufferSize  = 1 << 20
	callTimeout = 5 * time.Second
)

// Keys returns a signer for caller, and a verifier with which the service self
// accepts it.
func Keys(t *testing.T, self, caller auth.Service) (*auth.ServiceSigner, *auth.ServiceVerifier) {
	t.Helper()

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("generate service key: %v", err)
	}

	keyID := string(caller) + "/test"

	signer, err := auth.NewServiceSigner(keyID, priv)
	if err != nil {
		t.Fatalf("NewServiceSigner: %v", err)
	}

	verifier, err := auth.NewServiceVerifier(self, map[string]ed25519.PublicKey{keyID: pub})
	if err != nil {
		t.Fatalf("NewServiceVerifier: %v", err)
	}

	return signer, verifier
}

// Connect serves srv in memory until the test ends and returns a connection to it
// that calls self with signer's tokens.
func Connect(t *testing.T, srv *sharedgrpc.Server, self auth.Service, signer *auth.ServiceSigner) *grpc.ClientConn {
	t.Helper()

	lis := bufconn.Listen(bufferSize)
	served := make(chan error, 1)

	go func() { served <- srv.Serve(lis) }()

	conn, err := sharedgrpc.NewClient(
		sharedgrpc.ClientConfig{Address: "passthrough:///" + string(self), Timeout: callTimeout}, self, signer,
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	t.Cleanup(func() {
		_ = conn.Close()

		// t.Context() is already cancelled here.
		if err := srv.Shutdown(context.Background()); err != nil {
			t.Errorf("Shutdown: %v", err)
		}

		if err := <-served; err != nil {
			t.Errorf("Serve: %v", err)
		}
	})

	return conn
}

// Fake serves impl, a fake of the service self, to a test of a client: the
// connection calls it as caller. Return status errors from impl to test failures.
func Fake(t *testing.T, self, caller auth.Service, desc *grpc.ServiceDesc, impl any) *grpc.ClientConn {
	t.Helper()

	signer, verifier := Keys(t, self, caller)

	srv, err := sharedgrpc.NewServer(
		sharedgrpc.ServerConfig{Host: "127.0.0.1", Port: "0"}, zap.NewNop(), verifier, nil, desc, impl)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	return Connect(t, srv, self, signer)
}
