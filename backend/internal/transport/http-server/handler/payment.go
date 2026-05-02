package handler

//go:generate go run go.uber.org/mock/mockgen -source=payment.go -destination=mocks/payment.go -package=mocks

import (
	"context"
	"io"
	"net/http"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type PaymentService interface {
	CreatePayment(ctx context.Context, userID uuid.UUID, parkingID *uuid.UUID, amountCents int64, currency string) (*appdto.CreatePaymentResponse, error)
	GetPayment(ctx context.Context, paymentID uuid.UUID) (*appdto.Payment, error)
	HandleWebhookEvent(ctx context.Context, payload []byte, signature string) error
}

type PaymentHandler struct {
	service PaymentService
	l       *zap.Logger
}

func NewPaymentHandler(service PaymentService, l *zap.Logger) *PaymentHandler {
	return &PaymentHandler{service: service, l: l}
}

// CreatePayment godoc
//
//	@Summary		Create payment
//	@Description	Creates a payment intent and returns client-facing payment details.
//	@Tags			Payments
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			request	body		request.CreatePayment	true	"Create payment payload"
//	@Success		201		{object}	response.Response		"Payment created"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		404		{object}	response.APIErrorResponse	"User or parking not found"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/payments [post]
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

	var parkingID *uuid.UUID
	if req.ParkingID != "" {
		id, err := uuid.Parse(req.ParkingID)
		if err != nil {
			return badRequest(c, logging, err, "invalid parking_id")
		}
		parkingID = &id
	}

	result, err := h.service.CreatePayment(c.Request().Context(), userID, parkingID, req.AmountCents, req.Currency)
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

// GetPayment godoc
//
//	@Summary		Get payment
//	@Description	Returns payment details by payment ID.
//	@Tags			Payments
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string					true	"Payment ID (UUID)"
//	@Success		200	{object}	response.Response		"Payment fetched"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404	{object}	response.APIErrorResponse	"Payment not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/payments/{id} [get]
func (h *PaymentHandler) GetPayment(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetPayment")

	var req request.GetPayment
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid payment id")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	paymentID, _ := uuid.Parse(req.ID)

	payment, err := h.service.GetPayment(c.Request().Context(), paymentID)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("payment fetched", zap.String("payment_id", paymentID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("payment fetched", response.PaymentFromDTO(payment)))
}

// HandleWebhook godoc
//
//	@Summary		Handle Stripe webhook
//	@Description	Processes incoming Stripe webhook events.
//	@Tags			Payments
//	@Accept			json
//	@Produce		json
//	@Param			Stripe-Signature	header		string	true	"Stripe webhook signature"
//	@Success		200					{string}	string	"Webhook processed"
//	@Failure		400					{object}	response.APIErrorResponse	"Bad request"
//	@Failure		500					{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/webhooks/stripe [post]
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
