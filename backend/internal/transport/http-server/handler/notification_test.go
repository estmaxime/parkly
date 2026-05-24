package handler

import (
	"net/http"
	"testing"

	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/mocks/handler"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestNotificationHandlerRegisterPushToken(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	testCases := []struct {
		name       string
		body       string
		authUserID *uuid.UUID
		setup      func(*handlermocks.MockNotificationService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "missing authentication",
			body:       `{"device_id":"ios-1","token":"ExpoPushToken","provider":"expo","platform":"ios"}`,
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing authentication",
		},
		{
			name:       "validation error",
			body:       `{"device_id":"","token":"ExpoPushToken","provider":"expo","platform":"ios"}`,
			authUserID: &userID,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name:       "service error",
			body:       `{"device_id":"ios-1","token":"ExpoPushToken","provider":"expo","platform":"ios"}`,
			authUserID: &userID,
			setup: func(svc *handlermocks.MockNotificationService) {
				svc.EXPECT().
					RegisterPushToken(gomock.Any(), userID, "ios-1", "ExpoPushToken", "expo", "ios", "").
					Return(apperrs.ErrInvalidInput("bad token", nil))
			},
			wantStatus: http.StatusBadRequest,
			wantMsg:    "bad token",
		},
		{
			name:       "success",
			body:       `{"device_id":"ios-1","token":"ExpoPushToken","provider":"expo","platform":"ios","app_version":"1.0.0"}`,
			authUserID: &userID,
			setup: func(svc *handlermocks.MockNotificationService) {
				svc.EXPECT().
					RegisterPushToken(gomock.Any(), userID, "ios-1", "ExpoPushToken", "expo", "ios", "1.0.0").
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "push token registered",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockNotificationService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, http.MethodPost, "/notifications/push-token", testCase.body)
			if testCase.authUserID != nil {
				withUser(c, *testCase.authUserID, "regular")
			}
			h := NewNotificationHandler(svc, zap.NewNop())
			if err := h.RegisterPushToken(c); err != nil {
				t.Fatalf("RegisterPushToken: %v", err)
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

func TestNotificationHandlerDeletePushToken(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	testCases := []struct {
		name       string
		body       string
		authUserID *uuid.UUID
		setup      func(*handlermocks.MockNotificationService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "missing authentication",
			body:       `{"device_id":"ios-1","token":"ExpoPushToken","provider":"expo"}`,
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing authentication",
		},
		{
			name:       "validation error",
			body:       `{"device_id":"ios-1","token":"ExpoPushToken","provider":"unknown"}`,
			authUserID: &userID,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name:       "success",
			body:       `{"device_id":"ios-1","token":"ExpoPushToken","provider":"expo"}`,
			authUserID: &userID,
			setup: func(svc *handlermocks.MockNotificationService) {
				svc.EXPECT().
					DeletePushToken(gomock.Any(), userID, "ios-1", "ExpoPushToken", "expo").
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "push token deleted",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockNotificationService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, http.MethodDelete, "/notifications/push-token", testCase.body)
			if testCase.authUserID != nil {
				withUser(c, *testCase.authUserID, "regular")
			}
			h := NewNotificationHandler(svc, zap.NewNop())
			if err := h.DeletePushToken(c); err != nil {
				t.Fatalf("DeletePushToken: %v", err)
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
