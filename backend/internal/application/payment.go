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
<<<<<<< Updated upstream
=======
	hasBookingLink     bool
>>>>>>> Stashed changes
	hasBookingMetadata bool
	payment            *appdto.Payment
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

<<<<<<< Updated upstream
	userPayments, err := s.payments.GetByUserID(ctx, booking.UserID.UUID())
	if err != nil {
		return errs.ErrInternal(fmt.Sprintf("%s: list user payments", op), err)
	}

	candidates := make([]refundCandidate, 0, 1)
	for _, payment := range userPayments {
		candidate, match, matchErr := s.verifiedRefundCandidate(ctx, payment, booking, amountCents)
		if matchErr != nil {
			return matchErr
		}
		if match {
			candidates = append(candidates, candidate)
		}
=======
	bookingPayments, err := s.payments.GetByBookingID(ctx, booking.ID.UUID())
	if err != nil {
		return errs.ErrInternal(fmt.Sprintf("%s: list booking payments", op), err)
	}

	candidates, err := s.refundCandidatesFromPayments(ctx, bookingPayments, booking, amountCents)
	if err != nil {
		return err
>>>>>>> Stashed changes
	}

	selected := selectRefundCandidates(candidates, booking)
	if len(selected) == 0 {
<<<<<<< Updated upstream
		return nil
=======
		userPayments, listErr := s.payments.GetByUserID(ctx, booking.UserID.UUID())
		if listErr != nil {
			return errs.ErrInternal(fmt.Sprintf("%s: list user payments", op), listErr)
		}

		candidates, err = s.refundCandidatesFromPayments(ctx, userPayments, booking, amountCents)
		if err != nil {
			return err
		}
		selected = selectRefundCandidates(candidates, booking)
		if len(selected) == 0 {
			return nil
		}
>>>>>>> Stashed changes
	}

	for _, candidate := range selected {
		payment := candidate.payment
		if payment.Status == string(entity.PaymentStatusRefunded) {
			continue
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
	}

	return nil
}

<<<<<<< Updated upstream
=======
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

>>>>>>> Stashed changes
func (s *PaymentService) verifiedRefundCandidate(ctx context.Context, payment *appdto.Payment, booking *aggregate.Booking, amountCents int64) (refundCandidate, bool, error) {
	if !paymentBelongsToBooking(payment, booking, amountCents) {
		return refundCandidate{}, false, nil
	}

<<<<<<< Updated upstream
	switch payment.Status {
	case string(entity.PaymentStatusRefunded):
		return refundCandidate{payment: payment}, true, nil
=======
	hasBookingLink := payment.BookingID != nil && *payment.BookingID == booking.ID.UUID()

	switch payment.Status {
	case string(entity.PaymentStatusRefunded):
		return refundCandidate{hasBookingLink: hasBookingLink, payment: payment}, true, nil
>>>>>>> Stashed changes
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

	hasBookingMetadata, matchesMetadata := paymentIntentMatchesBookingMetadata(intent, booking)
	if !matchesMetadata {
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

<<<<<<< Updated upstream
	return refundCandidate{hasBookingMetadata: hasBookingMetadata, payment: payment}, true, nil
=======
	return refundCandidate{hasBookingLink: hasBookingLink, hasBookingMetadata: hasBookingMetadata, payment: payment}, true, nil
>>>>>>> Stashed changes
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

func selectRefundCandidates(candidates []refundCandidate, booking *aggregate.Booking) []refundCandidate {
<<<<<<< Updated upstream
=======
	bookingLinkMatches := make([]refundCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.hasBookingLink {
			bookingLinkMatches = append(bookingLinkMatches, candidate)
		}
	}
	if len(bookingLinkMatches) > 0 {
		return bookingLinkMatches
	}

>>>>>>> Stashed changes
	metadataMatches := make([]refundCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.hasBookingMetadata {
			metadataMatches = append(metadataMatches, candidate)
		}
	}
	if len(metadataMatches) > 0 {
		return metadataMatches
	}

	legacyMatches := make([]refundCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if paymentFallsInLegacyBookingWindow(candidate.payment, booking) {
			legacyMatches = append(legacyMatches, candidate)
		}
	}
	if len(legacyMatches) == 0 {
		return nil
	}

	sort.SliceStable(legacyMatches, func(i, j int) bool {
		left := legacyMatches[i].payment
		right := legacyMatches[j].payment
		if left.CreatedAt.Equal(right.CreatedAt) {
			return left.ID.String() < right.ID.String()
		}
		return left.CreatedAt.Before(right.CreatedAt)
	})

	return legacyMatches[:1]
}

func paymentIntentMatchesBookingMetadata(intent *pkgpayment.PaymentIntentDetails, booking *aggregate.Booking) (bool, bool) {
	if intent == nil || len(intent.Metadata) == 0 {
		return false, true
	}

	if userID := intent.Metadata[paymentMetadataUserID]; userID != "" && userID != booking.UserID.String() {
		return false, false
	}
	if spotID := intent.Metadata[paymentMetadataSpotID]; spotID != "" && spotID != booking.ParkingID.String() {
		return false, false
	}

	bookingID := intent.Metadata[paymentMetadataBookingID]
	if bookingID == "" {
		return false, true
	}
	return true, bookingID == booking.ID.String()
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
<<<<<<< Updated upstream
=======
	if payment.BookingID != nil && *payment.BookingID != booking.ID.UUID() {
		return false
	}
>>>>>>> Stashed changes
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
