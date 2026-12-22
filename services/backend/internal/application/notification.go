package application

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	appdto "github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	PushProviderExpo = "expo"
	PlatformIOS      = "ios"
	PlatformAndroid  = "android"

	chatNotificationType         = "chat_message"
	chatPushTitle                = "New message"
	bookingOverReviewType        = "booking_over_review"
	bookingOverReviewPushTitle   = "Booking ended"
	bookingOverReviewPushBody    = "Your booking has ended. Leave a review for this parking spot."
	chatPushTimeout              = 15 * time.Second
	bookingOverReviewPushTimeout = 15 * time.Second
	pushResultTimeout            = 5 * time.Second
	maxPushBodyRunes             = 180
)

var expoPushTokenPattern = regexp.MustCompile(`^(ExponentPushToken|ExpoPushToken)\[[A-Za-z0-9_-]+\]$`)

type PushTokenRepository interface {
	Upsert(ctx context.Context, token *aggregate.PushToken) error
	Disable(ctx context.Context, userID uuid.UUID, deviceID, token, provider string) error
	ListEnabledByUser(ctx context.Context, userID uuid.UUID, provider string) ([]*aggregate.PushToken, error)
	MarkSuccesses(ctx context.Context, ids []uuid.UUID) error
	MarkFailures(ctx context.Context, ids []uuid.UUID, disable bool) error
}

type PushSender interface {
	SendPush(ctx context.Context, messages []appdto.PushMessage) ([]appdto.PushTicket, error)
}

type ChatMessageNotifier interface {
	NotifyChatMessage(ctx context.Context, recipientID, conversationID, messageID, senderID uuid.UUID, content string)
}

type NotificationService struct {
	tokenRepo PushTokenRepository
	sender    PushSender
	l         *zap.Logger
}

func NewNotificationService(tokenRepo PushTokenRepository, sender PushSender, l *zap.Logger) *NotificationService {
	if l == nil {
		l = zap.NewNop()
	}
	return &NotificationService{
		tokenRepo: tokenRepo,
		sender:    sender,
		l:         l,
	}
}

func (s *NotificationService) RegisterPushToken(ctx context.Context, userID uuid.UUID, deviceID, token, provider, platform, appVersion string) error {
	deviceID = strings.TrimSpace(deviceID)
	token = strings.TrimSpace(token)
	provider = strings.TrimSpace(strings.ToLower(provider))
	platform = strings.TrimSpace(strings.ToLower(platform))
	appVersion = strings.TrimSpace(appVersion)

	if err := validatePushTokenInput(deviceID, token, provider, platform); err != nil {
		return err
	}

	var version *string
	if appVersion != "" {
		version = &appVersion
	}

	now := time.Now()
	pushToken := &aggregate.PushToken{
		ID:         uuid.Must(uuid.NewV7()),
		UserID:     entity.UserID(userID),
		DeviceID:   deviceID,
		Token:      token,
		Provider:   provider,
		Platform:   platform,
		AppVersion: version,
		Enabled:    true,
		LastSeenAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.tokenRepo.Upsert(ctx, pushToken); err != nil {
		return errs.MapRepoError(err)
	}
	return nil
}

func (s *NotificationService) DeletePushToken(ctx context.Context, userID uuid.UUID, deviceID, token, provider string) error {
	deviceID = strings.TrimSpace(deviceID)
	token = strings.TrimSpace(token)
	provider = strings.TrimSpace(strings.ToLower(provider))

	if deviceID == "" {
		return errs.ErrInvalidInput("device_id is required", fmt.Errorf("device_id is empty"))
	}
	if provider != PushProviderExpo {
		return errs.ErrInvalidInput("provider must be expo", fmt.Errorf("unsupported provider: %s", provider))
	}
	if !isExpoPushToken(token) {
		return errs.ErrInvalidInput("token must be a valid Expo push token", fmt.Errorf("invalid expo push token"))
	}

	if err := s.tokenRepo.Disable(ctx, userID, deviceID, token, provider); err != nil {
		return errs.MapRepoError(err)
	}
	return nil
}

func (s *NotificationService) NotifyChatMessage(ctx context.Context, recipientID, conversationID, messageID, senderID uuid.UUID, content string) {
	if s == nil || s.tokenRepo == nil || s.sender == nil {
		return
	}

	pushCtx := context.WithoutCancel(ctx)
	go s.sendChatMessage(pushCtx, recipientID, conversationID, messageID, senderID, content)
}

func (s *NotificationService) sendChatMessage(ctx context.Context, recipientID, conversationID, messageID, senderID uuid.UUID, content string) {
	sendCtx, cancel := context.WithTimeout(ctx, chatPushTimeout)

	tokens, err := s.tokenRepo.ListEnabledByUser(sendCtx, recipientID, PushProviderExpo)
	if err != nil {
		cancel()
		s.l.Warn("failed to load push tokens", zap.Error(err), zap.String("user_id", recipientID.String()))
		return
	}
	if len(tokens) == 0 {
		cancel()
		return
	}

	body := truncatePushBody(strings.TrimSpace(content))
	messages := make([]appdto.PushMessage, 0, len(tokens))
	for _, pushToken := range tokens {
		messages = append(messages, appdto.PushMessage{
			To:       pushToken.Token,
			Sound:    "default",
			Title:    chatPushTitle,
			Body:     body,
			Priority: "high",
			Data: map[string]string{
				"type":           chatNotificationType,
				"conversationId": conversationID.String(),
				"messageId":      messageID.String(),
				"senderId":       senderID.String(),
			},
		})
	}

	tickets, sendErr := s.sender.SendPush(sendCtx, messages)
	cancel()

	resultCtx, resultCancel := context.WithTimeout(ctx, pushResultTimeout)
	defer resultCancel()
	s.recordPushResults(resultCtx, tokens, tickets, sendErr)
}

func (s *NotificationService) recordPushResults(ctx context.Context, tokens []*aggregate.PushToken, tickets []appdto.PushTicket, sendErr error) {
	successIDs := make([]uuid.UUID, 0, len(tickets))
	failureIDs := make([]uuid.UUID, 0)
	disableIDs := make([]uuid.UUID, 0)

	ticketCount := len(tickets)
	if ticketCount > len(tokens) {
		ticketCount = len(tokens)
	}

	for i := 0; i < ticketCount; i++ {
		ticket := tickets[i]
		switch strings.ToLower(ticket.Status) {
		case "ok":
			successIDs = append(successIDs, tokens[i].ID)
		default:
			if ticket.Error == "DeviceNotRegistered" {
				disableIDs = append(disableIDs, tokens[i].ID)
			} else {
				failureIDs = append(failureIDs, tokens[i].ID)
			}
		}
	}

	if sendErr != nil {
		s.l.Warn("expo push send failed", zap.Error(sendErr), zap.Int("sent_ticket_count", len(tickets)), zap.Int("token_count", len(tokens)))
	}
	for i := ticketCount; i < len(tokens); i++ {
		failureIDs = append(failureIDs, tokens[i].ID)
	}

	if err := s.tokenRepo.MarkSuccesses(ctx, successIDs); err != nil {
		s.l.Warn("failed to mark push successes", zap.Error(err), zap.Int("count", len(successIDs)))
	}
	if err := s.tokenRepo.MarkFailures(ctx, failureIDs, false); err != nil {
		s.l.Warn("failed to mark push failures", zap.Error(err), zap.Int("count", len(failureIDs)))
	}
	if err := s.tokenRepo.MarkFailures(ctx, disableIDs, true); err != nil {
		s.l.Warn("failed to disable failed push tokens", zap.Error(err), zap.Int("count", len(disableIDs)))
	}
}

func validatePushTokenInput(deviceID, token, provider, platform string) error {
	if deviceID == "" {
		return errs.ErrInvalidInput("device_id is required", fmt.Errorf("device_id is empty"))
	}
	if provider != PushProviderExpo {
		return errs.ErrInvalidInput("provider must be expo", fmt.Errorf("unsupported provider: %s", provider))
	}
	if platform != PlatformIOS && platform != PlatformAndroid {
		return errs.ErrInvalidInput("platform must be ios or android", fmt.Errorf("unsupported platform: %s", platform))
	}
	if !isExpoPushToken(token) {
		return errs.ErrInvalidInput("token must be a valid Expo push token", fmt.Errorf("invalid expo push token"))
	}
	return nil
}

func isExpoPushToken(token string) bool {
	return expoPushTokenPattern.MatchString(strings.TrimSpace(token))
}

// NotifyBookingOverReview fires an asynchronous push notification to the booking owner
// telling them their booking has ended and inviting them to leave a review.
func (s *NotificationService) NotifyBookingOverReview(ctx context.Context, userID, bookingID, parkingID uuid.UUID) {
	if s == nil || s.tokenRepo == nil || s.sender == nil {
		return
	}
	pushCtx := context.WithoutCancel(ctx)
	go s.sendBookingOverReviewNotification(pushCtx, userID, bookingID, parkingID)
}

func (s *NotificationService) sendBookingOverReviewNotification(ctx context.Context, userID, bookingID, parkingID uuid.UUID) {
	sendCtx, cancel := context.WithTimeout(ctx, bookingOverReviewPushTimeout)

	tokens, err := s.tokenRepo.ListEnabledByUser(sendCtx, userID, PushProviderExpo)
	if err != nil {
		cancel()
		s.l.Warn("booking over review notification: failed to load push tokens",
			zap.Error(err), zap.String("user_id", userID.String()))
		return
	}
	if len(tokens) == 0 {
		cancel()
		return
	}

	messages := make([]appdto.PushMessage, 0, len(tokens))
	for _, t := range tokens {
		messages = append(messages, appdto.PushMessage{
			To:       t.Token,
			Sound:    "default",
			Title:    bookingOverReviewPushTitle,
			Body:     bookingOverReviewPushBody,
			Priority: "high",
			Data: map[string]string{
				"type":      bookingOverReviewType,
				"bookingId": bookingID.String(),
				"parkingId": parkingID.String(),
			},
		})
	}

	tickets, sendErr := s.sender.SendPush(sendCtx, messages)
	cancel()

	resultCtx, resultCancel := context.WithTimeout(ctx, pushResultTimeout)
	defer resultCancel()
	s.recordPushResults(resultCtx, tokens, tickets, sendErr)
}

func truncatePushBody(body string) string {
	if utf8.RuneCountInString(body) <= maxPushBodyRunes {
		return body
	}

	runes := []rune(body)
	return string(runes[:maxPushBodyRunes-3]) + "..."
}
