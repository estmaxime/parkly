package handler

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/mocks/handler"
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
			body:       `{"amount_cents":1200,"currency":"usd"}`,
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing authentication",
		},
		{
			name:       "validation error",
			body:       `{"amount_cents":0,"currency":"usd"}`,
			authUserID: &userID,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name:       "invalid parking id",
			body:       `{"amount_cents":1200,"currency":"usd","parking_id":"not-a-uuid"}`,
			authUserID: &userID,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name:       "service error",
			body:       `{"amount_cents":1200,"currency":"usd"}`,
			authUserID: &userID,
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					CreatePayment(gomock.Any(), userID, nil, nil, int64(1200), "usd").
					Return(nil, apperrs.ErrInvalidInput("payment rejected", nil))
			},
			wantStatus: http.StatusBadRequest,
			wantMsg:    "payment rejected",
		},
		{
			name:       "success",
			body:       `{"amount_cents":1200,"currency":"usd","parking_id":"` + parkingID.String() + `","booking_id":"` + bookingID.String() + `"}`,
			authUserID: &userID,
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					CreatePayment(gomock.Any(), userID, gomock.Any(), gomock.Any(), int64(1200), "usd").
					DoAndReturn(func(_ context.Context, gotUserID uuid.UUID, gotParkingID *uuid.UUID, gotBookingID *uuid.UUID, amountCents int64, currency string) (*appdto.CreatePaymentResponse, error) {
						if gotUserID != userID || gotParkingID == nil || *gotParkingID != parkingID || gotBookingID == nil || *gotBookingID != bookingID || amountCents != 1200 || currency != "usd" {
							t.Fatalf("unexpected CreatePayment args user=%s parking=%v booking=%v amount=%d currency=%q", gotUserID, gotParkingID, gotBookingID, amountCents, currency)
						}
						return &appdto.CreatePaymentResponse{
							PaymentID:    paymentID,
							IntentID:     "pi_123",
							ClientSecret: "secret",
							EphemeralKey: "ek",
							CustomerID:   "cus_123",
						}, nil
					})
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
	intentID := "pi_123"
	testCases := []struct {
		name       string
		id         string
		setup      func(*handlermocks.MockPaymentService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "invalid id",
			id:         "not-a-uuid",
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name: "not found",
			id:   paymentID.String(),
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					GetPayment(gomock.Any(), paymentID).
					Return(nil, apperrs.ErrPaymentNotFound("payment missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "payment missing",
		},
		{
			name: "success",
			id:   paymentID.String(),
			setup: func(svc *handlermocks.MockPaymentService) {
				svc.EXPECT().
					GetPayment(gomock.Any(), paymentID).
					Return(&appdto.Payment{
						ID:                    paymentID,
						UserID:                userID,
						Status:                "paid",
						StripePaymentIntentID: &intentID,
						PriceCents:            1200,
						CreatedAt:             time.Unix(100, 0),
					}, nil)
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
