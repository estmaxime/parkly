package mocks

import (
	"context"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/google/uuid"
)

type FakePaymentService struct {
	CreatePaymentFn      func(ctx context.Context, userID uuid.UUID, parkingID *uuid.UUID, amountCents int64, currency string) (*appdto.CreatePaymentResponse, error)
	GetPaymentFn         func(ctx context.Context, paymentID uuid.UUID) (*appdto.Payment, error)
	HandleWebhookEventFn func(ctx context.Context, payload []byte, signature string) error
}

func (f *FakePaymentService) CreatePayment(ctx context.Context, userID uuid.UUID, parkingID *uuid.UUID, amountCents int64, currency string) (*appdto.CreatePaymentResponse, error) {
	if f.CreatePaymentFn != nil {
		return f.CreatePaymentFn(ctx, userID, parkingID, amountCents, currency)
	}
	return nil, nil
}

func (f *FakePaymentService) GetPayment(ctx context.Context, paymentID uuid.UUID) (*appdto.Payment, error) {
	if f.GetPaymentFn != nil {
		return f.GetPaymentFn(ctx, paymentID)
	}
	return nil, nil
}

func (f *FakePaymentService) HandleWebhookEvent(ctx context.Context, payload []byte, signature string) error {
	if f.HandleWebhookEventFn != nil {
		return f.HandleWebhookEventFn(ctx, payload, signature)
	}
	return nil
}
