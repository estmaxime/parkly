package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
)

// Payment is one attempt to pay for a booking, a row of parking_sessions.
type Payment struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	ParkingID             *uuid.UUID
	BookingID             *uuid.UUID
	Status                entity.PaymentStatus
	StripePaymentIntentID *string
	Amount                entity.Money
	CreatedAt             time.Time
}

// PaymentCheckout is what the app's Stripe PaymentSheet needs to pay a booking.
type PaymentCheckout struct {
	PaymentID    uuid.UUID
	IntentID     string
	ClientSecret string
	EphemeralKey string
	CustomerID   string
	Amount       entity.Money
}
