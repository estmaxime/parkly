package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
)

// Transactor runs fn in one database transaction, which every repository and the event
// publisher use when they get the context fn gets. *postgres.DB is the implementation.
// Never call Stripe, another service or Redis inside fn.
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// EventPublisher tells the other services what happened. It must run inside a Transactor's
// transaction, so an event goes out exactly when its change is stored.
type EventPublisher interface {
	// BookingRequested is a paid booking that waits for the owner. The driver can cancel it until cancelBefore.
	BookingRequested(ctx context.Context, booking *aggregate.Booking, cancelBefore time.Time) error
	BookingConfirmed(ctx context.Context, booking *aggregate.Booking, cancelBefore time.Time) error
	// BookingCalledOff is a cancelled or rejected booking, whichever its status says. refund is what
	// was paid back, nil for nothing.
	BookingCalledOff(ctx context.Context, booking *aggregate.Booking, refund *entity.Money) error
	BookingEnded(ctx context.Context, booking *aggregate.Booking) error
	BookingCountChanged(ctx context.Context, parkingID uuid.UUID, total int) error
}
