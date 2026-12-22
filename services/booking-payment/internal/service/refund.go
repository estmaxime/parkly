package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/payment"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
)

// legacyPaymentMatchWindow is how long after a booking was made a payment
// without a booking link (one the monolith stored before payments had
// booking_id) still counts as that booking's.
const legacyPaymentMatchWindow = 30 * time.Minute

var (
	errNoGateway       = errors.New("nil payment gateway")
	errNoPaymentIntent = errors.New("paid payment has no stripe payment intent")
	errNotVerified     = errors.New("paid payment did not verify with the provider")
	errAmountMismatch  = errors.New("paid payment amount does not match the booking")
	errManyCandidates  = errors.New("more than one paid payment for the booking")
	errPaymentMismatch = errors.New("the intent's payment was stored for another request")
	errNoCandidate     = errors.New("no paid payment matches the booking")
)

type refundCandidate struct {
	hasBookingLink       bool
	hasBookingIDMetadata bool
	payment              *dto.Payment
}

type paymentIntentBookingMetadataMatch struct {
	hasBookingIDMetadata bool
	matches              bool
}

// RefundBookingPayment refunds the paid payment of a booking that is called off,
// unless it is refunded already, and reports whether there is such a payment. A
// booking that wasn't paid needs nothing. Each paid payment is checked with the
// provider before it is refunded. More than one candidate, or a paid payment of
// the booking that can't be matched to it, is an internal error rather than a guess.
func (s *PaymentService) RefundBookingPayment(ctx context.Context, booking *aggregate.Booking) (bool, error) {
	if booking == nil {
		return false, errs.ErrValidationFailed("booking is required")
	}

	if booking.Price.AmountCents <= 0 {
		return false, errs.ErrValidationFailed("booking payment amount must be positive")
	}

	selected, found, err := s.findRefundCandidate(ctx, booking)
	if err != nil || !found {
		return false, err
	}

	paid := selected.payment
	if paid.Status == entity.PaymentStatusRefunded {
		return true, nil
	}

	if paid.StripePaymentIntentID == nil || *paid.StripePaymentIntentID == "" {
		return true, errs.ErrInternal("paid payment is missing stripe payment intent",
			fmt.Errorf("payment %s: %w", paid.ID, errNoPaymentIntent))
	}

	if s.gateway == nil {
		return true, errs.ErrInternal("payment gateway is not configured", errNoGateway)
	}

	_, err = s.gateway.RefundPaymentIntent(ctx, *paid.StripePaymentIntentID, booking.Price.AmountCents,
		"booking-refund-"+booking.ID.String()+"-"+paid.ID.String())
	s.refunds.count(ctx, err)

	if err != nil {
		return true, errs.ErrInternal("failed to refund payment", err)
	}

	return true, s.setStatus(ctx, paid.ID, entity.PaymentStatusRefunded)
}

// findRefundCandidate looks for the booking's payment among the payments linked
// to it, then among the driver's payments (legacy payments have no booking link).
func (s *PaymentService) findRefundCandidate(ctx context.Context, booking *aggregate.Booking) (refundCandidate, bool, error) {
	bookingPayments, err := s.payments.GetByBookingID(ctx, booking.ID.UUID())
	if err != nil {
		return refundCandidate{}, false, errs.ErrInternal("failed to list the booking's payments", err)
	}

	selected, found, err := s.selectFrom(ctx, bookingPayments, booking)
	if err != nil || found {
		return selected, found, err
	}

	userPayments, err := s.payments.GetByUserID(ctx, booking.UserID.UUID())
	if err != nil {
		return refundCandidate{}, false, errs.ErrInternal("failed to list the user's payments", err)
	}

	selected, found, err = s.selectFrom(ctx, userPayments, booking)
	if err == nil && !found && slices.ContainsFunc(bookingPayments, isPaid) {
		return refundCandidate{}, false, errs.ErrInternal("failed to find the payment to refund", errNoCandidate)
	}

	return selected, found, err
}

func isPaid(p *dto.Payment) bool { return p.Status == entity.PaymentStatusPaid }

func (s *PaymentService) selectFrom(
	ctx context.Context, payments []*dto.Payment, booking *aggregate.Booking,
) (refundCandidate, bool, error) {
	candidates := make([]refundCandidate, 0, len(payments))

	for _, p := range payments {
		candidate, match, err := s.verifiedRefundCandidate(ctx, p, booking)
		if err != nil {
			return refundCandidate{}, false, err
		}

		if match {
			candidates = append(candidates, candidate)
		}
	}

	return selectRefundCandidate(candidates, booking)
}

func (s *PaymentService) verifiedRefundCandidate(
	ctx context.Context, p *dto.Payment, booking *aggregate.Booking,
) (refundCandidate, bool, error) {
	if !paymentBelongsToBooking(p, booking) {
		return refundCandidate{}, false, nil
	}

	hasBookingLink := p.BookingID != nil && *p.BookingID == booking.ID.UUID()

	switch p.Status {
	case entity.PaymentStatusRefunded:
		return refundCandidate{hasBookingLink: hasBookingLink, hasBookingIDMetadata: false, payment: p}, true, nil
	case entity.PaymentStatusPending, entity.PaymentStatusPaid:
	default:
		return refundCandidate{}, false, nil
	}

	if p.StripePaymentIntentID == nil || *p.StripePaymentIntentID == "" {
		if p.Status == entity.PaymentStatusPaid {
			return refundCandidate{}, false, errs.ErrInternal("paid payment is missing stripe payment intent",
				fmt.Errorf("payment %s: %w", p.ID, errNoPaymentIntent))
		}

		return refundCandidate{}, false, nil
	}

	return s.intentRefundCandidate(ctx, p, booking, hasBookingLink)
}

// intentRefundCandidate checks a payment's PaymentIntent with the gateway: it
// must carry the booking's metadata and have succeeded for the booking's amount.
func (s *PaymentService) intentRefundCandidate(
	ctx context.Context, p *dto.Payment, booking *aggregate.Booking, hasBookingLink bool,
) (refundCandidate, bool, error) {
	if s.gateway == nil {
		return refundCandidate{}, false, errs.ErrInternal("payment gateway is not configured", errNoGateway)
	}

	intent, err := s.gateway.GetPaymentIntent(ctx, *p.StripePaymentIntentID)
	if err != nil {
		return refundCandidate{}, false, errs.ErrInternal("failed to verify payment intent", err)
	}

	metadataMatch := matchPaymentIntentBookingMetadata(intent, booking)
	if !metadataMatch.matches {
		return refundCandidate{}, false, nil
	}

	if verifyErr := verifyIntent(p, intent, booking.Price.AmountCents); verifyErr != nil {
		return refundCandidate{}, false, verifyErr
	}

	if intent.Status != payment.PaymentIntentStatusSucceeded {
		return refundCandidate{}, false, nil
	}

	return refundCandidate{
		hasBookingLink:       hasBookingLink,
		hasBookingIDMetadata: metadataMatch.hasBookingIDMetadata,
		payment:              p,
	}, true, nil
}

// verifyIntent checks that a paid payment really succeeded with the provider for the booking's amount.
func verifyIntent(p *dto.Payment, intent *payment.PaymentIntentDetails, amountCents int64) error {
	if intent.Status != payment.PaymentIntentStatusSucceeded {
		if p.Status == entity.PaymentStatusPaid {
			return errs.ErrInternal("paid payment did not verify with provider",
				fmt.Errorf("payment %s provider status is %q: %w", p.ID, intent.Status, errNotVerified))
		}

		return nil
	}

	if intent.AmountCents != amountCents || intent.AmountReceivedCents < amountCents {
		return errs.ErrInternal("paid payment amount did not match booking", fmt.Errorf(
			"payment %s intent amount=%d received=%d booking amount=%d: %w",
			p.ID, intent.AmountCents, intent.AmountReceivedCents, amountCents, errAmountMismatch))
	}

	return nil
}

func selectRefundCandidate(candidates []refundCandidate, booking *aggregate.Booking) (refundCandidate, bool, error) {
	var linked, withMetadata, legacy []refundCandidate

	for _, candidate := range candidates {
		switch {
		case candidate.hasBookingLink:
			linked = append(linked, candidate)
		case candidate.hasBookingIDMetadata:
			withMetadata = append(withMetadata, candidate)
		case paymentFallsInLegacyBookingWindow(candidate.payment, booking):
			legacy = append(legacy, candidate)
		}
	}

	if len(linked) > 0 {
		return uniqueRefundCandidate(linked, booking, "booking link")
	}

	if len(withMetadata) > 0 {
		return uniqueRefundCandidate(withMetadata, booking, "booking metadata")
	}

	if len(legacy) == 0 {
		return refundCandidate{}, false, nil
	}

	sort.SliceStable(legacy, func(i, j int) bool {
		left, right := legacy[i].payment, legacy[j].payment
		if left.CreatedAt.Equal(right.CreatedAt) {
			return left.ID.String() < right.ID.String()
		}

		return left.CreatedAt.Before(right.CreatedAt)
	})

	return legacy[0], true, nil
}

func uniqueRefundCandidate(
	candidates []refundCandidate, booking *aggregate.Booking, source string,
) (refundCandidate, bool, error) {
	active := make([]refundCandidate, 0, len(candidates))

	for _, candidate := range candidates {
		if candidate.payment.Status != entity.PaymentStatusRefunded {
			active = append(active, candidate)
		}
	}

	switch len(active) {
	case 0:
		return candidates[0], true, nil
	case 1:
		return active[0], true, nil
	default:
		return refundCandidate{}, false, errs.ErrInternal("unable to identify a unique paid payment for this booking",
			fmt.Errorf("found %d refund candidates by %s for booking %s: %w", len(active), source, booking.ID, errManyCandidates))
	}
}

func matchPaymentIntentBookingMetadata(
	intent *payment.PaymentIntentDetails, booking *aggregate.Booking,
) paymentIntentBookingMetadataMatch {
	if intent == nil || len(intent.Metadata) == 0 {
		return paymentIntentBookingMetadataMatch{hasBookingIDMetadata: false, matches: true}
	}

	if userID := intent.Metadata[paymentMetadataUserID]; userID != "" && userID != booking.UserID.String() {
		return paymentIntentBookingMetadataMatch{}
	}

	if spotID := intent.Metadata[paymentMetadataSpotID]; spotID != "" && spotID != booking.ParkingID.String() {
		return paymentIntentBookingMetadataMatch{}
	}

	bookingID := intent.Metadata[paymentMetadataBookingID]
	if bookingID == "" {
		return paymentIntentBookingMetadataMatch{hasBookingIDMetadata: false, matches: true}
	}

	return paymentIntentBookingMetadataMatch{hasBookingIDMetadata: true, matches: bookingID == booking.ID.String()}
}

func paymentFallsInLegacyBookingWindow(p *dto.Payment, booking *aggregate.Booking) bool {
	if p.CreatedAt.IsZero() || booking.CreatedAt.IsZero() {
		return true
	}

	earliest := booking.CreatedAt.Add(-time.Minute)
	latest := booking.CreatedAt.Add(legacyPaymentMatchWindow)

	return !p.CreatedAt.Before(earliest) && !p.CreatedAt.After(latest)
}

func paymentBelongsToBooking(p *dto.Payment, booking *aggregate.Booking) bool {
	switch {
	case p == nil || p.ParkingID == nil:
		return false
	case p.BookingID != nil && *p.BookingID != booking.ID.UUID():
		return false
	case p.UserID != booking.UserID.UUID(), *p.ParkingID != booking.ParkingID.UUID():
		return false
	default:
		return p.Amount == booking.Price
	}
}
