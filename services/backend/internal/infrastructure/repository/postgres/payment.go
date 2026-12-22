package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/estmaxime/parkly/internal/application"
	appdto "github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	repodto "github.com/estmaxime/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/estmaxime/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

var _ application.PaymentRepository = (*PaymentRepository)(nil)

type PaymentRepository struct {
	db *postgres.DB
}

var paymentColumns = []string{"id", "user_id", "parking_id", "booking_id", "status", "stripe_payment_intent_id", "price_cents", "created_at"}

func NewPaymentRepository(db *postgres.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) CreatePayment(ctx context.Context, payment *appdto.Payment) error {
	const op = "postgres.(PaymentRepository).CreatePayment"

	query, args, err := r.db.Builder.
		Insert("parking_sessions").
		Columns("id", "user_id", "parking_id", "booking_id", "status", "stripe_payment_intent_id", "price_cents", "created_at").
		Values(payment.ID, payment.UserID, payment.SpotID, payment.BookingID, payment.Status, payment.StripePaymentIntentID, payment.PriceCents, payment.CreatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		if translated := errs.TranslatePG(err); translated != err {
			return translated
		}
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	return nil
}

func (r *PaymentRepository) GetPaymentByID(ctx context.Context, id uuid.UUID) (*appdto.Payment, error) {
	const op = "postgres.(PaymentRepository).GetPaymentByID"

	query, args, err := r.db.Builder.
		Select(paymentColumns...).
		From("parking_sessions").
		Where(sq.Eq{idColumn: id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d repodto.Payment
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if errors.Is(err, sql.ErrNoRows) || postgres.NoRowsFound(err) {
			return nil, errs.ErrPaymentNotFound
		}
		return nil, fmt.Errorf("%s: query row: %w", op, err)
	}
	return paymentFromDTO(&d), nil
}

func (r *PaymentRepository) ChangeStatus(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) error {
	const op = "postgres.(PaymentRepository).ChangeStatus"

	query, args, err := r.db.Builder.
		Update("parking_sessions").
		Set("status", string(status)).
		Where(sq.Eq{idColumn: id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	result, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	if result.RowsAffected() == 0 {
		return errs.ErrPaymentNotFound
	}
	return nil
}

// ChangeUnsettledStatus sets the status of a payment that is still pending or failed, and leaves any other
// payment as it is.
func (r *PaymentRepository) ChangeUnsettledStatus(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) error {
	const op = "postgres.(PaymentRepository).ChangeUnsettledStatus"

	query, args, err := r.db.Builder.
		Update("parking_sessions").
		Set("status", string(status)).
		Where(sq.Eq{
			idColumn:     id,
			statusColumn: []string{string(entity.PaymentStatusPending), string(entity.PaymentStatusFailed)},
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}

	return nil
}

func (r *PaymentRepository) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*appdto.Payment, error) {
	const op = "postgres.(PaymentRepository).GetByParkingID"

	query, args, err := r.db.Builder.
		Select(paymentColumns...).
		From("parking_sessions").
		Where(sq.Eq{"parking_id": parkingID}).
		OrderBy("created_at DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	return r.scanPayments(ctx, op, query, args)
}

func (r *PaymentRepository) GetByBookingID(ctx context.Context, bookingID uuid.UUID) ([]*appdto.Payment, error) {
	const op = "postgres.(PaymentRepository).GetByBookingID"

	query, args, err := r.db.Builder.
		Select(paymentColumns...).
		From("parking_sessions").
		Where(sq.Eq{"booking_id": bookingID}).
		OrderBy("created_at DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	return r.scanPayments(ctx, op, query, args)
}

func (r *PaymentRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*appdto.Payment, error) {
	const op = "postgres.(PaymentRepository).GetByUserID"

	query, args, err := r.db.Builder.
		Select(paymentColumns...).
		From("parking_sessions").
		Where(sq.Eq{userIDColumn: userID}).
		OrderBy("created_at DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	return r.scanPayments(ctx, op, query, args)
}

func (r *PaymentRepository) GetByStripePaymentIntentID(ctx context.Context, intentID string) (*appdto.Payment, error) {
	const op = "postgres.(PaymentRepository).GetByStripePaymentIntentID"

	query, args, err := r.db.Builder.
		Select(paymentColumns...).
		From("parking_sessions").
		Where(sq.Eq{"stripe_payment_intent_id": intentID}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d repodto.Payment
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if errors.Is(err, sql.ErrNoRows) || postgres.NoRowsFound(err) {
			return nil, errs.ErrPaymentNotFound
		}
		return nil, fmt.Errorf("%s: query row: %w", op, err)
	}
	return paymentFromDTO(&d), nil
}

func (r *PaymentRepository) scanPayments(ctx context.Context, op, query string, args []any) ([]*appdto.Payment, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	out := make([]*appdto.Payment, 0)
	for rows.Next() {
		var d repodto.Payment
		if err = rows.Scan(d.ScanDest()...); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}
		out = append(out, paymentFromDTO(&d))
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate: %w", op, err)
	}
	return out, nil
}

func paymentFromDTO(d *repodto.Payment) *appdto.Payment {
	return &appdto.Payment{
		ID:                    d.ID,
		UserID:                d.UserID,
		SpotID:                d.SpotID,
		BookingID:             d.BookingID,
		Status:                d.Status,
		StripePaymentIntentID: d.StripePaymentIntentID,
		PriceCents:            d.PriceCents,
		CreatedAt:             d.CreatedAt,
	}
}

func (r *PaymentRepository) AddEvent(ctx context.Context, eventType, eventID string) error {
	const op = "postgres.(PaymentRepository).AddEvent"

	query, args, err := r.db.Builder.
		Insert("processed_stripe_events").
		Columns("stripe_event_id", "event_type", "processed_at").
		Values(eventID, eventType, time.Now()).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	return nil
}

func (r *PaymentRepository) GetByEventID(ctx context.Context, eventID string) (*appdto.StripeEvent, error) {
	const op = "postgres.(PaymentRepository).GetByEventID"

	query, args, err := r.db.Builder.
		Select("stripe_event_id", "event_type", "processed_at").
		From("processed_stripe_events").
		Where(sq.Eq{"stripe_event_id": eventID}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d repodto.StripeEvent
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if errors.Is(err, sql.ErrNoRows) || postgres.NoRowsFound(err) {
			return nil, errs.ErrStripeEventNotFound
		}
		return nil, fmt.Errorf("%s: query row: %w", op, err)
	}
	return &appdto.StripeEvent{
		StripeEventID: d.StripeEventID,
		EventType:     d.EventType,
		ProcessedAt:   d.ProcessedAt,
	}, nil
}

func (r *PaymentRepository) GetByEventType(ctx context.Context, eventType string) ([]*appdto.StripeEvent, error) {
	const op = "postgres.(PaymentRepository).GetByEventType"

	query, args, err := r.db.Builder.
		Select("stripe_event_id", "event_type", "processed_at").
		From("processed_stripe_events").
		Where(sq.Eq{"event_type": eventType}).
		OrderBy("processed_at DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	out := make([]*appdto.StripeEvent, 0)
	for rows.Next() {
		var d repodto.StripeEvent
		if err = rows.Scan(d.ScanDest()...); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}
		out = append(out, &appdto.StripeEvent{
			StripeEventID: d.StripeEventID,
			EventType:     d.EventType,
			ProcessedAt:   d.ProcessedAt,
		})
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate: %w", op, err)
	}
	return out, nil
}

func (r *PaymentRepository) GetEvent(ctx context.Context, eventID string) (bool, error) {
	const op = "postgres.(PaymentRepository).GetEvent"

	query, args, err := r.db.Builder.
		Select("1").
		From("processed_stripe_events").
		Where(sq.Eq{"stripe_event_id": eventID}).
		Limit(1).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("%s: build query: %w", op, err)
	}

	var exists int
	err = r.db.QueryRow(ctx, query, args...).Scan(&exists)
	if err != nil {
		if postgres.NoRowsFound(err) {
			return false, nil
		}
		return false, fmt.Errorf("%s: query row: %w", op, err)
	}
	return true, nil
}
