package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/payment"
	repoerrs "github.com/estmaxime/parkly/services/booking-payment/internal/repository/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
)

// Stripe metadata keys set on every PaymentIntent.
const (
	paymentMetadataBookingID = "booking_id"
	paymentMetadataSpotID    = "spot_id"
	paymentMetadataUserID    = "user_id"
)

// PaymentGateway takes and refunds payments; payment/stripe implements it.
type PaymentGateway interface {
	CreateCustomer(ctx context.Context, email, userID string) (string, error)
	CreatePaymentIntent(
		ctx context.Context, customerID string, amountCents int64, currency string, options *payment.CreatePaymentIntentOptions,
	) (*payment.CreatePaymentResult, error)
	GetPaymentIntent(ctx context.Context, paymentIntentID string) (*payment.PaymentIntentDetails, error)
	RefundPaymentIntent(
		ctx context.Context, paymentIntentID string, amountCents int64, idempotencyKey string,
	) (*payment.RefundPaymentResult, error)
	// ParseWebhookEvent verifies the event's signature against its raw payload
	// and returns the event.
	ParseWebhookEvent(payload []byte, signature string) (*payment.WebhookEvent, error)
}

// StripeEventRepository stores the Stripe events already applied (processed_stripe_events).
type StripeEventRepository interface {
	// AddEvent records a Stripe event as applied. Recording it twice is not an error.
	AddEvent(ctx context.Context, eventType, eventID string) error
	GetEvent(ctx context.Context, eventID string) (bool, error)
}

// PaymentRepository stores payments (parking_sessions) and the Stripe events already applied.
type PaymentRepository interface {
	StripeEventRepository

	// CreatePayment stores a new payment. A second payment for the same
	// PaymentIntent is ErrConstraintViolation.
	CreatePayment(ctx context.Context, payment *dto.Payment) error
	GetPaymentByID(ctx context.Context, id uuid.UUID) (*dto.Payment, error)
	GetByBookingID(ctx context.Context, bookingID uuid.UUID) ([]*dto.Payment, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*dto.Payment, error)
	GetByStripePaymentIntentID(ctx context.Context, intentID string) (*dto.Payment, error)
	ChangeStatus(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) error
	// ChangeUnsettledStatus is ChangeStatus for a payment that is still pending or failed, and reports
	// whether it changed it. A payment that is paid, refunded or cancelled by now is left as it is.
	ChangeUnsettledStatus(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) (bool, error)
}

// StripeCustomerRepository stores each user's Stripe customer (stripe_customers).
type StripeCustomerRepository interface {
	// GetStripeCustomerID returns ErrStripeCustomerNotFound for a user without one.
	GetStripeCustomerID(ctx context.Context, userID uuid.UUID) (string, error)
	SaveStripeCustomerID(ctx context.Context, userID uuid.UUID, customerID string) error
}

// UserService is the user service, which owns users. Its errors are
// *errs.AppError; ErrorDependencyUnavailable means the user service can't be
// reached.
type UserService interface {
	GetEmail(ctx context.Context, userID uuid.UUID) (string, error)
}

// PaymentBookingReader loads the booking a payment is for.
type PaymentBookingReader interface {
	GetByID(ctx context.Context, bookingID entity.BookingID) (*aggregate.Booking, error)
}

// PaymentService takes payments for bookings through the payment gateway (Stripe).
type PaymentService struct {
	tx          Transactor
	events      EventPublisher
	gateway     PaymentGateway
	payments    PaymentRepository
	customers   StripeCustomerRepository
	userService UserService
	bookings    PaymentBookingReader
	counter     paymentCounter
	refunds     refundCounter
	now         func() time.Time
}

// NewPaymentService returns a PaymentService.
func NewPaymentService(
	tx Transactor,
	events EventPublisher,
	gateway PaymentGateway,
	payments PaymentRepository,
	customers StripeCustomerRepository,
	userService UserService,
	bookings PaymentBookingReader,
) *PaymentService {
	return &PaymentService{
		tx:          tx,
		events:      events,
		gateway:     gateway,
		payments:    payments,
		customers:   customers,
		userService: userService,
		bookings:    bookings,
		counter:     newPaymentCounter(),
		refunds:     newRefundCounter(),
		now:         time.Now,
	}
}

// CreatePayment starts the payment of a booking by the driver who made it, for
// the booking's price: the client sets no amount. The PaymentIntent is created
// with an idempotency key per booking, so calling it again while the payment is
// unfinished returns the same payment, and created is false.
func (s *PaymentService) CreatePayment(
	ctx context.Context, userID, bookingID uuid.UUID,
) (*dto.PaymentCheckout, bool, error) {
	booking, err := s.payableBooking(ctx, userID, bookingID)
	if err != nil {
		return nil, false, err
	}

	customerID, err := s.stripeCustomerID(ctx, userID)
	if err != nil {
		return nil, false, err
	}

	parkingID := booking.ParkingID.UUID()
	amount := booking.Price

	result, err := s.gateway.CreatePaymentIntent(ctx, customerID, amount.AmountCents, strings.ToLower(amount.Currency),
		createPaymentIntentOptions(userID, parkingID, bookingID))
	if err != nil {
		return nil, false, errs.ErrInternal("failed to create the payment", fmt.Errorf("create payment intent: %w", err))
	}

	checkout := &dto.PaymentCheckout{
		PaymentID:    uuid.Must(uuid.NewV7()),
		IntentID:     result.IntentID,
		ClientSecret: result.ClientSecret,
		EphemeralKey: result.EphemeralKey,
		CustomerID:   result.CustomerID,
		Amount:       amount,
	}

	existing, err := s.existingPayment(ctx, result.IntentID, userID, parkingID, bookingID, amount)
	if err != nil {
		return nil, false, err
	}

	if existing != nil {
		checkout.PaymentID = existing.ID

		return checkout, false, nil
	}

	record := &dto.Payment{
		ID:                    checkout.PaymentID,
		UserID:                userID,
		ParkingID:             &parkingID,
		BookingID:             &bookingID,
		Status:                entity.PaymentStatusPending,
		StripePaymentIntentID: &result.IntentID,
		Amount:                amount,
		CreatedAt:             s.now(),
	}

	err = s.payments.CreatePayment(ctx, record)
	if errors.Is(err, repoerrs.ErrConstraintViolation) {
		// A concurrent call for the same booking stored the same PaymentIntent first.
		existing, err = s.existingPayment(ctx, result.IntentID, userID, parkingID, bookingID, amount)
		if err == nil && existing != nil {
			checkout.PaymentID = existing.ID

			return checkout, false, nil
		}
	}

	if err != nil {
		return nil, false, errs.ErrInternal("failed to save the payment", fmt.Errorf("persist payment: %w", err))
	}

	s.counter.count(ctx, record.Status)

	return checkout, true, nil
}

// GetPayment returns a payment to the user who made it or to an admin.
func (s *PaymentService) GetPayment(ctx context.Context, paymentID uuid.UUID, caller dto.Caller) (*dto.Payment, error) {
	record, err := s.payments.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if !caller.Admin && record.UserID != caller.ID {
		return nil, errs.ErrNotOwner("only the user who made the payment or an admin can read it")
	}

	return record, nil
}

// payableBooking loads the booking to be paid and checks that userID may pay
// for it now: only the driver who made it may, and not once it is paid,
// cancelled or rejected.
func (s *PaymentService) payableBooking(ctx context.Context, userID, bookingID uuid.UUID) (*aggregate.Booking, error) {
	booking, err := s.bookings.GetByID(ctx, entity.BookingID(bookingID))
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if booking.UserID.UUID() != userID {
		return nil, errs.ErrNotOwner("only the driver who made the booking can pay for it")
	}

	if booking.Status == entity.BookingStatusCancelled || booking.Status == entity.BookingStatusRejected {
		return nil, errs.ErrBookingNotPayable("a cancelled or rejected booking can't be paid")
	}

	payments, err := s.payments.GetByBookingID(ctx, bookingID)
	if err != nil {
		return nil, errs.ErrInternal("failed to read the booking's payments", err)
	}

	if slices.ContainsFunc(payments, isPaid) {
		return nil, errs.ErrBookingNotPayable("the booking is already paid")
	}

	if booking.Price.AmountCents <= 0 {
		return nil, errs.ErrValidationFailed("payment amount must be positive")
	}

	return booking, nil
}

// existingPayment returns the payment already stored for the PaymentIntent, or
// nil when there is none. A stored payment for another request is an internal error.
func (s *PaymentService) existingPayment(
	ctx context.Context, intentID string, userID, parkingID, bookingID uuid.UUID, amount entity.Money,
) (*dto.Payment, error) {
	existing, err := s.payments.GetByStripePaymentIntentID(ctx, intentID)
	if errors.Is(err, repoerrs.ErrPaymentNotFound) {
		return nil, nil //nolint:nilnil // no payment for this intent yet is not an error
	}

	if err != nil {
		return nil, errs.ErrInternal("failed to read the payment", fmt.Errorf("find payment by intent: %w", err))
	}

	if !paymentMatchesRequest(existing, userID, parkingID, bookingID, amount) {
		return nil, errs.ErrInternal("failed to create the payment", fmt.Errorf(
			"payment %s of intent %s, user=%s parking=%s booking=%s amount=%d %s: %w",
			existing.ID, intentID, userID, parkingID, bookingID, amount.AmountCents, amount.Currency, errPaymentMismatch))
	}

	return existing, nil
}

// stripeCustomerID returns userID's Stripe customer, creating and saving it the
// first time. The customer's email comes from the user service, so creating it
// fails with ErrorDependencyUnavailable while that can't be reached.
func (s *PaymentService) stripeCustomerID(ctx context.Context, userID uuid.UUID) (string, error) {
	customerID, err := s.customers.GetStripeCustomerID(ctx, userID)
	if err == nil {
		return customerID, nil
	}

	if !errors.Is(err, repoerrs.ErrStripeCustomerNotFound) {
		return "", errs.ErrInternal("failed to read the Stripe customer", err)
	}

	email, err := s.userService.GetEmail(ctx, userID)
	if err != nil {
		return "", errs.MapRepoError(err)
	}

	customerID, err = s.gateway.CreateCustomer(ctx, email, userID.String())
	if err != nil {
		return "", errs.ErrInternal("failed to create the Stripe customer", err)
	}

	if err = s.customers.SaveStripeCustomerID(ctx, userID, customerID); err != nil {
		return "", errs.ErrInternal("failed to save the Stripe customer", err)
	}

	return customerID, nil
}

// setStatus changes a payment's status.
func (s *PaymentService) setStatus(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) error {
	if err := s.payments.ChangeStatus(ctx, id, status); err != nil {
		return errs.ErrInternal("failed to update payment status", err)
	}

	return nil
}

func createPaymentIntentOptions(userID, parkingID, bookingID uuid.UUID) *payment.CreatePaymentIntentOptions {
	return &payment.CreatePaymentIntentOptions{
		IdempotencyKey: "booking-payment-" + bookingID.String(),
		Metadata: map[string]string{
			paymentMetadataUserID:    userID.String(),
			paymentMetadataSpotID:    parkingID.String(),
			paymentMetadataBookingID: bookingID.String(),
		},
	}
}

func paymentMatchesRequest(p *dto.Payment, userID, parkingID, bookingID uuid.UUID, amount entity.Money) bool {
	return p.UserID == userID && p.Amount == amount &&
		p.ParkingID != nil && *p.ParkingID == parkingID &&
		p.BookingID != nil && *p.BookingID == bookingID
}
