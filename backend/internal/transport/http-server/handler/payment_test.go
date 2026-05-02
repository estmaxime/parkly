package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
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

func newPaymentMock(t *testing.T) *mocks.MockPaymentService {
	t.Helper()
	return mocks.NewMockPaymentService(gomock.NewController(t))
}

func TestPaymentHandler_CreatePayment(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newPaymentMock(t)
		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments", `{"amount_cents":1500,"currency":"eur"}`)

		require.NoError(t, h.CreatePayment(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		userID := uuid.New()
		svc := newPaymentMock(t)
		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments", `{}`)
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.CreatePayment(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid parking id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		svc := newPaymentMock(t)
		h := handler.NewPaymentHandler(svc, zap.NewNop())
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

		svc := newPaymentMock(t)
		svc.EXPECT().
			CreatePayment(
				gomock.Any(),
				userID,
				gomock.Cond(func(p *uuid.UUID) bool { return p != nil && *p == parkingID }),
				int64(1500),
				"eur",
			).
			Return(&appdto.CreatePaymentResponse{
				PaymentID:    paymentID,
				IntentID:     "pi_123",
				ClientSecret: "secret",
				EphemeralKey: "eph",
				CustomerID:   "cus_123",
			}, nil)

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
		svc := newPaymentMock(t)
		h := handler.NewPaymentHandler(svc, zap.NewNop())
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
		svc := newPaymentMock(t)
		svc.EXPECT().
			GetPayment(gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrPaymentNotFound("not found"))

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

		svc := newPaymentMock(t)
		svc.EXPECT().GetPayment(gomock.Any(), payment.ID).Return(payment, nil)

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

	t.Run("missing signature returns 400 without calling service", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newPaymentMock(t)
		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments/webhook", `{"type":"test"}`)

		require.NoError(t, h.HandleWebhook(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newPaymentMock(t)
		svc.EXPECT().
			HandleWebhookEvent(gomock.Any(), []byte(`{"type":"test"}`), "sig_123").
			Return(apperrs.ErrInternal("failed", nil))

		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments/webhook", `{"type":"test"}`)
		c.Request().Header.Set("Stripe-Signature", "sig_123")

		require.NoError(t, h.HandleWebhook(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newPaymentMock(t)
		svc.EXPECT().
			HandleWebhookEvent(gomock.Any(), []byte(`{"type":"test"}`), "sig_456").
			Return(nil)

		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments/webhook", `{"type":"test"}`)
		c.Request().Header.Set("Stripe-Signature", "sig_456")

		require.NoError(t, h.HandleWebhook(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// Additional coverage tests
// ---------------------------------------------------------------------------

func TestPaymentHandler_CreatePayment_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		parkingID := uuid.New()

		svc := newPaymentMock(t)
		svc.EXPECT().
			CreatePayment(gomock.Any(), userID, gomock.Any(), int64(1500), "eur").
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/payments", `{"amount_cents":1500,"currency":"eur","parking_id":"`+parkingID.String()+`"}`)
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.CreatePayment(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestPaymentHandler_GetPayment_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		paymentID := uuid.New()

		svc := newPaymentMock(t)
		svc.EXPECT().
			GetPayment(gomock.Any(), paymentID).
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewPaymentHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/payments/"+paymentID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(paymentID.String())

		require.NoError(t, h.GetPayment(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}




// ---------------------------------------------------------------------------
// PAYMENT – bind error paths
// ---------------------------------------------------------------------------

func TestPaymentHandler_GetPayment_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newPaymentMock(t)
	h := handler.NewPaymentHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/payments/"+uuid.New().String(), "")
	require.NoError(t, h.GetPayment(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestPaymentHandler_CreatePayment_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newPaymentMock(t)
	h := handler.NewPaymentHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/payments", `{broken`)
	withAuth(c, uuid.New(), string(entity.UserRoleRegular))
	require.NoError(t, h.CreatePayment(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// payment.go HandleWebhook – io.ReadAll error path
func TestPaymentHandler_HandleWebhook_ReadBodyError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newPaymentMock(t)
	h := handler.NewPaymentHandler(svc, zap.NewNop())

	req := httptest.NewRequest(http.MethodPost, "/webhooks/stripe", &errorReader{})
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Request().Header.Set("Stripe-Signature", "sig_123")

	require.NoError(t, h.HandleWebhook(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// Payment – CreatePayment uuid.Parse path via noopValidator
// ---------------------------------------------------------------------------

func TestPaymentHandler_CreatePayment_InvalidParkingID_NoopValidator(t *testing.T) {
	t.Parallel()
	e := echoWithNoopValidator()
	svc := newPaymentMock(t)
	h := handler.NewPaymentHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/payments", `{"amount_cents":1500,"currency":"eur","parking_id":"bad"}`)
	withAuth(c, uuid.New(), string(entity.UserRoleRegular))
	require.NoError(t, h.CreatePayment(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}


