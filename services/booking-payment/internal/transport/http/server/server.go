// Package server puts the generated booking-payment API, and the hand-written
// Stripe webhook, on the shared Echo server.
package server

import (
	"fmt"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"

	"github.com/estmaxime/parkly/services/booking-payment/api"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/oapi"
)

// StripeWebhookPath is the path of the spec's handleStripeWebhook operation.
// oapi-codegen leaves that operation out of the generated code and of the
// embedded spec (exclude-operation-ids in api/oapi-codegen.yaml), so it gets
// no middlewares from the spec: it needs no token, and the Stripe-Signature
// check in the service rejects a request without a valid signature over the
// raw body, a missing header or a body that isn't an event included.
const StripeWebhookPath = "/v1/webhooks/stripe"

// Handler serves every generated operation, plus the Stripe webhook.
type Handler interface {
	oapi.StrictServerInterface

	HandleStripeWebhook(c echo.Context) error
}

// New returns the Echo instance serving every operation of api/openapi.yaml
// through h, with auth and request validation taken from the spec, and the
// Stripe webhook at StripeWebhookPath. The whole contract (api.Spec, since the
// embedded spec lacks the webhook), at httpserver.SpecPath, and the health endpoints
// are there too; checks say when it is ready.
func New(
	cfg httpserver.Config, l *zap.Logger, verifier *auth.Verifier, h Handler, checks ...httpserver.Check,
) (*echo.Echo, error) {
	spec, err := oapi.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load embedded spec: %w", err)
	}

	contract, err := api.Spec()
	if err != nil {
		return nil, fmt.Errorf("load contract: %w", err)
	}

	middlewares, err := httpserver.OperationMiddlewares(spec, verifier)
	if err != nil {
		return nil, fmt.Errorf("derive operation middlewares: %w", err)
	}

	e := httpserver.New(cfg, l, handler.MapError)
	httpserver.RegisterHealth(e, l, checks...)

	err = httpserver.RegisterSpec(e, contract)
	if err != nil {
		return nil, fmt.Errorf("serve spec: %w", err)
	}

	oapi.RegisterHandlersWithOptions(e, oapi.NewStrictHandler(h, nil), oapi.RegisterHandlersOptions{
		BaseURL:              "",
		OperationMiddlewares: middlewares,
	})

	e.POST(StripeWebhookPath, h.HandleStripeWebhook)

	return e, nil
}
