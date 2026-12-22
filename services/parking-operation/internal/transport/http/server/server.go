// Package server puts the generated parking-operation API on the shared Echo server.
package server

import (
	"fmt"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"

	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/oapi"
)

// New returns the Echo instance serving every operation of api/openapi.yaml
// through h, with auth and request validation taken from the spec, the spec itself
// at httpserver.SpecPath, and the health endpoints; checks say when it is ready.
func New(
	cfg httpserver.Config, l *zap.Logger, verifier *auth.Verifier, h oapi.StrictServerInterface, checks ...httpserver.Check,
) (*echo.Echo, error) {
	spec, err := oapi.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load embedded spec: %w", err)
	}

	middlewares, err := httpserver.OperationMiddlewares(spec, verifier)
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
