package grpc

import (
	"context"
	"fmt"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/grpc/interceptors"
)

// serviceConfig spreads calls over every address DNS returns, bounds each call,
// and tries it up to three times while the server is unavailable. Retrying is safe
// because every RPC in services/protos only reads (NO_SIDE_EFFECTS); one that
// writes needs a policy of its own.
const serviceConfig = `{
	"loadBalancingConfig": [{"round_robin": {}}],
	"methodConfig": [{
		"name": [{}],
		"timeout": "%.3fs",
		"retryPolicy": {
			"maxAttempts": 3,
			"initialBackoff": "0.05s",
			"maxBackoff": "0.5s",
			"backoffMultiplier": 2,
			"retryableStatusCodes": ["UNAVAILABLE"]
		}
	}]
}`

// NewClient returns a connection to the service target for its generated client.
// Every call carries a token of signer, the request ID and the trace. It doesn't connect yet,
// so a service starts whether or not the ones it calls are up. The caller closes it.
//
// Traffic isn't encrypted: tokens are only as private as the cluster's network.
func NewClient(
	cfg ClientConfig, target auth.Service, signer *auth.ServiceSigner, opts ...grpc.DialOption,
) (*grpc.ClientConn, error) {
	opts = append([]grpc.DialOption{
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithPerRPCCredentials(serviceToken{signer: signer, target: target}),
		grpc.WithDefaultServiceConfig(fmt.Sprintf(serviceConfig, cfg.Timeout.Seconds())),
		grpc.WithChainUnaryInterceptor(interceptors.ForwardRequestID()),
	}, opts...)

	conn, err := grpc.NewClient(cfg.Address, opts...)
	if err != nil {
		return nil, fmt.Errorf("create grpc client of %s: %w", target, err)
	}

	return conn, nil
}

// Unavailable reports whether a call failed because the other service couldn't
// answer in time, so trying again later may work. Any other failure is a bug or a
// wrong setup, such as a missing key.
func Unavailable(err error) bool {
	switch status.Code(err) {
	case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted, codes.Canceled:
		return true
	default:
		return false
	}
}

// serviceToken signs a token for each call.
type serviceToken struct {
	signer *auth.ServiceSigner
	target auth.Service
}

// GetRequestMetadata returns the call's authorization metadata.
func (t serviceToken) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	token, err := t.signer.Sign(t.target)
	if err != nil {
		return nil, fmt.Errorf("sign call to %s: %w", t.target, err)
	}

	return map[string]string{"authorization": "Bearer " + token}, nil
}

// RequireTransportSecurity is false: calls inside the cluster aren't encrypted.
func (serviceToken) RequireTransportSecurity() bool {
	return false
}
