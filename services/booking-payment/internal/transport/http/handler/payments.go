package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/oapi"
)

// CreatePayment implements POST /v1/payments: 201 for a new payment, 200 for
// the unfinished one that already exists for the booking.
func (h *Handler) CreatePayment(
	ctx context.Context, request oapi.CreatePaymentRequestObject,
) (oapi.CreatePaymentResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	checkout, created, err := h.payments.CreatePayment(ctx, userID, request.Body.BookingId)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	if created {
		return oapi.CreatePayment201JSONResponse(toCheckout(checkout)), nil
	}

	return oapi.CreatePayment200JSONResponse(toCheckout(checkout)), nil
}

// GetPayment implements GET /v1/payments/{payment_id}.
func (h *Handler) GetPayment(
	ctx context.Context, request oapi.GetPaymentRequestObject,
) (oapi.GetPaymentResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	record, err := h.payments.GetPayment(ctx, request.PaymentId, c)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.GetPayment200JSONResponse(toPayment(record)), nil
}
