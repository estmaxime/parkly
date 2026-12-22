package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/notification/internal/domain/aggregate"
	svc "github.com/estmaxime/parkly/services/notification/internal/service"
	"github.com/estmaxime/parkly/services/notification/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/notification/mocks/repository"
)

// ── RegisterPushToken ─────────────────────────────────────────────────────────

func TestNotification_RegisterPushTokenNormalizesAndUpserts(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	service := svc.NewNotificationService(tokenRepo, nil, nil, zap.NewNop())
	userID := uuid.New()

	tokenRepo.EXPECT().
		Upsert(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, token *aggregate.PushToken) error {
			if token.UserID.UUID() != userID {
				t.Fatalf("unexpected user id: %s", token.UserID)
			}

			if token.DeviceID != "device-1" || token.Provider != svc.PushProviderExpo || token.Platform != svc.PlatformIOS {
				t.Fatalf("token was not normalized: %+v", token)
			}

			if !token.Enabled {
				t.Fatal("expected token to be enabled")
			}

			return nil
		})

	err := service.RegisterPushToken(ctx, userID, " device-1 ", "ExpoPushToken[test_123]", " EXPO ", " IOS ", "1.0.0")
	if err != nil {
		t.Fatalf("RegisterPushToken returned error: %v", err)
	}
}

func TestNotification_RegisterPushTokenRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	service := svc.NewNotificationService(tokenRepo, nil, nil, zap.NewNop())
	userID := uuid.New()
	testCases := []struct {
		name     string
		deviceID string
		token    string
		provider string
		platform string
	}{
		{name: "missing device", token: "ExpoPushToken[test_123]", provider: "expo", platform: "ios"},
		{name: "bad provider", deviceID: "device-1", token: "ExpoPushToken[test_123]", provider: "apns", platform: "ios"},
		{name: "bad platform", deviceID: "device-1", token: "ExpoPushToken[test_123]", provider: "expo", platform: "web"},
		{name: "bad token", deviceID: "device-1", token: "invalid", provider: "expo", platform: "ios"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := service.RegisterPushToken(context.Background(), userID, tc.deviceID, tc.token, tc.provider, tc.platform, "")
			if !errors.Is(err, errs.ErrorInvalidInput) {
				t.Fatalf("expected invalid input error, got %v", err)
			}
		})
	}
}

func TestNotification_RegisterPushTokenUpsertError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	service := svc.NewNotificationService(tokenRepo, nil, nil, zap.NewNop())
	userID := uuid.New()

	tokenRepo.EXPECT().Upsert(ctx, gomock.Any()).Return(errors.New("db error"))

	err := service.RegisterPushToken(ctx, userID, "device-1", "ExpoPushToken[test_123]", "expo", "ios", "")
	if err == nil {
		t.Fatal("expected error from upsert")
	}
}

// ── RemoveDevice ──────────────────────────────────────────────────────────────

func TestNotification_RemoveDeviceDisablesDevice(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	service := svc.NewNotificationService(tokenRepo, nil, nil, zap.NewNop())
	userID := uuid.New()

	tokenRepo.EXPECT().Disable(ctx, userID, "device-1").Return(nil)

	if err := service.RemoveDevice(ctx, userID, " device-1 "); err != nil {
		t.Fatalf("RemoveDevice returned error: %v", err)
	}
}

func TestNotification_RemoveDeviceRejectsEmptyDevice(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	service := svc.NewNotificationService(repomocks.NewMockPushTokenRepository(ctrl), nil, nil, zap.NewNop())

	err := service.RemoveDevice(context.Background(), uuid.New(), "  ")
	if !errors.Is(err, errs.ErrorInvalidInput) {
		t.Fatalf("expected invalid-input error, got %v", err)
	}
}

func TestNotification_RemoveDeviceRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	service := svc.NewNotificationService(tokenRepo, nil, nil, zap.NewNop())
	userID := uuid.New()

	tokenRepo.EXPECT().Disable(ctx, userID, "device-1").Return(errors.New("db error"))

	err := service.RemoveDevice(ctx, userID, "device-1")
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal error, got %v", err)
	}
}

// ── NewNotificationService with nil logger ────────────────────────────────────

func TestNotification_NilLoggerDoesNotPanic(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	// Should not panic — nil logger is replaced by zap.NewNop()
	service := svc.NewNotificationService(tokenRepo, nil, nil, nil)
	if service == nil {
		t.Fatal("expected non-nil service")
	}
}
