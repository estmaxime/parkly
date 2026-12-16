package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	pkgpayment "github.com/PureTeamLead/parkly/pkg/payment"
	stripepkg "github.com/PureTeamLead/parkly/pkg/payment/stripe"
	"github.com/google/uuid"
)

const (
	legacyPaymentMatchWindow = 30 * time.Minute
	paymentMetadataBookingID = "booking_id"
	paymentMetadataSpotID    = "spot_id"
	paymentMetadataUserID    = "user_id"
)

type UserPaymentRepository interface {
	GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error)
	UpdateStripeID(ctx context.Context, userID entity.UserID, customerID string) error
}

type PaymentRepository interface {
	CreatePayment(ctx context.Context, payment *appdto.Payment) error
	GetPaymentByID(ctx context.Context, id uuid.UUID) (*appdto.Payment, error)
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*appdto.Payment, error)
	GetByBookingID(ctx context.Context, bookingID uuid.UUID) ([]*appdto.Payment, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*appdto.Payment, error)
	GetByStripePaymentIntentID(ctx context.Context, intentID string) (*appdto.Payment, error)
	ChangeStatus(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) error
	AddEvent(ctx context.Context, eventType string, eventID string) error
	GetEvent(ctx context.Context, eventID string) (bool, error)
}

type PaymentService struct {
	gateway  pkgpayment.Service
	users    UserPaymentRepository
	payments PaymentRepository
}

type refundCandidate struct {
	hasBookingLink       bool
	hasBookingIDMetadata bool
	payment              *appdto.Payment
}

type paymentIntentBookingMetadataMatch struct {
	hasBookingIDMetadata bool
	matches              bool
}

func NewPaymentService(
	gateway pkgpayment.Service,
	users UserPaymentRepository,
	payments PaymentRepository,
) *PaymentService {
	return &PaymentService{
		gateway:  gateway,
		users:    users,
		payments: payments,
	}
}

func (s *PaymentService) CreatePayment(ctx context.Context, userID uuid.UUID, parkingID *uuid.UUID, bookingID *uuid.UUID, amountCents int64, currency string) (*appdto.CreatePaymentResponse, error) {
	const op = "PaymentService.CreatePayment"

	if amountCents <= 0 {
		return nil, errs.ErrValidationFailed("payment amount must be positive")
	}
	if currency == "" {
		return nil, errs.ErrValidationFailed("currency is required")
	}

	user, err := s.users.GetByID(ctx, entity.UserID(userID))
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	customerID := ""
	if user.StripeCustomerID != nil && *user.StripeCustomerID != "" {
		customerID = *user.StripeCustomerID
	} else {
		cid, createErr := s.gateway.CreateCustomer(ctx, user.Email, userID.String())
		if createErr != nil {
			return nil, errs.ErrInternal(fmt.Sprintf("%s: create stripe customer", op), createErr)
		}
		if saveErr := s.users.UpdateStripeID(ctx, entity.UserID(userID), cid); saveErr != nil {
			return nil, errs.ErrInternal(fmt.Sprintf("%s: save stripe customer id", op), saveErr)
		}
		customerID = cid
	}

	result, err := s.gateway.CreatePaymentIntent(ctx, customerID, amountCents, currency, createPaymentIntentOptions(userID, parkingID, bookingID))
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: create payment intent", op), err)
	}

	existing, err := s.payments.GetByStripePaymentIntentID(ctx, result.IntentID)
	if err == nil {
		if !paymentMatchesCreateRequest(existing, userID, parkingID, bookingID, amountCents) {
			return nil, errs.ErrInternal(
				fmt.Sprintf("%s: existing payment intent does not match request", op),
				fmt.Errorf("payment %s does not belong to user=%s parking=%v booking=%v amount=%d", existing.ID, userID, parkingID, bookingID, amountCents),
			)
		}

		return &appdto.CreatePaymentResponse{
			PaymentID:    existing.ID,
			IntentID:     result.IntentID,
			ClientSecret: result.ClientSecret,
			EphemeralKey: result.EphemeralKey,
			CustomerID:   result.CustomerID,
		}, nil
	}
	if !errors.Is(err, repoerrs.ErrPaymentNotFound) {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: find existing payment intent", op), err)
	}

	record := &appdto.Payment{
		ID:                    uuid.New(),
		UserID:                userID,
		SpotID:                parkingID,
		BookingID:             bookingID,
		Status:                string(entity.PaymentStatusPending),
		StripePaymentIntentID: &result.IntentID,
		PriceCents:            amountCents,
		CreatedAt:             time.Now(),
	}

	if err = s.payments.CreatePayment(ctx, record); err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: persist payment", op), err)
	}

	return &appdto.CreatePaymentResponse{
		PaymentID:    record.ID,
		IntentID:     result.IntentID,
		ClientSecret: result.ClientSecret,
		EphemeralKey: result.EphemeralKey,
		CustomerID:   result.CustomerID,
	}, nil
}

func (s *PaymentService) GetPayment(ctx context.Context, paymentID uuid.UUID) (*appdto.Payment, error) {
	record, err := s.payments.GetPaymentByID(ctx, paymentID)
	if err != nil {
		if errors.Is(err, repoerrs.ErrPaymentNotFound) {
			return nil, errs.ErrPaymentNotFound("payment not found")
		}
		return nil, errs.ErrInternal("failed to retrieve payment", err)
	}
	return record, nil
}

func (s *PaymentService) RefundBookingPayment(ctx context.Context, booking *aggregate.Booking) error {
	const op = "PaymentService.RefundBookingPayment"

	if booking == nil {
		return errs.ErrValidationFailed("booking is required")
	}

	amountCents := bookingTotalCents(booking)
	if amountCents <= 0 {
		return errs.ErrValidationFailed("booking payment amount must be positive")
	}

	bookingPayments, err := s.payments.GetByBookingID(ctx, booking.ID.UUID())
	if err != nil {
		return errs.ErrInternal(fmt.Sprintf("%s: list booking payments", op), err)
	}

	candidates, err := s.refundCandidatesFromPayments(ctx, bookingPayments, booking, amountCents)
	if err != nil {
		return err
	}

	selected, found, err := selectRefundCandidate(candidates, booking)
	if err != nil {
		return err
	}
	if !found {
		userPayments, listErr := s.payments.GetByUserID(ctx, booking.UserID.UUID())
		if listErr != nil {
			return errs.ErrInternal(fmt.Sprintf("%s: list user payments", op), listErr)
		}

		candidates, err = s.refundCandidatesFromPayments(ctx, userPayments, booking, amountCents)
		if err != nil {
			return err
		}
		selected, found, err = selectRefundCandidate(candidates, booking)
		if err != nil {
			return err
		}
		if !found {
			return nil
		}
	}

	payment := selected.payment
	if payment.Status == string(entity.PaymentStatusRefunded) {
		return nil
	}

	if payment.StripePaymentIntentID == nil || *payment.StripePaymentIntentID == "" {
		return errs.ErrInternal("paid payment is missing stripe payment intent", fmt.Errorf("payment %s has no stripe payment intent", payment.ID))
	}
	if s.gateway == nil {
		return errs.ErrInternal("payment gateway is not configured", fmt.Errorf("nil payment gateway"))
	}

	_, err = s.gateway.RefundPaymentIntent(
		ctx,
		*payment.StripePaymentIntentID,
		amountCents,
		"booking-refund-"+booking.ID.String()+"-"+payment.ID.String(),
	)
	if err != nil {
		return errs.ErrInternal("failed to refund payment", err)
	}

	if err = s.setStatus(ctx, payment.ID, entity.PaymentStatusRefunded); err != nil {
		return err
	}

	return nil
}

func (s *PaymentService) refundCandidatesFromPayments(ctx context.Context, payments []*appdto.Payment, booking *aggregate.Booking, amountCents int64) ([]refundCandidate, error) {
	candidates := make([]refundCandidate, 0, len(payments))
	for _, payment := range payments {
		candidate, match, err := s.verifiedRefundCandidate(ctx, payment, booking, amountCents)
		if err != nil {
			return nil, err
		}
		if match {
			candidates = append(candidates, candidate)
		}
	}
	return candidates, nil
}

func (s *PaymentService) verifiedRefundCandidate(ctx context.Context, payment *appdto.Payment, booking *aggregate.Booking, amountCents int64) (refundCandidate, bool, error) {
	if !paymentBelongsToBooking(payment, booking, amountCents) {
		return refundCandidate{}, false, nil
	}

	hasBookingLink := payment.BookingID != nil && *payment.BookingID == booking.ID.UUID()

	switch payment.Status {
	case string(entity.PaymentStatusRefunded):
		return refundCandidate{hasBookingLink: hasBookingLink, payment: payment}, true, nil
	case string(entity.PaymentStatusPending), string(entity.PaymentStatusPaid):
	default:
		return refundCandidate{}, false, nil
	}

	if payment.StripePaymentIntentID == nil || *payment.StripePaymentIntentID == "" {
		if payment.Status == string(entity.PaymentStatusPaid) {
			return refundCandidate{}, false, errs.ErrInternal("paid payment is missing stripe payment intent", fmt.Errorf("payment %s has no stripe payment intent", payment.ID))
		}
		return refundCandidate{}, false, nil
	}
	if s.gateway == nil {
		return refundCandidate{}, false, errs.ErrInternal("payment gateway is not configured", fmt.Errorf("nil payment gateway"))
	}

	intent, err := s.gateway.GetPaymentIntent(ctx, *payment.StripePaymentIntentID)
	if err != nil {
		return refundCandidate{}, false, errs.ErrInternal("failed to verify payment intent", err)
	}

	metadataMatch := matchPaymentIntentBookingMetadata(intent, booking)
	if !metadataMatch.matches {
		return refundCandidate{}, false, nil
	}

	if intent.Status != pkgpayment.PaymentIntentStatusSucceeded {
		if payment.Status == string(entity.PaymentStatusPaid) {
			return refundCandidate{}, false, errs.ErrInternal("paid payment did not verify with provider", fmt.Errorf("payment %s provider status is %q", payment.ID, intent.Status))
		}
		return refundCandidate{}, false, nil
	}
	if intent.AmountCents != amountCents || intent.AmountReceivedCents < amountCents {
		return refundCandidate{}, false, errs.ErrInternal(
			"paid payment amount did not match booking",
			fmt.Errorf("payment %s intent amount=%d received=%d booking amount=%d", payment.ID, intent.AmountCents, intent.AmountReceivedCents, amountCents),
		)
	}

	return refundCandidate{hasBookingLink: hasBookingLink, hasBookingIDMetadata: metadataMatch.hasBookingIDMetadata, payment: payment}, true, nil
}

func (s *PaymentService) HandleWebhookEvent(ctx context.Context, payload []byte, signature string) error {
	const op = "PaymentService.HandleWebhookEvent"

	event, err := s.gateway.ParseWebhookEvent(payload, signature)
	if err != nil {
		return errs.ErrValidationFailed(fmt.Sprintf("%s: invalid webhook signature", op))
	}

	seen, err := s.payments.GetEvent(ctx, event.ID)
	if err != nil {
		return errs.ErrInternal("failed to check event dedup", err)
	}
	if seen {
		return nil
	}

	if err = s.payments.AddEvent(ctx, event.Type, event.ID); err != nil {
		return errs.ErrInternal("failed to record webhook event", err)
	}

	if event.IntentID == "" {
		return nil
	}

	payment, err := s.payments.GetByStripePaymentIntentID(ctx, event.IntentID)
	if err != nil {
		if errors.Is(err, repoerrs.ErrPaymentNotFound) {
			return nil
		}
		return errs.ErrInternal("failed to retrieve payment by intent id", err)
	}

	switch event.Type {
	case stripepkg.EventPaymentIntentSucceeded:
		return s.setStatus(ctx, payment.ID, entity.PaymentStatusPaid)
	case stripepkg.EventPaymentIntentPaymentFailed:
		return s.setStatus(ctx, payment.ID, entity.PaymentStatusFailed)
	case stripepkg.EventPaymentIntentCanceled:
		return s.setStatus(ctx, payment.ID, entity.PaymentStatusCancelled)
	}

	return nil
}

func (s *PaymentService) setStatus(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) error {
	if err := s.payments.ChangeStatus(ctx, id, status); err != nil {
		return errs.ErrInternal("failed to update payment status", err)
	}
	return nil
}

func bookingTotalCents(booking *aggregate.Booking) int64 {
	return int64(math.Round(booking.TotalPrice * 100))
}

func createPaymentIntentOptions(userID uuid.UUID, parkingID *uuid.UUID, bookingID *uuid.UUID) *pkgpayment.CreatePaymentIntentOptions {
	metadata := map[string]string{
		paymentMetadataUserID: userID.String(),
	}
	if parkingID != nil {
		metadata[paymentMetadataSpotID] = parkingID.String()
	}
	if bookingID != nil {
		metadata[paymentMetadataBookingID] = bookingID.String()
	}

	options := &pkgpayment.CreatePaymentIntentOptions{Metadata: metadata}
	if bookingID != nil {
		options.IdempotencyKey = "booking-payment-" + bookingID.String()
	}
	return options
}

func selectRefundCandidate(candidates []refundCandidate, booking *aggregate.Booking) (refundCandidate, bool, error) {
	bookingLinkMatches := make([]refundCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.hasBookingLink {
			bookingLinkMatches = append(bookingLinkMatches, candidate)
		}
	}
	if len(bookingLinkMatches) > 0 {
		return uniqueRefundCandidate(bookingLinkMatches, booking, "booking link")
	}

	metadataMatches := make([]refundCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.hasBookingIDMetadata {
			metadataMatches = append(metadataMatches, candidate)
		}
	}
	if len(metadataMatches) > 0 {
		return uniqueRefundCandidate(metadataMatches, booking, "booking metadata")
	}

	legacyMatches := make([]refundCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if paymentFallsInLegacyBookingWindow(candidate.payment, booking) {
			legacyMatches = append(legacyMatches, candidate)
		}
	}
	if len(legacyMatches) == 0 {
		return refundCandidate{}, false, nil
	}

	sort.SliceStable(legacyMatches, func(i, j int) bool {
		left := legacyMatches[i].payment
		right := legacyMatches[j].payment
		if left.CreatedAt.Equal(right.CreatedAt) {
			return left.ID.String() < right.ID.String()
		}
		return left.CreatedAt.Before(right.CreatedAt)
	})

	return legacyMatches[0], true, nil
}

func uniqueRefundCandidate(candidates []refundCandidate, booking *aggregate.Booking, source string) (refundCandidate, bool, error) {
	activeCandidates := make([]refundCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.payment == nil || candidate.payment.Status == string(entity.PaymentStatusRefunded) {
			continue
		}
		activeCandidates = append(activeCandidates, candidate)
	}

	if len(activeCandidates) == 0 {
		return candidates[0], true, nil
	}
	if len(activeCandidates) > 1 {
		return refundCandidate{}, false, errs.ErrInternal(
			"unable to identify a unique paid payment for this booking",
			fmt.Errorf("found %d refund candidates by %s for booking %s", len(activeCandidates), source, booking.ID),
		)
	}

	return activeCandidates[0], true, nil
}

func matchPaymentIntentBookingMetadata(intent *pkgpayment.PaymentIntentDetails, booking *aggregate.Booking) paymentIntentBookingMetadataMatch {
	if intent == nil || len(intent.Metadata) == 0 {
		return paymentIntentBookingMetadataMatch{matches: true}
	}

	if userID := intent.Metadata[paymentMetadataUserID]; userID != "" && userID != booking.UserID.String() {
		return paymentIntentBookingMetadataMatch{}
	}
	if spotID := intent.Metadata[paymentMetadataSpotID]; spotID != "" && spotID != booking.ParkingID.String() {
		return paymentIntentBookingMetadataMatch{}
	}

	bookingID := intent.Metadata[paymentMetadataBookingID]
	if bookingID == "" {
		return paymentIntentBookingMetadataMatch{matches: true}
	}
	return paymentIntentBookingMetadataMatch{
		hasBookingIDMetadata: true,
		matches:              bookingID == booking.ID.String(),
	}
}

func paymentFallsInLegacyBookingWindow(payment *appdto.Payment, booking *aggregate.Booking) bool {
	if payment == nil || payment.CreatedAt.IsZero() || booking == nil || booking.CreatedAt.IsZero() {
		return true
	}

	earliestPaymentTime := booking.CreatedAt.Add(-1 * time.Minute)
	latestPaymentTime := booking.CreatedAt.Add(legacyPaymentMatchWindow)
	return !payment.CreatedAt.Before(earliestPaymentTime) && !payment.CreatedAt.After(latestPaymentTime)
}

func paymentBelongsToBooking(payment *appdto.Payment, booking *aggregate.Booking, amountCents int64) bool {
	if payment == nil || payment.SpotID == nil {
		return false
	}
	if payment.BookingID != nil && *payment.BookingID != booking.ID.UUID() {
		return false
	}
	if payment.UserID != booking.UserID.UUID() {
		return false
	}
	if *payment.SpotID != booking.ParkingID.UUID() {
		return false
	}
	if payment.PriceCents != amountCents {
		return false
	}
	return true
}

func paymentMatchesCreateRequest(payment *appdto.Payment, userID uuid.UUID, parkingID *uuid.UUID, bookingID *uuid.UUID, amountCents int64) bool {
	if payment == nil {
		return false
	}
	if payment.UserID != userID || payment.PriceCents != amountCents {
		return false
	}
	if !optionalUUIDEqual(payment.SpotID, parkingID) {
		return false
	}
	if !optionalUUIDEqual(payment.BookingID, bookingID) {
		return false
	}
	return true
}

func optionalUUIDEqual(left *uuid.UUID, right *uuid.UUID) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
