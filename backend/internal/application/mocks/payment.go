package mocks

import (
	"context"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	pkgpayment "github.com/PureTeamLead/parkly/pkg/payment"
	"github.com/google/uuid"
)

type FakePaymentGateway struct {
	CreateCustomerFn      func(ctx context.Context, email, userID string) (string, error)
	CreatePaymentIntentFn func(ctx context.Context, customerID string, amountCents int64, currency string) (*pkgpayment.CreatePaymentResult, error)
	ParseWebhookEventFn   func(payload []byte, signature string) (*pkgpayment.WebhookEvent, error)
	TestConnectionFn      func(ctx context.Context) error
}

func (f *FakePaymentGateway) CreateCustomer(ctx context.Context, email, userID string) (string, error) {
	if f.CreateCustomerFn != nil {
		return f.CreateCustomerFn(ctx, email, userID)
	}
	return "", nil
}

func (f *FakePaymentGateway) CreatePaymentIntent(ctx context.Context, customerID string, amountCents int64, currency string) (*pkgpayment.CreatePaymentResult, error) {
	if f.CreatePaymentIntentFn != nil {
		return f.CreatePaymentIntentFn(ctx, customerID, amountCents, currency)
	}
	return nil, nil
}

func (f *FakePaymentGateway) ParseWebhookEvent(payload []byte, signature string) (*pkgpayment.WebhookEvent, error) {
	if f.ParseWebhookEventFn != nil {
		return f.ParseWebhookEventFn(payload, signature)
	}
	return nil, nil
}

func (f *FakePaymentGateway) TestConnection(ctx context.Context) error {
	if f.TestConnectionFn != nil {
		return f.TestConnectionFn(ctx)
	}
	return nil
}

type FakeUserPaymentRepo struct {
	GetByIDFn        func(ctx context.Context, userID entity.UserID) (*entity.User, error)
	UpdateStripeIDFn func(ctx context.Context, userID entity.UserID, customerID string) error
}

func (f *FakeUserPaymentRepo) GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error) {
	if f.GetByIDFn != nil {
		return f.GetByIDFn(ctx, userID)
	}
	return nil, nil
}

func (f *FakeUserPaymentRepo) UpdateStripeID(ctx context.Context, userID entity.UserID, customerID string) error {
	if f.UpdateStripeIDFn != nil {
		return f.UpdateStripeIDFn(ctx, userID, customerID)
	}
	return nil
}

type FakePaymentRepo struct {
	CreatePaymentFn              func(ctx context.Context, payment *appdto.Payment) error
	GetPaymentByIDFn             func(ctx context.Context, id uuid.UUID) (*appdto.Payment, error)
	GetByParkingIDFn             func(ctx context.Context, parkingID uuid.UUID) ([]*appdto.Payment, error)
	GetByUserIDFn                func(ctx context.Context, userID uuid.UUID) ([]*appdto.Payment, error)
	GetByStripePaymentIntentIDFn func(ctx context.Context, intentID string) (*appdto.Payment, error)
	ChangeStatusFn               func(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) error
	AddEventFn                   func(ctx context.Context, eventType string, eventID string) error
	GetEventFn                   func(ctx context.Context, eventID string) (bool, error)
}

func (f *FakePaymentRepo) CreatePayment(ctx context.Context, payment *appdto.Payment) error {
	if f.CreatePaymentFn != nil {
		return f.CreatePaymentFn(ctx, payment)
	}
	return nil
}

func (f *FakePaymentRepo) GetPaymentByID(ctx context.Context, id uuid.UUID) (*appdto.Payment, error) {
	if f.GetPaymentByIDFn != nil {
		return f.GetPaymentByIDFn(ctx, id)
	}
	return nil, nil
}

func (f *FakePaymentRepo) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*appdto.Payment, error) {
	if f.GetByParkingIDFn != nil {
		return f.GetByParkingIDFn(ctx, parkingID)
	}
	return nil, nil
}

func (f *FakePaymentRepo) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*appdto.Payment, error) {
	if f.GetByUserIDFn != nil {
		return f.GetByUserIDFn(ctx, userID)
	}
	return nil, nil
}

func (f *FakePaymentRepo) GetByStripePaymentIntentID(ctx context.Context, intentID string) (*appdto.Payment, error) {
	if f.GetByStripePaymentIntentIDFn != nil {
		return f.GetByStripePaymentIntentIDFn(ctx, intentID)
	}
	return nil, nil
}

func (f *FakePaymentRepo) ChangeStatus(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) error {
	if f.ChangeStatusFn != nil {
		return f.ChangeStatusFn(ctx, id, status)
	}
	return nil
}

func (f *FakePaymentRepo) AddEvent(ctx context.Context, eventType string, eventID string) error {
	if f.AddEventFn != nil {
		return f.AddEventFn(ctx, eventType, eventID)
	}
	return nil
}

func (f *FakePaymentRepo) GetEvent(ctx context.Context, eventID string) (bool, error) {
	if f.GetEventFn != nil {
		return f.GetEventFn(ctx, eventID)
	}
	return false, nil
}
