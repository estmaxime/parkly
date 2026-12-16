package dto

import (
	"time"

	"github.com/google/uuid"
)

type Payment struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	SpotID                *uuid.UUID
	BookingID             *uuid.UUID
	Status                string
	StripePaymentIntentID *string
	PriceCents            int64
	CreatedAt             time.Time
}

type StripeEvent struct {
	StripeEventID string
	EventType     string
	ProcessedAt   time.Time
}

type CreatePaymentResponse struct {
	PaymentID    uuid.UUID
	IntentID     string
	ClientSecret string
	EphemeralKey string
	CustomerID   string
}
