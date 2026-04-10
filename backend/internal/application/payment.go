package application

import (
	"context"
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/pkg/payment"
	"github.com/google/uuid"
)

type Payment struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	SpotID                *uuid.UUID
	Status                string
	StripePaymentIntentID *string
	PriceCents            int64
	CreatedAt             time.Time
}

type CustomerRepository interface {
	SaveCustomer(ctx context.Context, userID, customerID string) error
	GetCustomerByID(ctx context.Context, userID string) (string, error)
}

type PaymentEventRepository interface {
	AddEvent(ctx context.Context, eventType string, eventID string) error
	GetEvent(ctx context.Context, eventID string) (bool, error)
}

type PaymentRepository interface {
	CreatePayment(ctx context.Context, payment *Payment) error
	GetPaymentByID(ctx context.Context, id uuid.UUID) (*Payment, error)
	UpdatePaymentStatus(ctx context.Context, id uuid.UUID, status string) error
}

type PaymentService struct {
	gateway      payment.Service
	customers    CustomerRepository
	payments     PaymentRepository
	paymentEvent PaymentEventRepository
}

func NewPaymentService(gateway payment.Service, customers CustomerRepository, payments PaymentRepository, paymentEvent PaymentEventRepository) *PaymentService {
	return &PaymentService{
		gateway:      gateway,
		customers:    customers,
		payments:     payments,
		paymentEvent: paymentEvent,
	}
}

func (s *PaymentService) SaveCustomer(ctx context.Context, userID uuid.UUID, customerID string) error {
	if customerID == "" {
		return errs.ErrValidationFailed("customer id must not be empty")
	}
	if err := s.customers.SaveCustomer(ctx, userID.String(), customerID); err != nil {
		return errs.ErrInternal("failed to save stripe customer", err)
	}
	return nil
}

func (s *PaymentService) CreatePayment(ctx context.Context, userID uuid.UUID, spotID *uuid.UUID, amountCents int64, currency string) (*Payment, string, error) {
	if amountCents <= 0 {
		return nil, "", errs.ErrValidationFailed("payment amount must be greater than zero")
	}
	if currency == "" {
		return nil, "", errs.ErrValidationFailed("currency must not be empty")
	}

	intentID, err := s.gateway.CreatePaymentIntent(float64(amountCents), currency)
	if err != nil {
		return nil, "", errs.ErrInternal("failed to create payment intent", err)
	}

	status := "pending"
	now := time.Now()
	paymentRecord := &Payment{
		ID:                    uuid.New(),
		UserID:                userID,
		SpotID:                spotID,
		Status:                status,
		StripePaymentIntentID: &intentID,
		PriceCents:            amountCents,
		CreatedAt:             now,
	}

	if err = s.payments.CreatePayment(ctx, paymentRecord); err != nil {
		return nil, "", errs.ErrInternal("failed to persist payment", err)
	}

	return paymentRecord, intentID, nil
}

func (s *PaymentService) GetPayment(ctx context.Context, paymentID uuid.UUID) (*Payment, error) {
	p, err := s.payments.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return nil, errs.ErrInternal("failed to load payment", err)
	}
	return p, nil
}

func (s *PaymentService) SyncPaymentStatus(ctx context.Context, paymentID uuid.UUID) (string, error) {
	p, err := s.payments.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return "", errs.ErrInternal("failed to load payment", err)
	}
	if p.StripePaymentIntentID == nil || *p.StripePaymentIntentID == "" {
		return "", errs.ErrValidationFailed("payment does not have a stripe payment intent id")
	}

	status, err := s.gateway.GetPaymentStatus(*p.StripePaymentIntentID)
	if err != nil {
		return "", errs.ErrInternal("failed to read payment status from gateway", err)
	}
	if status != p.Status {
		if err = s.payments.UpdatePaymentStatus(ctx, paymentID, status); err != nil {
			return "", errs.ErrInternal("failed to update payment status", err)
		}
	}

	return status, nil
}

func (s *PaymentService) RecordWebhookEvent(ctx context.Context, eventType, eventID string) (bool, error) {
	if eventType == "" || eventID == "" {
		return false, errs.ErrValidationFailed("event_type and event_id are required")
	}

	seen, err := s.paymentEvent.GetEvent(ctx, eventID)
	if err != nil {
		return false, errs.ErrInternal("failed to check webhook dedupe state", err)
	}
	if seen {
		return false, nil
	}

	if err = s.paymentEvent.AddEvent(ctx, eventType, eventID); err != nil {
		return false, errs.ErrInternal(fmt.Sprintf("failed to store webhook event %s", eventID), err)
	}
	return true, nil
}
