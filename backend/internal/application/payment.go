package application

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	pkgpayment "github.com/PureTeamLead/parkly/pkg/payment"
	stripepkg "github.com/PureTeamLead/parkly/pkg/payment/stripe"
	"github.com/google/uuid"
)

type UserPaymentRepository interface {
	GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error)
	UpdateStripeID(ctx context.Context, userID entity.UserID, customerID string) error
}

type PaymentRepository interface {
	CreatePayment(ctx context.Context, payment *appdto.Payment) error
	GetPaymentByID(ctx context.Context, id uuid.UUID) (*appdto.Payment, error)
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*appdto.Payment, error)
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

func (s *PaymentService) CreatePayment(ctx context.Context, userID uuid.UUID, parkingID *uuid.UUID, amountCents int64, currency string) (*appdto.CreatePaymentResponse, error) {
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

	result, err := s.gateway.CreatePaymentIntent(ctx, customerID, amountCents, currency)
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: create payment intent", op), err)
	}

	record := &appdto.Payment{
		ID:                    uuid.New(),
		UserID:                userID,
		SpotID:                parkingID,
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
		log.Println("webhook event does not have intent id", event.ID)
		return nil
	}

	payment, err := s.payments.GetByStripePaymentIntentID(ctx, event.IntentID)
	if err != nil {
		if errors.Is(err, repoerrs.ErrPaymentNotFound) {
			log.Println("payment not found for intent id", event.IntentID)
			return nil
		}
		return errs.ErrInternal("failed to retrieve payment by intent id", err)
	}

	log.Println("handling webhook event", event.Type, "for payment", payment.ID)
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
