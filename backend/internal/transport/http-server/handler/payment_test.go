package handler_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func validPaymentDTO(userID uuid.UUID) *appdto.Payment {
	now := time.Now().UTC()
	intentID := "pi_123"
	return &appdto.Payment{
		ID:                    uuid.New(),
		UserID:                userID,
		Status:                string(entity.PaymentStatusPending),
		StripePaymentIntentID: &intentID,
		PriceCents:            1500,
		CreatedAt:             now,
	}
}

func TestPaymentHandler_CreatePayment(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		h := handler.NewPaymentHandler(&mocks.FakePaymentService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments", `{"amount_cents":1500,"currency":"eur"}`)

		require.NoError(t, h.CreatePayment(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		userID := uuid.New()
		h := handler.NewPaymentHandler(&mocks.FakePaymentService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments", `{}`)
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.CreatePayment(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid parking id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		h := handler.NewPaymentHandler(&mocks.FakePaymentService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments", `{"amount_cents":1500,"currency":"eur","parking_id":"bad"}`)
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.CreatePayment(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 201", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		parkingID := uuid.New()
		paymentID := uuid.New()

		svc := &mocks.FakePaymentService{
			CreatePaymentFn: func(_ context.Context, gotUserID uuid.UUID, gotParkingID *uuid.UUID, amountCents int64, currency string) (*appdto.CreatePaymentResponse, error) {
				assert.Equal(t, userID, gotUserID)
				require.NotNil(t, gotParkingID)
				assert.Equal(t, parkingID, *gotParkingID)
				assert.Equal(t, int64(1500), amountCents)
				assert.Equal(t, "eur", currency)
				return &appdto.CreatePaymentResponse{
					PaymentID:    paymentID,
					IntentID:     "pi_123",
					ClientSecret: "secret",
					EphemeralKey: "eph",
					CustomerID:   "cus_123",
				}, nil
			},
		}

		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments", `{"amount_cents":1500,"currency":"eur","parking_id":"`+parkingID.String()+`"}`)
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.CreatePayment(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Contains(t, rec.Body.String(), paymentID.String())
	})
}

func TestPaymentHandler_GetPayment(t *testing.T) {
	t.Parallel()

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		h := handler.NewPaymentHandler(&mocks.FakePaymentService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/payments/bad", "")
		c.SetParamNames("id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.GetPayment(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		paymentID := uuid.New()
		svc := &mocks.FakePaymentService{
			GetPaymentFn: func(_ context.Context, _ uuid.UUID) (*appdto.Payment, error) {
				return nil, apperrs.ErrPaymentNotFound("not found")
			},
		}

		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/payments/"+paymentID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(paymentID.String())

		require.NoError(t, h.GetPayment(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		payment := validPaymentDTO(userID)

		svc := &mocks.FakePaymentService{
			GetPaymentFn: func(_ context.Context, id uuid.UUID) (*appdto.Payment, error) {
				assert.Equal(t, payment.ID, id)
				return payment, nil
			},
		}

		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/payments/"+payment.ID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(payment.ID.String())

		require.NoError(t, h.GetPayment(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestPaymentHandler_HandleWebhook(t *testing.T) {
	t.Parallel()

	t.Run("missing signature returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		h := handler.NewPaymentHandler(&mocks.FakePaymentService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments/webhook", `{"type":"test"}`)

		require.NoError(t, h.HandleWebhook(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := &mocks.FakePaymentService{
			HandleWebhookEventFn: func(_ context.Context, payload []byte, signature string) error {
				assert.Equal(t, `{"type":"test"}`, string(payload))
				assert.Equal(t, "sig_123", signature)
				return apperrs.ErrInternal("failed", nil)
			},
		}

		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments/webhook", `{"type":"test"}`)
		c.Request().Header.Set("Stripe-Signature", "sig_123")

		require.NoError(t, h.HandleWebhook(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		called := false
		svc := &mocks.FakePaymentService{
			HandleWebhookEventFn: func(_ context.Context, payload []byte, signature string) error {
				called = true
				assert.Equal(t, `{"type":"test"}`, string(payload))
				assert.Equal(t, "sig_456", signature)
				return nil
			},
		}

		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments/webhook", `{"type":"test"}`)
		c.Request().Header.Set("Stripe-Signature", "sig_456")

		require.NoError(t, h.HandleWebhook(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.True(t, called)
	})
}
