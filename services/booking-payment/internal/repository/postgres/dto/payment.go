package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	servicedto "github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
)

// Payment is a row of parking_sessions.
type Payment struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	ParkingID             *uuid.UUID
	BookingID             *uuid.UUID
	Status                string
	StripePaymentIntentID *string
	PriceCents            int64
	Currency              string
	CreatedAt             time.Time
}

// ScanDest returns the scan destinations in the order of the repository's payment columns.
func (p *Payment) ScanDest() []any {
	return []any{
		&p.ID, &p.UserID, &p.ParkingID, &p.BookingID, &p.Status,
		&p.StripePaymentIntentID, &p.PriceCents, &p.Currency, &p.CreatedAt,
	}
}

// ToService returns the payment the row holds.
func (p *Payment) ToService() *servicedto.Payment {
	return &servicedto.Payment{
		ID:                    p.ID,
		UserID:                p.UserID,
		ParkingID:             p.ParkingID,
		BookingID:             p.BookingID,
		Status:                entity.PaymentStatus(p.Status),
		StripePaymentIntentID: p.StripePaymentIntentID,
		Amount:                entity.Money{AmountCents: p.PriceCents, Currency: p.Currency},
		CreatedAt:             p.CreatedAt,
	}
}
