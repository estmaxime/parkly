package service

import (
	"context"
	"errors"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/payment"
	repoerrs "github.com/estmaxime/parkly/services/booking-payment/internal/repository/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
)

// HandleWebhookEvent applies a Stripe event, given its raw payload and its
// Stripe-Signature header. A payload whose signature doesn't verify is
// ErrorValidationFailed. Each event is applied at most once: an event already
// in processed_stripe_events is skipped, and an event is recorded there only
// after it was applied, so a failure leaves it for Stripe to send again.
func (s *PaymentService) HandleWebhookEvent(ctx context.Context, payload []byte, signature string) error {
	event, err := s.gateway.ParseWebhookEvent(payload, signature)
	if err != nil {
		return errs.NewAppError("the webhook signature or payload is invalid", errs.ErrorValidationFailed, err)
	}

	seen, err := s.payments.GetEvent(ctx, event.ID)
	if err != nil {
		return errs.ErrInternal("failed to check whether the event was applied", err)
	}

	if seen {
		return nil
	}

	err = s.applyWebhookEvent(ctx, event)
	if err != nil {
		return err
	}

	if err = s.payments.AddEvent(ctx, event.Type, event.ID); err != nil {
		return errs.ErrInternal("failed to record webhook event", err)
	}

	return nil
}

// applyWebhookEvent moves the event's payment to the status the event reports.
// Events about unknown PaymentIntents and other event types change nothing.
func (s *PaymentService) applyWebhookEvent(ctx context.Context, event *payment.WebhookEvent) error {
	status, ok := webhookPaymentStatus(event.Type)
	if !ok || event.IntentID == "" {
		return nil
	}

	record, err := s.payments.GetByStripePaymentIntentID(ctx, event.IntentID)
	if errors.Is(err, repoerrs.ErrPaymentNotFound) {
		return nil
	}

	if err != nil {
		return errs.ErrInternal("failed to retrieve payment by intent id", err)
	}

	// Stripe doesn't guarantee the order of events: a payment that is paid or
	// refunded, or a cancelled PaymentIntent, is never changed by a late event.
	// The update below checks this again, because another event for the same
	// payment can be applied at the same time.
	if record.Status != entity.PaymentStatusPending && record.Status != entity.PaymentStatusFailed {
		return nil
	}

	if record.Status == status {
		return nil
	}

	if err = s.settle(ctx, record, status); err != nil {
		return errs.ErrInternal("failed to update payment status", err)
	}

	return nil
}

// settle changes the status of a payment that is still pending or failed. If that
// makes its booking paid, the booking is published in the same transaction, so two
// events at once publish it once.
func (s *PaymentService) settle(ctx context.Context, record *dto.Payment, status entity.PaymentStatus) error {
	var changed bool

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error

		changed, err = s.payments.ChangeUnsettledStatus(ctx, record.ID, status)
		if err != nil || !changed || status != entity.PaymentStatusPaid || record.BookingID == nil {
			return err
		}

		return s.publishRequested(ctx, entity.BookingID(*record.BookingID))
	})
	if err != nil {
		return err //nolint:wrapcheck // the caller wraps it
	}

	if changed {
		s.counter.count(ctx, status)
	}

	return nil
}

// publishRequested publishes that a booking is paid and waits for the listing's
// owner. A booking that is confirmed already, called off or deleted doesn't wait;
// RefundJob refunds the called-off one.
func (s *PaymentService) publishRequested(ctx context.Context, bookingID entity.BookingID) error {
	booking, err := s.bookings.GetByID(ctx, bookingID)
	if errors.Is(err, repoerrs.ErrBookingNotFound) {
		return nil
	}

	if err != nil {
		return err //nolint:wrapcheck // the caller wraps it
	}

	if booking.Status != entity.BookingStatusPending {
		return nil
	}

	return s.events.BookingRequested(ctx, booking, cancelBefore(booking)) //nolint:wrapcheck // the caller wraps it
}

// webhookPaymentStatus maps the PaymentIntent events this service handles to a payment status.
func webhookPaymentStatus(eventType string) (entity.PaymentStatus, bool) {
	switch eventType {
	case payment.EventPaymentIntentSucceeded:
		return entity.PaymentStatusPaid, true
	case payment.EventPaymentIntentPaymentFailed:
		return entity.PaymentStatusFailed, true
	case payment.EventPaymentIntentCanceled:
		return entity.PaymentStatusCancelled, true
	default:
		return "", false
	}
}
