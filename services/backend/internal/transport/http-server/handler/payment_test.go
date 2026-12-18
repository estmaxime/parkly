package handler

import (
	"io"
	"net/http"
	"testing"
	"time"

	appdto "github.com/estmaxime/parkly/internal/application/dto"
	apperrs "github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/estmaxime/parkly/mocks/handler"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestPaymentHandlerCreatePayment(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	paymentID := uuid.New()
	created := &appdto.CreatePaymentResponse{
		PaymentID:    paymentID,
		IntentID:     "pi_123",
		ClientSecret: "secret",
		EphemeralKey: "ek",
		CustomerID:   "cus_123",
	}
	testCases := []struct {
		name       string
		body       string
		authUserID *uuid.UUID
		setup      func(*handlermocks.MockPaymentService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "missing authentication",
			body:       `{"booking_id":"` + bookingID.String() + `","currency":"EUR"}`,
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing authentication",
		},
		{
			name:       "missing booking id",
			body:       `{"amount_cents":1200,"currency":"EUR"}`,
			authUserID: &userID,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name:       "invalid booking id",
			body:       `{"currency":"EUR","booking_id":"not-a-uuid"}`,
			authUserID: &userID,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name:       "not the booker",
			body:       `{"currency":"EUR","booking_id":"` + bookingID.String() + `"}`,
			authUserID: &userID,
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					CreatePayment(gomock.Any(), userID, bookingID, "EUR").
					Return(nil, apperrs.ErrNotOwner("only the driver who made the booking can pay for it"))
			},
			wantStatus: http.StatusForbidden,
			wantMsg:    "only the driver who made the booking can pay for it",
		},
		{
			name:       "service error",
			body:       `{"currency":"usd","booking_id":"` + bookingID.String() + `"}`,
			authUserID: &userID,
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					CreatePayment(gomock.Any(), userID, bookingID, "usd").
					Return(nil, apperrs.ErrValidationFailed("only EUR payments are supported"))
			},
			wantStatus: http.StatusBadRequest,
			wantMsg:    "only EUR payments are supported",
		},
		{
			// amount_cents and parking_id are still accepted but never reach the service.
			name:       "success ignores client amount and parking",
			body:       `{"amount_cents":1,"currency":"EUR","parking_id":"` + parkingID.String() + `","booking_id":"` + bookingID.String() + `"}`,
			authUserID: &userID,
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().CreatePayment(gomock.Any(), userID, bookingID, "EUR").Return(created, nil)
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "payment created",
		},
		{
			name:       "success with booking id only",
			body:       `{"booking_id":"` + bookingID.String() + `"}`,
			authUserID: &userID,
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().CreatePayment(gomock.Any(), userID, bookingID, "").Return(created, nil)
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "payment created",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockPaymentService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, http.MethodPost, "/payments", testCase.body)
			if testCase.authUserID != nil {
				withUser(c, *testCase.authUserID, "regular")
			}
			h := NewPaymentHandler(svc, zap.NewNop())
			if err := h.CreatePayment(c); err != nil {
				t.Fatalf("CreatePayment: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestPaymentHandlerGetPayment(t *testing.T) {
	t.Parallel()
	paymentID := uuid.New()
	userID := uuid.New()
	adminID := uuid.New()
	intentID := "pi_123"
	payment := &appdto.Payment{
		ID:                    paymentID,
		UserID:                userID,
		Status:                "paid",
		StripePaymentIntentID: &intentID,
		PriceCents:            1200,
		CreatedAt:             time.Unix(100, 0),
	}
	testCases := []struct {
		name       string
		id         string
		authUserID *uuid.UUID
		role       string
		setup      func(*handlermocks.MockPaymentService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "missing authentication",
			id:         paymentID.String(),
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing authentication",
		},
		{
			name:       "invalid id",
			id:         "not-a-uuid",
			authUserID: &userID,
			role:       string(entity.UserRoleRegular),
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name:       "not found",
			id:         paymentID.String(),
			authUserID: &userID,
			role:       string(entity.UserRoleRegular),
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					GetPayment(gomock.Any(), paymentID, userID, string(entity.UserRoleRegular)).
					Return(nil, apperrs.ErrPaymentNotFound("payment missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "payment missing",
		},
		{
			name:       "another user's payment",
			id:         paymentID.String(),
			authUserID: &userID,
			role:       string(entity.UserRoleRegular),
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					GetPayment(gomock.Any(), paymentID, userID, string(entity.UserRoleRegular)).
					Return(nil, apperrs.ErrNotOwner("only the user who made the payment or an admin can read it"))
			},
			wantStatus: http.StatusForbidden,
			wantMsg:    "only the user who made the payment or an admin can read it",
		},
		{
			name:       "payer",
			id:         paymentID.String(),
			authUserID: &userID,
			role:       string(entity.UserRoleRegular),
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					GetPayment(gomock.Any(), paymentID, userID, string(entity.UserRoleRegular)).
					Return(payment, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "payment fetched",
		},
		{
			name:       "admin",
			id:         paymentID.String(),
			authUserID: &adminID,
			role:       string(entity.AdminRole),
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					GetPayment(gomock.Any(), paymentID, adminID, string(entity.AdminRole)).
					Return(payment, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "payment fetched",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockPaymentService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, http.MethodGet, "/payments/"+testCase.id, "")
			setPathParam(c, "id", testCase.id)

			if testCase.authUserID != nil {
				withUser(c, *testCase.authUserID, testCase.role)
			}
			h := NewPaymentHandler(svc, zap.NewNop())
			if err := h.GetPayment(c); err != nil {
				t.Fatalf("GetPayment: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestPaymentHandlerHandleWebhook(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		body       string
		signature  string
		setup      func(*handlermocks.MockPaymentService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "missing signature",
			body:       `{"id":"evt_123"}`,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "missing Stripe-Signature header",
		},
		{
			name:      "service error",
			body:      `{"id":"evt_123"}`,
			signature: "sig",
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					HandleWebhookEvent(gomock.Any(), []byte(`{"id":"evt_123"}`), "sig").
					Return(apperrs.ErrInvalidInput("bad webhook", nil))
			},
			wantStatus: http.StatusBadRequest,
			wantMsg:    "bad webhook",
		},
		{
			name:      "success",
			body:      `{"id":"evt_123"}`,
			signature: "sig",
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					HandleWebhookEvent(gomock.Any(), []byte(`{"id":"evt_123"}`), "sig").
					Return(nil)
			},
			wantStatus: http.StatusOK,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockPaymentService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, http.MethodPost, "/payments/webhook", testCase.body)
			if testCase.signature != "" {
				c.Request().Header.Set("Stripe-Signature", testCase.signature)
			}
			h := NewPaymentHandler(svc, zap.NewNop())
			if err := h.HandleWebhook(c); err != nil && err != io.EOF {
				t.Fatalf("HandleWebhook: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			if testCase.wantMsg != "" {
				got := decodeResponse(t, rec)
				if got.Message != testCase.wantMsg {
					t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
				}
			}
		})
	}
}
