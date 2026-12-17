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

func (p *Payment) ScanDest() []any {
	return []any{
		&p.ID,
		&p.UserID,
		&p.SpotID,
		&p.BookingID,
		&p.Status,
		&p.StripePaymentIntentID,
		&p.PriceCents,
		&p.CreatedAt,
	}
}

type StripeEvent struct {
	StripeEventID string
	EventType     string
	ProcessedAt   time.Time
}

func (e *StripeEvent) ScanDest() []any {
	return []any{&e.StripeEventID, &e.EventType, &e.ProcessedAt}
}
