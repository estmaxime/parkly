package handler

import (
	"fmt"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"
)

// stripeSignatureHeader carries Stripe's signature of the raw request body.
const stripeSignatureHeader = "Stripe-Signature"

// HandleStripeWebhook implements POST /v1/webhooks/stripe. It is written by
// hand, not generated (see api/oapi-codegen.yaml), because the signature is
// checked against the raw request body, which the generated binder would decode.
func (h *Handler) HandleStripeWebhook(c echo.Context) error {
	payload, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return fmt.Errorf("read webhook body: %w", err)
	}

	err = h.payments.HandleWebhookEvent(c.Request().Context(), payload, c.Request().Header.Get(stripeSignatureHeader))
	if err != nil {
		return err //nolint:wrapcheck // the error handler maps service errors
	}

	return c.NoContent(http.StatusOK) //nolint:wrapcheck // echo's own response writer
}
