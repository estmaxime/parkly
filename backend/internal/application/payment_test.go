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
	"go.uber.org/mock/gomock"
)

func paymentTestUser(t *testing.T) *entity.User {
	t.Helper()
	user, err := entity.NewUser("John", "Doe", "hashed-password", "john@example.com", entity.UserRoleRegular)
	require.NoError(t, err)
	return user
}

type paymentDeps struct {
	gateway  *mocks.MockService
	users    *mocks.MockUserPaymentRepository
	payments *mocks.MockPaymentRepository
	svc      *application.PaymentService
}

func newPaymentDeps(t *testing.T) *paymentDeps {
	t.Helper()
	ctrl := gomock.NewController(t)
	gateway := mocks.NewMockService(ctrl)
	users := mocks.NewMockUserPaymentRepository(ctrl)
	payments := mocks.NewMockPaymentRepository(ctrl)
	return &paymentDeps{
		gateway:  gateway,
		users:    users,
		payments: payments,
		svc:      application.NewPaymentService(gateway, users, payments),
	}
}

func TestPaymentService_CreatePayment(t *testing.T) {
	t.Parallel()

	t.Run("creates customer when missing and persists payment", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)
		user := paymentTestUser(t)
		userID := user.ID.UUID()
		parkingID := uuid.New()

		gomock.InOrder(
			d.users.EXPECT().GetByID(gomock.Any(), entity.UserID(userID)).Return(user, nil),
			d.gateway.EXPECT().
				CreateCustomer(gomock.Any(), user.Email, userID.String()).
				Return("cus_new", nil),
			d.users.EXPECT().UpdateStripeID(gomock.Any(), entity.UserID(userID), "cus_new").Return(nil),
			d.gateway.EXPECT().
				CreatePaymentIntent(gomock.Any(), "cus_new", int64(1500), "eur").
				Return(&pkgpayment.CreatePaymentResult{
					IntentID:     "pi_123",
					ClientSecret: "secret",
					EphemeralKey: "eph",
					CustomerID:   "cus_new",
				}, nil),
			d.payments.EXPECT().
				CreatePayment(gomock.Any(), gomock.Cond(func(p *appdto.Payment) bool {
					return p.UserID == userID &&
						p.SpotID != nil && *p.SpotID == parkingID &&
						p.Status == string(entity.PaymentStatusPending) &&
						p.StripePaymentIntentID != nil && *p.StripePaymentIntentID == "pi_123" &&
						p.PriceCents == 1500 && !p.CreatedAt.IsZero()
				})).
				Return(nil),
		)

		result, err := d.svc.CreatePayment(context.Background(), userID, &parkingID, 1500, "eur")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, "pi_123", result.IntentID)
		assert.Equal(t, "secret", result.ClientSecret)
		assert.Equal(t, "eph", result.EphemeralKey)
		assert.Equal(t, "cus_new", result.CustomerID)
	})

	t.Run("uses existing stripe customer when present", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)
		user := paymentTestUser(t)
		userID := user.ID.UUID()
		existingCustomerID := "cus_existing"
		user.StripeCustomerID = &existingCustomerID

		d.users.EXPECT().GetByID(gomock.Any(), entity.UserID(userID)).Return(user, nil)
		// CreateCustomer / UpdateStripeID must NOT be called
		d.gateway.EXPECT().
			CreatePaymentIntent(gomock.Any(), existingCustomerID, int64(900), "usd").
			Return(&pkgpayment.CreatePaymentResult{
				IntentID:     "pi_456",
				ClientSecret: "secret2",
				EphemeralKey: "eph2",
				CustomerID:   existingCustomerID,
			}, nil)
		d.payments.EXPECT().CreatePayment(gomock.Any(), gomock.Any()).Return(nil)

		result, err := d.svc.CreatePayment(context.Background(), userID, nil, 900, "usd")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, existingCustomerID, result.CustomerID)
	})

	t.Run("invalid amount returns validation error before any external call", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)

		_, err := d.svc.CreatePayment(context.Background(), uuid.New(), nil, 0, "eur")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
		assert.Equal(t, "payment amount must be positive", appErr.Message)
	})

	t.Run("missing currency returns validation error", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)

		_, err := d.svc.CreatePayment(context.Background(), uuid.New(), nil, 100, "")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("gateway create customer error returns internal error and skips persistence", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)
		user := paymentTestUser(t)
		userID := user.ID.UUID()

		d.users.EXPECT().GetByID(gomock.Any(), entity.UserID(userID)).Return(user, nil)
		d.gateway.EXPECT().
			CreateCustomer(gomock.Any(), gomock.Any(), gomock.Any()).
			Return("", errors.New("stripe down"))

		_, err := d.svc.CreatePayment(context.Background(), userID, nil, 1000, "eur")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInternal)
	})
}

func TestPaymentService_GetPayment(t *testing.T) {
	t.Parallel()

	t.Run("success returns payment", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)
		paymentID := uuid.New()
		expected := &appdto.Payment{
			ID:         paymentID,
			UserID:     uuid.New(),
			Status:     string(entity.PaymentStatusPending),
			PriceCents: 2000,
			CreatedAt:  time.Now(),
		}

		d.payments.EXPECT().GetPaymentByID(gomock.Any(), paymentID).Return(expected, nil)

		result, err := d.svc.GetPayment(context.Background(), paymentID)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("not found maps to PaymentNotFound app error", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)

		d.payments.EXPECT().
			GetPaymentByID(gomock.Any(), gomock.Any()).
			Return(nil, repoerrs.ErrPaymentNotFound)

		_, err := d.svc.GetPayment(context.Background(), uuid.New())
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorPaymentNotFound)
	})

	t.Run("unknown repo error maps to internal", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)

		d.payments.EXPECT().GetPaymentByID(gomock.Any(), gomock.Any()).Return(nil, errors.New("db down"))

		_, err := d.svc.GetPayment(context.Background(), uuid.New())
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInternal)
	})
}

func TestPaymentService_HandleWebhookEvent(t *testing.T) {
	t.Parallel()

	t.Run("duplicate event is ignored without status change", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)

		d.gateway.EXPECT().
			ParseWebhookEvent([]byte("payload"), "sig").
			Return(&pkgpayment.WebhookEvent{
				ID:       "evt_1",
				Type:     stripepkg.EventPaymentIntentSucceeded,
				IntentID: "pi_123",
			}, nil)
		d.payments.EXPECT().GetEvent(gomock.Any(), "evt_1").Return(true, nil)
		// no AddEvent / ChangeStatus expectations

		err := d.svc.HandleWebhookEvent(context.Background(), []byte("payload"), "sig")
		require.NoError(t, err)
	})

	t.Run("succeeded event records event and marks payment paid", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)
		paymentID := uuid.New()

		gomock.InOrder(
			d.gateway.EXPECT().
				ParseWebhookEvent(gomock.Any(), gomock.Any()).
				Return(&pkgpayment.WebhookEvent{
					ID:       "evt_2",
					Type:     stripepkg.EventPaymentIntentSucceeded,
					IntentID: "pi_success",
				}, nil),
			d.payments.EXPECT().GetEvent(gomock.Any(), "evt_2").Return(false, nil),
			d.payments.EXPECT().
				AddEvent(gomock.Any(), stripepkg.EventPaymentIntentSucceeded, "evt_2").
				Return(nil),
			d.payments.EXPECT().
				GetByStripePaymentIntentID(gomock.Any(), "pi_success").
				Return(&appdto.Payment{ID: paymentID}, nil),
			d.payments.EXPECT().
				ChangeStatus(gomock.Any(), paymentID, entity.PaymentStatusPaid).
				Return(nil),
		)

		err := d.svc.HandleWebhookEvent(context.Background(), []byte("payload"), "sig")
		require.NoError(t, err)
	})

	t.Run("failed event marks payment failed", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)
		paymentID := uuid.New()

		d.gateway.EXPECT().
			ParseWebhookEvent(gomock.Any(), gomock.Any()).
			Return(&pkgpayment.WebhookEvent{
				ID:       "evt_3",
				Type:     stripepkg.EventPaymentIntentPaymentFailed,
				IntentID: "pi_failed",
			}, nil)
		d.payments.EXPECT().GetEvent(gomock.Any(), "evt_3").Return(false, nil)
		d.payments.EXPECT().AddEvent(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
		d.payments.EXPECT().
			GetByStripePaymentIntentID(gomock.Any(), "pi_failed").
			Return(&appdto.Payment{ID: paymentID}, nil)
		d.payments.EXPECT().
			ChangeStatus(gomock.Any(), paymentID, entity.PaymentStatusFailed).
			Return(nil)

		require.NoError(t, d.svc.HandleWebhookEvent(context.Background(), []byte("p"), "s"))
	})

	t.Run("invalid webhook signature returns validation error", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)

		d.gateway.EXPECT().
			ParseWebhookEvent(gomock.Any(), gomock.Any()).
			Return(nil, errors.New("bad signature"))

		err := d.svc.HandleWebhookEvent(context.Background(), []byte("payload"), "sig")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("unknown event type is acknowledged but does not change status", func(t *testing.T) {
		t.Parallel()
		d := newPaymentDeps(t)

		d.gateway.EXPECT().
			ParseWebhookEvent(gomock.Any(), gomock.Any()).
			Return(&pkgpayment.WebhookEvent{
				ID:       "evt_x",
				Type:     "unknown.event",
				IntentID: "pi_x",
			}, nil)
		d.payments.EXPECT().GetEvent(gomock.Any(), "evt_x").Return(false, nil)
		d.payments.EXPECT().AddEvent(gomock.Any(), "unknown.event", "evt_x").Return(nil)
		d.payments.EXPECT().
			GetByStripePaymentIntentID(gomock.Any(), "pi_x").
			Return(&appdto.Payment{ID: uuid.New()}, nil)
		// no ChangeStatus expected

		require.NoError(t, d.svc.HandleWebhookEvent(context.Background(), []byte("p"), "s"))
	})
}
