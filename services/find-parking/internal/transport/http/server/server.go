// Package server puts the generated find-parking API on the shared Echo server.
package server

import (
	"errors"
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/httpserver"

	"github.com/estmaxime/parkly/services/find-parking/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/find-parking/internal/transport/http/oapi"
)

// errTokenOperation is a spec operation that takes an access token. Search is
// public, so this service has no token verifier (and no auth config).
var errTokenOperation = errors.New("operation takes an access token, but find-parking has no token verifier")

// New returns the Echo instance serving every operation of api/openapi.yaml
// through h, with request validation taken from the spec. Every operation must
// be public (security: []): New fails otherwise, since it has no verifier to
// check tokens with. The spec itself, at httpserver.SpecPath, and the health endpoints
// are there too; checks say when it is ready.
func New(
	cfg httpserver.Config, l *zap.Logger, h oapi.StrictServerInterface, checks ...httpserver.Check,
) (*echo.Echo, error) {
	spec, err := oapi.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load embedded spec: %w", err)
	}

	err = requirePublic(spec)
	if err != nil {
		return nil, err
	}

	// No operation asks for a token, so the verifier is never used.
	middlewares, err := httpserver.OperationMiddlewares(spec, nil)
	if err != nil {
		return nil, fmt.Errorf("derive operation middlewares: %w", err)
	}

	e := httpserver.New(cfg, l, handler.MapError)
	httpserver.RegisterHealth(e, l, checks...)

	err = httpserver.RegisterSpec(e, spec)
	if err != nil {
		return nil, fmt.Errorf("serve spec: %w", err)
	}

	oapi.RegisterHandlersWithOptions(e, oapi.NewStrictHandler(h, nil), oapi.RegisterHandlersOptions{
		BaseURL:              "",
		OperationMiddlewares: middlewares,
	})

	return e, nil
}

// requirePublic fails when an operation of spec takes an access token. Adding
// one means giving this service auth config and a verifier, as notification has.
func requirePublic(spec *openapi3.T) error {
	ops, err := httpserver.Operations(spec)
	if err != nil {
		return fmt.Errorf("read operations: %w", err)
	}

	for _, op := range ops {
		if op.Access != httpserver.AccessPublic {
			return fmt.Errorf("%w: %s", errTokenOperation, op.ID)
		}
	}

	return nil
}
