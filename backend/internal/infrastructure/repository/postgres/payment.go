package postgres

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/PureTeamLead/parkly/internal/application"
	repodto "github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

var (
	_ application.CustomerRepository     = (*paymentRepository)(nil)
	_ application.PaymentRepository      = (*paymentRepository)(nil)
	_ application.PaymentEventRepository = (*paymentRepository)(nil)
)

type paymentRepository struct {
	db *postgres.DB
}

func NewPaymentRepository(db *postgres.DB) *paymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) SaveCustomer(ctx context.Context, userID, customerID string) error {
	const op = "postgres.(paymentRepository).SaveCustomer"

	query, args, err := r.db.Builder.
		Update(userTable).
		Set("stripe_customer_id", customerID).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{idColumn: userID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	return nil
}

func (r *paymentRepository) GetCustomerByID(ctx context.Context, userID string) (string, error) {
	const op = "postgres.(paymentRepository).GetCustomerByID"

	query, args, err := r.db.Builder.
		Select("stripe_customer_id").
		From(userTable).
		Where(sq.Eq{idColumn: userID}).
		ToSql()
	if err != nil {
		return "", fmt.Errorf("%s: build query: %w", op, err)
	}

	var customerID string
	if err = r.db.QueryRow(ctx, query, args...).Scan(&customerID); err != nil {
		return "", fmt.Errorf("%s: query row: %w", op, err)
	}
	return customerID, nil
}

func (r *paymentRepository) CreatePayment(ctx context.Context, payment *application.Payment) error {
	const op = "postgres.(paymentRepository).CreatePayment"

	query, args, err := r.db.Builder.
		Insert("parking_sessions").
		Columns("id", "user_id", "spot_id", "status", "stripe_payment_intent_id", "price_cents", "created_at").
		Values(payment.ID, payment.UserID, payment.SpotID, payment.Status, payment.StripePaymentIntentID, payment.PriceCents, payment.CreatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	return nil
}

func (r *paymentRepository) GetPaymentByID(ctx context.Context, id uuid.UUID) (*application.Payment, error) {
	const op = "postgres.(paymentRepository).GetPaymentByID"

	query, args, err := r.db.Builder.
		Select("id", "user_id", "spot_id", "status", "stripe_payment_intent_id", "price_cents", "created_at").
		From("parking_sessions").
		Where(sq.Eq{idColumn: id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d repodto.Payment
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		return nil, fmt.Errorf("%s: query row: %w", op, err)
	}

	return &application.Payment{
		ID:                    d.ID,
		UserID:                d.UserID,
		SpotID:                d.SpotID,
		Status:                d.Status,
		StripePaymentIntentID: d.StripePaymentIntentID,
		PriceCents:            d.PriceCents,
		CreatedAt:             d.CreatedAt,
	}, nil
}

func (r *paymentRepository) UpdatePaymentStatus(ctx context.Context, id uuid.UUID, status string) error {
	const op = "postgres.(paymentRepository).UpdatePaymentStatus"

	query, args, err := r.db.Builder.
		Update("parking_sessions").
		Set("status", status).
		Where(sq.Eq{idColumn: id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	return nil
}

func (r *paymentRepository) AddEvent(ctx context.Context, eventType, eventID string) error {
	const op = "postgres.(paymentRepository).AddEvent"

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

func (r *paymentRepository) GetEvent(ctx context.Context, eventID string) (bool, error) {
	const op = "postgres.(paymentRepository).GetEvent"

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
