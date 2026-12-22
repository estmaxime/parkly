// Package handler implements the booking-payment API, the generated
// oapi.StrictServerInterface, plus the hand-written Stripe webhook, on top of
// the service layer.
package handler

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/oapi"
)

// BookingService books listings and runs the bookings' lifecycle.
type BookingService interface {
	CreateBooking(ctx context.Context, userID, parkingID uuid.UUID, startTime, endTime time.Time) (*dto.BookingInfo, error)
	GetBooking(ctx context.Context, bookingID uuid.UUID, caller dto.Caller) (*dto.BookingInfo, error)
	ListMyBookings(ctx context.Context, userID uuid.UUID, page dto.Page) ([]*dto.BookingInfo, error)
	ListParkingBookings(ctx context.Context, parkingID uuid.UUID, caller dto.Caller, page dto.Page) ([]*dto.BookingInfo, error)
	ListAllBookings(ctx context.Context, filter dto.BookingFilter, page dto.Page) ([]*dto.BookingInfo, error)
	DeleteBooking(ctx context.Context, bookingID uuid.UUID, caller dto.Caller) error
	ChangeBookingStatus(
		ctx context.Context, bookingID uuid.UUID, action service.BookingAction, caller dto.Caller,
	) (*dto.BookingInfo, error)
}

// PaymentService takes payments for bookings and applies Stripe's events.
type PaymentService interface {
	// CreatePayment returns created false for a payment that already existed.
	CreatePayment(ctx context.Context, userID, bookingID uuid.UUID) (*dto.PaymentCheckout, bool, error)
	GetPayment(ctx context.Context, paymentID uuid.UUID, caller dto.Caller) (*dto.Payment, error)
	HandleWebhookEvent(ctx context.Context, payload []byte, signature string) error
}

// Handler serves every operation of api/openapi.yaml.
type Handler struct {
	bookings BookingService
	payments PaymentService
}

var _ oapi.StrictServerInterface = (*Handler)(nil)

// New returns a Handler backed by bookings and payments.
func New(bookings BookingService, payments PaymentService) *Handler {
	return &Handler{bookings: bookings, payments: payments}
}
