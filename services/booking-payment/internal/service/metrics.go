package service

import (
	"context"

	"go.opentelemetry.io/otel/attribute"

	"github.com/estmaxime/parkly/services/shared/observability"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
)

// bookingCounter counts the bookings that got a status, each time one does. A cancel whose
// refund failed and was undone isn't counted.
type bookingCounter struct{ observability.Counter }

func newBookingCounter() bookingCounter {
	return bookingCounter{observability.NewCounter("parkly.bookings", "Number of bookings that got a status, by status.")}
}

func (c bookingCounter) count(ctx context.Context, n int, status entity.BookingStatus) {
	c.AddN(ctx, n, attribute.String("status", string(status)))
}

// paymentCounter counts the payments that got a status, each time one does. A refund is
// counted by refundCounter.
type paymentCounter struct{ observability.Counter }

func newPaymentCounter() paymentCounter {
	return paymentCounter{observability.NewCounter("parkly.payments", "Number of payments that got a status, by status.")}
}

func (c paymentCounter) count(ctx context.Context, status entity.PaymentStatus) {
	c.Add(ctx, attribute.String("status", string(status)))
}

// refundCounter counts the tries to give money back. A refund that fails is tried again by
// RefundJob, so one booking can count several times.
type refundCounter struct{ observability.Counter }

func newRefundCounter() refundCounter {
	return refundCounter{observability.NewCounter("parkly.refunds", "Number of refunds asked of the provider, by result.")}
}

func (c refundCounter) count(ctx context.Context, err error) {
	result := "refunded"
	if err != nil {
		result = "failed"
	}

	c.Add(ctx, attribute.String("result", result))
}
