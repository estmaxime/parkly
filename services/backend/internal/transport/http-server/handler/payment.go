package handler

import (
	"context"
	"io"
	"net/http"

	appdto "github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/request"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/response"
	"github.com/estmaxime/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type PaymentService interface {
	CreatePayment(ctx context.Context, userID, bookingID uuid.UUID, currency string) (*appdto.CreatePaymentResponse, error)
	GetPayment(ctx context.Context, paymentID, callerID uuid.UUID, callerRole string) (*appdto.Payment, error)
	HandleWebhookEvent(ctx context.Context, payload []byte, signature string) error
}

type PaymentHandler struct {
	service PaymentService
	l       *zap.Logger
}

func NewPaymentHandler(service PaymentService, l *zap.Logger) *PaymentHandler {
	return &PaymentHandler{service: service, l: l}
}

// CreatePayment starts the Stripe payment of a booking. Only the driver who made the booking can pay for it. The
// amount is the booking's total price and the currency is EUR: amount_cents and parking_id in the request are
// ignored, and any other currency is rejected with 400. A cancelled or rejected booking cannot be paid.
func (h *PaymentHandler) CreatePayment(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreatePayment")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	var req request.CreatePayment
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}

	bookingID, err := uuid.Parse(req.BookingID)
	if err != nil {
		return badRequest(c, logging, err, "invalid booking_id")
	}

	result, err := h.service.CreatePayment(c.Request().Context(), userID, bookingID, req.Currency)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("payment created", zap.String("payment_id", result.PaymentID.String()), zap.String("user_id", userID.String()))
	return c.JSON(http.StatusCreated, response.NewOkResponse("payment created", response.CreatePaymentResponse{
		PaymentID:    result.PaymentID.String(),
		IntentID:     result.IntentID,
		ClientSecret: result.ClientSecret,
		EphemeralKey: result.EphemeralKey,
		CustomerID:   result.CustomerID,
	}))
}

// GetPayment returns a payment by ID. Only the user who made the payment or an admin can read it.
func (h *PaymentHandler) GetPayment(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetPayment")

	callerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	callerRole, _ := utils.GetUserRole(c.Request().Context())

	var req request.GetPayment
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid payment id")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	paymentID, _ := uuid.Parse(req.ID)

	payment, err := h.service.GetPayment(c.Request().Context(), paymentID, callerID, callerRole)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("payment fetched", zap.String("payment_id", paymentID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("payment fetched", response.PaymentFromDTO(payment)))
}

func (h *PaymentHandler) HandleWebhook(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "HandleWebhook")
	logging.Debug("handling webhook event from Stripe")

	payload, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return badRequest(c, logging, err, "failed to read request body")
	}

	sig := c.Request().Header.Get("Stripe-Signature")
	if sig == "" {
		logging.Warn("missing Stripe-Signature header")
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse(nil, "missing Stripe-Signature header"))
	}

	if err = h.service.HandleWebhookEvent(c.Request().Context(), payload, sig); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("webhook event processed")
	return c.JSON(http.StatusOK, nil)
}
