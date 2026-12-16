package application_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repomocks "github.com/PureTeamLead/parkly/mocks/repository"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

// ── RegisterPushToken ─────────────────────────────────────────────────────────

func TestNotification_RegisterPushTokenNormalizesAndUpserts(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	service := application.NewNotificationService(tokenRepo, nil, zap.NewNop())
	userID := uuid.New()

	tokenRepo.EXPECT().
		Upsert(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, token *aggregate.PushToken) error {
			if token.UserID.UUID() != userID {
				t.Fatalf("unexpected user id: %s", token.UserID)
			}
			if token.DeviceID != "device-1" || token.Provider != application.PushProviderExpo || token.Platform != application.PlatformIOS {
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
	service := application.NewNotificationService(tokenRepo, nil, zap.NewNop())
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
		tc := tc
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
	service := application.NewNotificationService(tokenRepo, nil, zap.NewNop())
	userID := uuid.New()

	tokenRepo.EXPECT().Upsert(ctx, gomock.Any()).Return(errors.New("db error"))

	err := service.RegisterPushToken(ctx, userID, "device-1", "ExpoPushToken[test_123]", "expo", "ios", "")
	if err == nil {
		t.Fatal("expected error from upsert")
	}
}

// ── DeletePushToken ───────────────────────────────────────────────────────────

func TestNotification_DeletePushTokenDisablesToken(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	service := application.NewNotificationService(tokenRepo, nil, zap.NewNop())
	userID := uuid.New()

	tokenRepo.EXPECT().Disable(ctx, userID, "device-1", "ExpoPushToken[test_123]", application.PushProviderExpo).Return(nil)

	err := service.DeletePushToken(ctx, userID, " device-1 ", "ExpoPushToken[test_123]", " EXPO ")
	if err != nil {
		t.Fatalf("DeletePushToken returned error: %v", err)
	}
}

func TestNotification_DeletePushTokenRejectsEmptyDevice(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	service := application.NewNotificationService(repomocks.NewMockPushTokenRepository(ctrl), nil, zap.NewNop())

	err := service.DeletePushToken(context.Background(), uuid.New(), "", "ExpoPushToken[test_123]", "expo")
	if !errors.Is(err, errs.ErrorInvalidInput) {
		t.Fatalf("expected invalid-input error, got %v", err)
	}
}

func TestNotification_DeletePushTokenRejectsInvalidProvider(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	service := application.NewNotificationService(repomocks.NewMockPushTokenRepository(ctrl), nil, zap.NewNop())

	err := service.DeletePushToken(context.Background(), uuid.New(), "device-1", "ExpoPushToken[test_123]", "apns")
	if !errors.Is(err, errs.ErrorInvalidInput) {
		t.Fatalf("expected invalid-input error, got %v", err)
	}
}

func TestNotification_DeletePushTokenRejectsInvalidToken(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	service := application.NewNotificationService(repomocks.NewMockPushTokenRepository(ctrl), nil, zap.NewNop())

	err := service.DeletePushToken(context.Background(), uuid.New(), "device-1", "not-expo-token", "expo")
	if !errors.Is(err, errs.ErrorInvalidInput) {
		t.Fatalf("expected invalid-input error, got %v", err)
	}
}

func TestNotification_DeletePushTokenRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	service := application.NewNotificationService(tokenRepo, nil, zap.NewNop())
	userID := uuid.New()

	tokenRepo.EXPECT().Disable(ctx, userID, "device-1", "ExpoPushToken[test_123]", application.PushProviderExpo).Return(errors.New("db error"))

	err := service.DeletePushToken(ctx, userID, "device-1", "ExpoPushToken[test_123]", "expo")
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── NotifyChatMessage ─────────────────────────────────────────────────────────

func TestNotification_NotifyChatMessageSendsPushAndRecordsTickets(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	sender := repomocks.NewMockPushSender(ctrl)
	service := application.NewNotificationService(tokenRepo, sender, zap.NewNop())
	recipientID := uuid.New()
	conversationID := uuid.New()
	messageID := uuid.New()
	senderID := uuid.New()
	first := &aggregate.PushToken{ID: uuid.New(), UserID: entity.UserID(recipientID), Token: "ExpoPushToken[first]"}
	second := &aggregate.PushToken{ID: uuid.New(), UserID: entity.UserID(recipientID), Token: "ExpoPushToken[second]"}

	var mu sync.Mutex
	done := make(chan struct{})

	tokenRepo.EXPECT().ListEnabledByUser(gomock.Any(), recipientID, application.PushProviderExpo).Return([]*aggregate.PushToken{first, second}, nil)
	longContent := strings.Repeat("x", 220)
	sender.EXPECT().
		SendPush(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, messages []dto.PushMessage) ([]dto.PushTicket, error) {
			if len(messages) != 2 || messages[0].Data["conversationId"] != conversationID.String() || messages[0].Data["messageId"] != messageID.String() {
				t.Fatalf("unexpected chat push messages: %+v", messages)
			}
			if !strings.HasSuffix(messages[0].Body, "...") {
				t.Fatalf("expected long push body to be truncated, got %q", messages[0].Body)
			}
			return []dto.PushTicket{
				{Status: "ok", ID: "ticket-1"},
				{Status: "error", Error: "DeviceNotRegistered"},
			}, nil
		})
	tokenRepo.EXPECT().MarkSuccesses(gomock.Any(), []uuid.UUID{first.ID}).Return(nil)
	tokenRepo.EXPECT().MarkFailures(gomock.Any(), gomock.Any(), false).Return(nil)
	tokenRepo.EXPECT().
		MarkFailures(gomock.Any(), []uuid.UUID{second.ID}, true).
		DoAndReturn(func(context.Context, []uuid.UUID, bool) error {
			mu.Lock()
			defer mu.Unlock()
			close(done)
			return nil
		})

	service.NotifyChatMessage(context.Background(), recipientID, conversationID, messageID, senderID, longContent)
	waitForNotification(t, done)
}

func TestNotification_NotifyChatMessageNoTokensDoesNotSend(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	sender := repomocks.NewMockPushSender(ctrl) // EXPECT no SendPush
	service := application.NewNotificationService(tokenRepo, sender, zap.NewNop())
	recipientID := uuid.New()

	done := make(chan struct{})
	tokenRepo.EXPECT().
		ListEnabledByUser(gomock.Any(), recipientID, application.PushProviderExpo).
		DoAndReturn(func(context.Context, uuid.UUID, string) ([]*aggregate.PushToken, error) {
			close(done)
			return []*aggregate.PushToken{}, nil
		})

	service.NotifyChatMessage(context.Background(), recipientID, uuid.New(), uuid.New(), uuid.New(), "hi")
	waitForNotification(t, done)
}

func TestNotification_NotifyChatMessageTokenRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	sender := repomocks.NewMockPushSender(ctrl) // EXPECT no SendPush
	service := application.NewNotificationService(tokenRepo, sender, zap.NewNop())
	recipientID := uuid.New()

	done := make(chan struct{})
	tokenRepo.EXPECT().
		ListEnabledByUser(gomock.Any(), recipientID, application.PushProviderExpo).
		DoAndReturn(func(context.Context, uuid.UUID, string) ([]*aggregate.PushToken, error) {
			close(done)
			return nil, errors.New("redis error")
		})

	service.NotifyChatMessage(context.Background(), recipientID, uuid.New(), uuid.New(), uuid.New(), "hi")
	waitForNotification(t, done)
}

// ── NotifyBookingOverReview ───────────────────────────────────────────────────

func TestNotification_NotifyBookingOverReviewSendsPushAndRecordsSuccess(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	sender := repomocks.NewMockPushSender(ctrl)
	service := application.NewNotificationService(tokenRepo, sender, zap.NewNop())
	userID := uuid.New()
	bookingID := uuid.New()
	parkingID := uuid.New()
	token := &aggregate.PushToken{ID: uuid.New(), UserID: entity.UserID(userID), Token: "ExpoPushToken[booking]"}
	done := make(chan struct{})

	tokenRepo.EXPECT().ListEnabledByUser(gomock.Any(), userID, application.PushProviderExpo).Return([]*aggregate.PushToken{token}, nil)
	sender.EXPECT().
		SendPush(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, messages []dto.PushMessage) ([]dto.PushTicket, error) {
			if len(messages) != 1 || messages[0].Data["bookingId"] != bookingID.String() || messages[0].Data["parkingId"] != parkingID.String() {
				t.Fatalf("unexpected booking review push messages: %+v", messages)
			}
			return []dto.PushTicket{{Status: "ok", ID: "ticket-1"}}, nil
		})
	tokenRepo.EXPECT().MarkSuccesses(gomock.Any(), []uuid.UUID{token.ID}).Return(nil)
	tokenRepo.EXPECT().MarkFailures(gomock.Any(), gomock.Any(), false).Return(nil)
	tokenRepo.EXPECT().
		MarkFailures(gomock.Any(), gomock.Any(), true).
		DoAndReturn(func(context.Context, []uuid.UUID, bool) error {
			close(done)
			return nil
		})

	service.NotifyBookingOverReview(context.Background(), userID, bookingID, parkingID)
	waitForNotification(t, done)
}

func TestNotification_NotifyBookingOverReviewNoTokensDoesNotSend(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	sender := repomocks.NewMockPushSender(ctrl) // EXPECT no SendPush
	service := application.NewNotificationService(tokenRepo, sender, zap.NewNop())
	userID := uuid.New()

	done := make(chan struct{})
	tokenRepo.EXPECT().
		ListEnabledByUser(gomock.Any(), userID, application.PushProviderExpo).
		DoAndReturn(func(context.Context, uuid.UUID, string) ([]*aggregate.PushToken, error) {
			close(done)
			return []*aggregate.PushToken{}, nil
		})

	service.NotifyBookingOverReview(context.Background(), userID, uuid.New(), uuid.New())
	waitForNotification(t, done)
}

func TestNotification_NotifyBookingOverReviewTokenRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	sender := repomocks.NewMockPushSender(ctrl) // EXPECT no SendPush
	service := application.NewNotificationService(tokenRepo, sender, zap.NewNop())
	userID := uuid.New()

	done := make(chan struct{})
	tokenRepo.EXPECT().
		ListEnabledByUser(gomock.Any(), userID, application.PushProviderExpo).
		DoAndReturn(func(context.Context, uuid.UUID, string) ([]*aggregate.PushToken, error) {
			close(done)
			return nil, errors.New("redis error")
		})

	service.NotifyBookingOverReview(context.Background(), userID, uuid.New(), uuid.New())
	waitForNotification(t, done)
}

// ── truncatePushBody ─────────────────────────────────────────────────────────

func TestNotification_TruncatePushBodyShortBodyUnchanged(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	sender := repomocks.NewMockPushSender(ctrl)
	service := application.NewNotificationService(tokenRepo, sender, zap.NewNop())
	recipientID := uuid.New()

	shortContent := "short message"
	done := make(chan struct{})

	tokenRepo.EXPECT().ListEnabledByUser(gomock.Any(), recipientID, application.PushProviderExpo).
		Return([]*aggregate.PushToken{{ID: uuid.New(), UserID: entity.UserID(recipientID), Token: "ExpoPushToken[x]"}}, nil)
	sender.EXPECT().
		SendPush(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, messages []dto.PushMessage) ([]dto.PushTicket, error) {
			if messages[0].Body != shortContent {
				t.Fatalf("expected body unchanged, got %q", messages[0].Body)
			}
			return []dto.PushTicket{{Status: "ok"}}, nil
		})
	tokenRepo.EXPECT().MarkSuccesses(gomock.Any(), gomock.Any()).Return(nil)
	tokenRepo.EXPECT().MarkFailures(gomock.Any(), gomock.Any(), false).Return(nil)
	tokenRepo.EXPECT().
		MarkFailures(gomock.Any(), gomock.Any(), true).
		DoAndReturn(func(context.Context, []uuid.UUID, bool) error {
			close(done)
			return nil
		})

	service.NotifyChatMessage(context.Background(), recipientID, uuid.New(), uuid.New(), uuid.New(), shortContent)
	waitForNotification(t, done)
}

// ── NewNotificationService with nil logger ────────────────────────────────────

func TestNotification_NilLoggerDoesNotPanic(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	// Should not panic — nil logger is replaced by zap.NewNop()
	service := application.NewNotificationService(tokenRepo, nil, nil)
	if service == nil {
		t.Fatal("expected non-nil service")
	}
}

// ── recordPushResults — all successes ────────────────────────────────────────

func TestNotification_NotifyChatMessageAllSuccesses(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	sender := repomocks.NewMockPushSender(ctrl)
	service := application.NewNotificationService(tokenRepo, sender, zap.NewNop())
	recipientID := uuid.New()
	tok := &aggregate.PushToken{ID: uuid.New(), UserID: entity.UserID(recipientID), Token: "ExpoPushToken[all_ok]"}
	done := make(chan struct{})

	tokenRepo.EXPECT().ListEnabledByUser(gomock.Any(), recipientID, application.PushProviderExpo).Return([]*aggregate.PushToken{tok}, nil)
	sender.EXPECT().SendPush(gomock.Any(), gomock.Any()).
		Return([]dto.PushTicket{{Status: "ok", ID: "ticket-ok"}}, nil)
	tokenRepo.EXPECT().MarkSuccesses(gomock.Any(), []uuid.UUID{tok.ID}).Return(nil)
	tokenRepo.EXPECT().MarkFailures(gomock.Any(), gomock.Any(), false).Return(nil)
	tokenRepo.EXPECT().
		MarkFailures(gomock.Any(), gomock.Any(), true).
		DoAndReturn(func(context.Context, []uuid.UUID, bool) error {
			close(done)
			return nil
		})

	service.NotifyChatMessage(context.Background(), recipientID, uuid.New(), uuid.New(), uuid.New(), "ok")
	waitForNotification(t, done)
}

// ── recordPushResults — all failures ─────────────────────────────────────────

func TestNotification_NotifyChatMessageAllFailures(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	tokenRepo := repomocks.NewMockPushTokenRepository(ctrl)
	sender := repomocks.NewMockPushSender(ctrl)
	service := application.NewNotificationService(tokenRepo, sender, zap.NewNop())
	recipientID := uuid.New()
	tok := &aggregate.PushToken{ID: uuid.New(), UserID: entity.UserID(recipientID), Token: "ExpoPushToken[fail]"}
	done := make(chan struct{})

	tokenRepo.EXPECT().ListEnabledByUser(gomock.Any(), recipientID, application.PushProviderExpo).Return([]*aggregate.PushToken{tok}, nil)
	sender.EXPECT().SendPush(gomock.Any(), gomock.Any()).
		Return([]dto.PushTicket{{Status: "error", Error: "SomeOtherError"}}, nil)
	tokenRepo.EXPECT().MarkSuccesses(gomock.Any(), gomock.Any()).Return(nil)
	tokenRepo.EXPECT().MarkFailures(gomock.Any(), []uuid.UUID{tok.ID}, false).Return(nil)
	tokenRepo.EXPECT().
		MarkFailures(gomock.Any(), gomock.Any(), true).
		DoAndReturn(func(context.Context, []uuid.UUID, bool) error {
			close(done)
			return nil
		})

	service.NotifyChatMessage(context.Background(), recipientID, uuid.New(), uuid.New(), uuid.New(), "failing")
	waitForNotification(t, done)
}
