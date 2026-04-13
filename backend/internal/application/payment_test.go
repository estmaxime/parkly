package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/application/mocks"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	pkgpayment "github.com/PureTeamLead/parkly/pkg/payment"
	stripepkg "github.com/PureTeamLead/parkly/pkg/payment/stripe"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func paymentTestUser(t *testing.T) *entity.User {
	t.Helper()
	user, err := entity.NewUser("John", "Doe", "hashed-password", "john@example.com", entity.UserRoleRegular)
	require.NoError(t, err)
	return user
}

func newPaymentService(gateway *mocks.FakePaymentGateway, users *mocks.FakeUserPaymentRepo, payments *mocks.FakePaymentRepo) *application.PaymentService {
	return application.NewPaymentService(gateway, users, payments)
}

func TestPaymentService_CreatePayment(t *testing.T) {
	t.Parallel()

	t.Run("creates customer when missing and persists payment", func(t *testing.T) {
		t.Parallel()

		user := paymentTestUser(t)
		userID := user.ID.UUID()
		parkingID := uuid.New()
		createCustomerCalled := false
		updateStripeCalled := false
		createIntentCalled := false
		createPaymentCalled := false

		users := &mocks.FakeUserPaymentRepo{
			GetByIDFn: func(_ context.Context, id entity.UserID) (*entity.User, error) {
				assert.Equal(t, userID, id.UUID())
				return user, nil
			},
			UpdateStripeIDFn: func(_ context.Context, id entity.UserID, customerID string) error {
				updateStripeCalled = true
				assert.Equal(t, userID, id.UUID())
				assert.Equal(t, "cus_new", customerID)
				return nil
			},
		}
		gateway := &mocks.FakePaymentGateway{
			CreateCustomerFn: func(_ context.Context, email, rawUserID string) (string, error) {
				createCustomerCalled = true
				assert.Equal(t, user.Email, email)
				assert.Equal(t, userID.String(), rawUserID)
				return "cus_new", nil
			},
			CreatePaymentIntentFn: func(_ context.Context, customerID string, amountCents int64, currency string) (*pkgpayment.CreatePaymentResult, error) {
				createIntentCalled = true
				assert.Equal(t, "cus_new", customerID)
				assert.Equal(t, int64(1500), amountCents)
				assert.Equal(t, "eur", currency)
				return &pkgpayment.CreatePaymentResult{
					IntentID:     "pi_123",
					ClientSecret: "secret",
					EphemeralKey: "eph",
					CustomerID:   "cus_new",
				}, nil
			},
		}
		payments := &mocks.FakePaymentRepo{
			CreatePaymentFn: func(_ context.Context, payment *appdto.Payment) error {
				createPaymentCalled = true
				require.NotNil(t, payment)
				assert.Equal(t, userID, payment.UserID)
				require.NotNil(t, payment.SpotID)
				assert.Equal(t, parkingID, *payment.SpotID)
				assert.Equal(t, string(entity.PaymentStatusPending), payment.Status)
				require.NotNil(t, payment.StripePaymentIntentID)
				assert.Equal(t, "pi_123", *payment.StripePaymentIntentID)
				assert.Equal(t, int64(1500), payment.PriceCents)
				assert.False(t, payment.CreatedAt.IsZero())
				return nil
			},
		}

		result, err := newPaymentService(gateway, users, payments).
			CreatePayment(context.Background(), userID, &parkingID, 1500, "eur")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.True(t, createCustomerCalled)
		assert.True(t, updateStripeCalled)
		assert.True(t, createIntentCalled)
		assert.True(t, createPaymentCalled)
		assert.Equal(t, "pi_123", result.IntentID)
		assert.Equal(t, "secret", result.ClientSecret)
		assert.Equal(t, "eph", result.EphemeralKey)
		assert.Equal(t, "cus_new", result.CustomerID)
	})

	t.Run("uses existing stripe customer when present", func(t *testing.T) {
		t.Parallel()

		user := paymentTestUser(t)
		userID := user.ID.UUID()
		existingCustomerID := "cus_existing"
		user.StripeCustomerID = &existingCustomerID
		createCustomerCalled := false

		users := &mocks.FakeUserPaymentRepo{
			GetByIDFn: func(_ context.Context, _ entity.UserID) (*entity.User, error) {
				return user, nil
			},
			UpdateStripeIDFn: func(_ context.Context, _ entity.UserID, _ string) error {
				t.Fatal("UpdateStripeID should not be called when customer already exists")
				return nil
			},
		}
		gateway := &mocks.FakePaymentGateway{
			CreateCustomerFn: func(_ context.Context, _, _ string) (string, error) {
				createCustomerCalled = true
				return "", nil
			},
			CreatePaymentIntentFn: func(_ context.Context, customerID string, amountCents int64, currency string) (*pkgpayment.CreatePaymentResult, error) {
				assert.Equal(t, existingCustomerID, customerID)
				assert.Equal(t, int64(900), amountCents)
				assert.Equal(t, "usd", currency)
				return &pkgpayment.CreatePaymentResult{
					IntentID:     "pi_456",
					ClientSecret: "secret2",
					EphemeralKey: "eph2",
					CustomerID:   existingCustomerID,
				}, nil
			},
		}

		result, err := newPaymentService(gateway, users, &mocks.FakePaymentRepo{}).
			CreatePayment(context.Background(), userID, nil, 900, "usd")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.False(t, createCustomerCalled)
		assert.Equal(t, existingCustomerID, result.CustomerID)
	})

	t.Run("invalid amount returns validation error", func(t *testing.T) {
		t.Parallel()

		_, err := newPaymentService(&mocks.FakePaymentGateway{}, &mocks.FakeUserPaymentRepo{}, &mocks.FakePaymentRepo{}).
			CreatePayment(context.Background(), uuid.New(), nil, 0, "eur")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
		assert.Equal(t, "payment amount must be positive", appErr.Message)
	})
}

func TestPaymentService_GetPayment(t *testing.T) {
	t.Parallel()

	t.Run("success returns payment", func(t *testing.T) {
		t.Parallel()

		paymentID := uuid.New()
		expected := &appdto.Payment{
			ID:         paymentID,
			UserID:     uuid.New(),
			Status:     string(entity.PaymentStatusPending),
			PriceCents: 2000,
			CreatedAt:  time.Now(),
		}
		payments := &mocks.FakePaymentRepo{
			GetPaymentByIDFn: func(_ context.Context, id uuid.UUID) (*appdto.Payment, error) {
				assert.Equal(t, paymentID, id)
				return expected, nil
			},
		}

		result, err := newPaymentService(&mocks.FakePaymentGateway{}, &mocks.FakeUserPaymentRepo{}, payments).
			GetPayment(context.Background(), paymentID)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("not found maps to app error", func(t *testing.T) {
		t.Parallel()

		payments := &mocks.FakePaymentRepo{
			GetPaymentByIDFn: func(_ context.Context, _ uuid.UUID) (*appdto.Payment, error) {
				return nil, repoerrs.ErrPaymentNotFound
			},
		}

		_, err := newPaymentService(&mocks.FakePaymentGateway{}, &mocks.FakeUserPaymentRepo{}, payments).
			GetPayment(context.Background(), uuid.New())
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorPaymentNotFound)
	})
}

func TestPaymentService_HandleWebhookEvent(t *testing.T) {
	t.Parallel()

	t.Run("duplicate event is ignored", func(t *testing.T) {
		t.Parallel()

		addEventCalled := false
		changeStatusCalled := false
		gateway := &mocks.FakePaymentGateway{
			ParseWebhookEventFn: func(payload []byte, signature string) (*pkgpayment.WebhookEvent, error) {
				assert.Equal(t, []byte("payload"), payload)
				assert.Equal(t, "sig", signature)
				return &pkgpayment.WebhookEvent{
					ID:       "evt_1",
					Type:     stripepkg.EventPaymentIntentSucceeded,
					IntentID: "pi_123",
				}, nil
			},
		}
		payments := &mocks.FakePaymentRepo{
			GetEventFn: func(_ context.Context, eventID string) (bool, error) {
				assert.Equal(t, "evt_1", eventID)
				return true, nil
			},
			AddEventFn: func(_ context.Context, _, _ string) error {
				addEventCalled = true
				return nil
			},
			ChangeStatusFn: func(_ context.Context, _ uuid.UUID, _ entity.PaymentStatus) error {
				changeStatusCalled = true
				return nil
			},
		}

		err := newPaymentService(gateway, &mocks.FakeUserPaymentRepo{}, payments).
			HandleWebhookEvent(context.Background(), []byte("payload"), "sig")
		require.NoError(t, err)
		assert.False(t, addEventCalled)
		assert.False(t, changeStatusCalled)
	})

	t.Run("succeeded event records event and marks payment paid", func(t *testing.T) {
		t.Parallel()

		paymentID := uuid.New()
		addEventCalled := false
		changeStatusCalled := false
		gateway := &mocks.FakePaymentGateway{
			ParseWebhookEventFn: func(_ []byte, _ string) (*pkgpayment.WebhookEvent, error) {
				return &pkgpayment.WebhookEvent{
					ID:       "evt_2",
					Type:     stripepkg.EventPaymentIntentSucceeded,
					IntentID: "pi_success",
				}, nil
			},
		}
		payments := &mocks.FakePaymentRepo{
			GetEventFn: func(_ context.Context, eventID string) (bool, error) {
				assert.Equal(t, "evt_2", eventID)
				return false, nil
			},
			AddEventFn: func(_ context.Context, eventType, eventID string) error {
				addEventCalled = true
				assert.Equal(t, stripepkg.EventPaymentIntentSucceeded, eventType)
				assert.Equal(t, "evt_2", eventID)
				return nil
			},
			GetByStripePaymentIntentIDFn: func(_ context.Context, intentID string) (*appdto.Payment, error) {
				assert.Equal(t, "pi_success", intentID)
				return &appdto.Payment{ID: paymentID}, nil
			},
			ChangeStatusFn: func(_ context.Context, id uuid.UUID, status entity.PaymentStatus) error {
				changeStatusCalled = true
				assert.Equal(t, paymentID, id)
				assert.Equal(t, entity.PaymentStatusPaid, status)
				return nil
			},
		}

		err := newPaymentService(gateway, &mocks.FakeUserPaymentRepo{}, payments).
			HandleWebhookEvent(context.Background(), []byte("payload"), "sig")
		require.NoError(t, err)
		assert.True(t, addEventCalled)
		assert.True(t, changeStatusCalled)
	})

	t.Run("invalid webhook signature returns validation error", func(t *testing.T) {
		t.Parallel()

		gateway := &mocks.FakePaymentGateway{
			ParseWebhookEventFn: func(_ []byte, _ string) (*pkgpayment.WebhookEvent, error) {
				return nil, errors.New("bad signature")
			},
		}

		err := newPaymentService(gateway, &mocks.FakeUserPaymentRepo{}, &mocks.FakePaymentRepo{}).
			HandleWebhookEvent(context.Background(), []byte("payload"), "sig")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}
