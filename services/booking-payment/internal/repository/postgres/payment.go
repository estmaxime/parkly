package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/booking-payment/internal/repository/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/repository/postgres/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	servicedto "github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
)

var (
	_ service.PaymentRepository        = (*PaymentRepository)(nil)
	_ service.StripeCustomerRepository = (*StripeCustomerRepository)(nil)
)

// PaymentRepository stores payments (parking_sessions) and the Stripe events already applied.
type PaymentRepository struct {
	db *postgres.DB
}

// NewPaymentRepository returns a PaymentRepository on db.
func NewPaymentRepository(db *postgres.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

// CreatePayment stores a new payment. A second payment for the same PaymentIntent is ErrConstraintViolation.
func (r *PaymentRepository) CreatePayment(ctx context.Context, payment *servicedto.Payment) error {
	const op = "postgres.(PaymentRepository).CreatePayment"

	query, args, err := r.db.Builder.
		Insert(paymentTable).
		Columns(paymentColumns()...).
		Values(payment.ID, payment.UserID, payment.ParkingID, payment.BookingID, string(payment.Status),
			payment.StripePaymentIntentID, payment.Amount.AmountCents, payment.Amount.Currency, payment.CreatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return translate(op, err)
	}

	return nil
}

// GetPaymentByID returns a payment, or ErrPaymentNotFound.
func (r *PaymentRepository) GetPaymentByID(ctx context.Context, id uuid.UUID) (*servicedto.Payment, error) {
	return r.getOne(ctx, "postgres.(PaymentRepository).GetPaymentByID", sq.Eq{idColumn: id})
}

// GetByStripePaymentIntentID returns the payment of a PaymentIntent, or ErrPaymentNotFound.
func (r *PaymentRepository) GetByStripePaymentIntentID(ctx context.Context, intentID string) (*servicedto.Payment, error) {
	return r.getOne(ctx, "postgres.(PaymentRepository).GetByStripePaymentIntentID", sq.Eq{intentIDColumn: intentID})
}

// GetByBookingID lists the payments of a booking, newest first.
func (r *PaymentRepository) GetByBookingID(ctx context.Context, bookingID uuid.UUID) ([]*servicedto.Payment, error) {
	return r.getMany(ctx, "postgres.(PaymentRepository).GetByBookingID", sq.Eq{bookingIDColumn: bookingID})
}

// GetByUserID lists the payments of a user, newest first.
func (r *PaymentRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*servicedto.Payment, error) {
	return r.getMany(ctx, "postgres.(PaymentRepository).GetByUserID", sq.Eq{userIDColumn: userID})
}

// ChangeStatus sets a payment's status.
func (r *PaymentRepository) ChangeStatus(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) error {
	const op = "postgres.(PaymentRepository).ChangeStatus"

	query, args, err := r.db.Builder.
		Update(paymentTable).
		Set(statusColumn, string(status)).
		Where(sq.Eq{idColumn: id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return translate(op, err)
	}

	if tag.RowsAffected() == 0 {
		return repoerrs.ErrPaymentNotFound
	}

	return nil
}

// ChangeUnsettledStatus sets the status of a payment that is still pending or failed, and leaves any other
// payment as it is. It reports whether it changed the payment.
func (r *PaymentRepository) ChangeUnsettledStatus(
	ctx context.Context, id uuid.UUID, status entity.PaymentStatus,
) (bool, error) {
	const op = "postgres.(PaymentRepository).ChangeUnsettledStatus"

	query, args, err := r.db.Builder.
		Update(paymentTable).
		Set(statusColumn, string(status)).
		Where(sq.Eq{
			idColumn:     id,
			statusColumn: []string{string(entity.PaymentStatusPending), string(entity.PaymentStatusFailed)},
		}).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return false, translate(op, err)
	}

	return tag.RowsAffected() > 0, nil
}

// AddEvent records a Stripe event as applied. Recording it twice is not an error.
func (r *PaymentRepository) AddEvent(ctx context.Context, eventType, eventID string) error {
	const op = "postgres.(PaymentRepository).AddEvent"

	query, args, err := r.db.Builder.
		Insert(stripeEventTable).
		Columns(stripeEventIDColumn, eventTypeColumn, processedAtColumn).
		Values(eventID, eventType, time.Now()).
		Suffix("ON CONFLICT (" + stripeEventIDColumn + ") DO NOTHING").
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return translate(op, err)
	}

	return nil
}

// GetEvent reports whether a Stripe event was applied.
func (r *PaymentRepository) GetEvent(ctx context.Context, eventID string) (bool, error) {
	const op = "postgres.(PaymentRepository).GetEvent"

	query, args, err := r.db.Builder.
		Select("1").
		From(stripeEventTable).
		Where(sq.Eq{stripeEventIDColumn: eventID}).
		Limit(1).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("%s: build query: %w", op, err)
	}

	var exists int
	if err = r.db.QueryRow(ctx, query, args...).Scan(&exists); err != nil {
		if postgres.NoRowsFound(err) {
			return false, nil
		}

		return false, fmt.Errorf("%s: query: %w", op, err)
	}

	return true, nil
}

func (r *PaymentRepository) getOne(ctx context.Context, op string, where sq.Eq) (*servicedto.Payment, error) {
	query, args, err := r.db.Builder.Select(paymentColumns()...).From(paymentTable).Where(where).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d dto.Payment
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, repoerrs.ErrPaymentNotFound
		}

		return nil, fmt.Errorf("%s: query: %w", op, err)
	}

	return d.ToService(), nil
}

func (r *PaymentRepository) getMany(ctx context.Context, op string, where sq.Eq) ([]*servicedto.Payment, error) {
	query, args, err := r.db.Builder.
		Select(paymentColumns()...).
		From(paymentTable).
		Where(where).
		OrderBy(createdAtColumn + " DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}

	defer rows.Close()

	payments := make([]*servicedto.Payment, 0)

	for rows.Next() {
		var d dto.Payment
		if err = rows.Scan(d.ScanDest()...); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}

		payments = append(payments, d.ToService())
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate: %w", op, err)
	}

	return payments, nil
}

// StripeCustomerRepository stores each user's Stripe customer (stripe_customers).
type StripeCustomerRepository struct {
	db *postgres.DB
}

// NewStripeCustomerRepository returns a StripeCustomerRepository on db.
func NewStripeCustomerRepository(db *postgres.DB) *StripeCustomerRepository {
	return &StripeCustomerRepository{db: db}
}

// GetStripeCustomerID returns the user's Stripe customer, or ErrStripeCustomerNotFound.
func (r *StripeCustomerRepository) GetStripeCustomerID(ctx context.Context, userID uuid.UUID) (string, error) {
	const op = "postgres.(StripeCustomerRepository).GetStripeCustomerID"

	query, args, err := r.db.Builder.
		Select(stripeCustomerIDColumn).
		From(stripeCustomerTable).
		Where(sq.Eq{userIDColumn: userID}).
		ToSql()
	if err != nil {
		return "", fmt.Errorf("%s: build query: %w", op, err)
	}

	var customerID string
	if err = r.db.QueryRow(ctx, query, args...).Scan(&customerID); err != nil {
		if postgres.NoRowsFound(err) {
			return "", repoerrs.ErrStripeCustomerNotFound
		}

		return "", fmt.Errorf("%s: query: %w", op, err)
	}

	return customerID, nil
}

// SaveStripeCustomerID stores the user's Stripe customer. A user who has one keeps it.
func (r *StripeCustomerRepository) SaveStripeCustomerID(ctx context.Context, userID uuid.UUID, customerID string) error {
	const op = "postgres.(StripeCustomerRepository).SaveStripeCustomerID"

	query, args, err := r.db.Builder.
		Insert(stripeCustomerTable).
		Columns(userIDColumn, stripeCustomerIDColumn).
		Values(userID, customerID).
		Suffix("ON CONFLICT (" + userIDColumn + ") DO NOTHING").
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return translate(op, err)
	}

	return nil
}
