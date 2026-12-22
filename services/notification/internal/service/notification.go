package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"

	"github.com/estmaxime/parkly/services/notification/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/notification/internal/domain/entity"
	appdto "github.com/estmaxime/parkly/services/notification/internal/service/dto"
	"github.com/estmaxime/parkly/services/notification/internal/service/errs"
)

// Providers and platforms a device can register with.
const (
	PushProviderExpo = "expo"
	PlatformIOS      = "ios"
	PlatformAndroid  = "android"
)

const (
	chatNotificationType       = "chat_message"
	chatPushTitle              = "New message"
	bookingOverReviewType      = "booking_over_review"
	bookingOverReviewPushTitle = "Booking ended"
	bookingOverReviewPushBody  = "Your booking has ended. Leave a review for this parking spot."
	// pushTimeout leaves time to record the results within the 15 seconds the consumer gives an event.
	pushTimeout       = 10 * time.Second
	pushResultTimeout = 4 * time.Second
	maxPushBodyRunes  = 180
)

var expoPushTokenPattern = regexp.MustCompile(`^(ExponentPushToken|ExpoPushToken)\[[A-Za-z0-9_-]+\]$`)

var (
	errEmptyDeviceID       = errors.New("device_id is empty")
	errUnsupportedProvider = errors.New("unsupported provider")
	errUnsupportedPlatform = errors.New("unsupported platform")
	errInvalidPushToken    = errors.New("invalid expo push token")
)

// PushTokenRepository stores the devices that get pushes.
type PushTokenRepository interface {
	Upsert(ctx context.Context, token *aggregate.PushToken) error
	Disable(ctx context.Context, userID uuid.UUID, deviceID string) error
	ListEnabledByUser(ctx context.Context, userID uuid.UUID, provider string) ([]*aggregate.PushToken, error)
	MarkSuccesses(ctx context.Context, ids []uuid.UUID) error
	MarkFailures(ctx context.Context, ids []uuid.UUID, disable bool) error
	DeleteByUser(ctx context.Context, userID uuid.UUID) error
}

// ProcessedEventRepository remembers which events were handled, because Kafka can deliver one again.
type ProcessedEventRepository interface {
	Exists(ctx context.Context, eventID uuid.UUID) (bool, error)
	Add(ctx context.Context, eventID uuid.UUID) error
	// DeleteBefore forgets the events handled before t and returns how many.
	DeleteBefore(ctx context.Context, t time.Time) (int64, error)
}

// PushSender delivers pushes through a provider.
type PushSender interface {
	// SendPush returns one ticket per message, in order. On an error it returns the tickets of the
	// messages already sent. errs.ErrorPushRejected means the provider will never take the rest.
	SendPush(ctx context.Context, messages []appdto.PushMessage) ([]appdto.PushTicket, error)
}

// NotificationService registers devices and sends them pushes.
type NotificationService struct {
	tokenRepo PushTokenRepository
	events    ProcessedEventRepository
	sender    PushSender
	pushes    observability.Counter
	l         *zap.Logger
}

// NewNotificationService returns a NotificationService; a nil logger discards logs.
func NewNotificationService(
	tokenRepo PushTokenRepository, events ProcessedEventRepository, sender PushSender, l *zap.Logger,
) *NotificationService {
	if l == nil {
		l = zap.NewNop()
	}

	return &NotificationService{
		tokenRepo: tokenRepo,
		events:    events,
		sender:    sender,
		pushes:    observability.NewCounter("parkly.pushes", "Number of pushes given to the provider, by result."),
		l:         l,
	}
}

// RegisterPushToken creates the user's device or replaces its token, platform and app version.
func (s *NotificationService) RegisterPushToken(
	ctx context.Context,
	userID uuid.UUID,
	deviceID, token, provider, platform, appVersion string,
) error {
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

		LastSuccessAt: nil,
		LastFailureAt: nil,
		FailureCount:  0,
	}

	if err := s.tokenRepo.Upsert(ctx, pushToken); err != nil {
		return errs.MapRepoError(err)
	}

	return nil
}

// RemoveDevice stops pushes to the user's device, whatever its token or
// provider. Removing a device the user hasn't registered is not an error.
func (s *NotificationService) RemoveDevice(ctx context.Context, userID uuid.UUID, deviceID string) error {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return errs.ErrInvalidInput("device_id is required", errEmptyDeviceID)
	}

	if err := s.tokenRepo.Disable(ctx, userID, deviceID); err != nil {
		return errs.MapRepoError(err)
	}

	return nil
}

// RemoveAllDevices forgets every device of a user whose account was deleted.
func (s *NotificationService) RemoveAllDevices(ctx context.Context, userID uuid.UUID) error {
	if err := s.tokenRepo.DeleteByUser(ctx, userID); err != nil {
		return errs.MapRepoError(err)
	}

	return nil
}

// NotifyChatMessage pushes a new chat message to the recipient's devices. See notify for eventID
// and the errors.
func (s *NotificationService) NotifyChatMessage(
	ctx context.Context,
	eventID, recipientID, conversationID, messageID, senderID uuid.UUID,
	content string,
) error {
	return s.notify(ctx, eventID, recipientID, chatPushTitle, truncatePushBody(strings.TrimSpace(content)), map[string]string{
		"type":           chatNotificationType,
		"conversationId": conversationID.String(),
		"messageId":      messageID.String(),
		"senderId":       senderID.String(),
	})
}

// NotifyBookingOverReview tells the driver that their booking has ended and asks for a review. See
// notify for eventID and the errors.
func (s *NotificationService) NotifyBookingOverReview(
	ctx context.Context, eventID, userID, bookingID, parkingID uuid.UUID,
) error {
	return s.notify(ctx, eventID, userID, bookingOverReviewPushTitle, bookingOverReviewPushBody, map[string]string{
		"type":      bookingOverReviewType,
		"bookingId": bookingID.String(),
		"parkingId": parkingID.String(),
	})
}

// notify pushes to every device of the user, once per event: an event that was handled before does
// nothing. Only a crash between sending and remembering the event can repeat a push.
//
// It returns an error when nothing was sent and trying again can help. A device that couldn't be
// reached is recorded instead, because trying again would push to the others twice.
func (s *NotificationService) notify(
	ctx context.Context, eventID, userID uuid.UUID, title, body string, data map[string]string,
) error {
	processed, err := s.events.Exists(ctx, eventID)
	if err != nil {
		return errs.MapRepoError(err)
	}

	if processed {
		return nil
	}

	if err := s.push(ctx, userID, title, body, data); err != nil {
		return err
	}

	addCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), pushResultTimeout)
	defer cancel()

	// Not an error: the push is sent, and trying the event again would repeat it.
	if err := s.events.Add(addCtx, eventID); err != nil {
		s.log(ctx).Warn("failed to remember a processed event", zap.Error(err), zap.Stringer("event_id", eventID))
	}

	return nil
}

// push sends one message to every device of the user.
func (s *NotificationService) push(
	ctx context.Context, userID uuid.UUID, title, body string, data map[string]string,
) error {
	tokens, err := s.tokenRepo.ListEnabledByUser(ctx, userID, PushProviderExpo)
	if err != nil {
		return errs.MapRepoError(err)
	}

	if len(tokens) == 0 {
		return nil
	}

	messages := make([]appdto.PushMessage, 0, len(tokens))
	for _, token := range tokens {
		messages = append(messages, appdto.PushMessage{
			To: token.Token, Sound: "default", Title: title, Body: body, Priority: "high", Data: data,
		})
	}

	sendCtx, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()

	tickets, err := s.sender.SendPush(sendCtx, messages)
	if err != nil && len(tickets) == 0 && !errors.Is(err, errs.ErrorPushRejected) {
		return errs.ErrInternal("the push could not be sent", err)
	}

	// Before ctx ends too: a sent push must be recorded.
	resultCtx, resultCancel := context.WithTimeout(context.WithoutCancel(ctx), pushResultTimeout)
	defer resultCancel()

	s.recordPushResults(resultCtx, tokens, tickets, err)

	return nil
}

func (s *NotificationService) recordPushResults(
	ctx context.Context,
	tokens []*aggregate.PushToken,
	tickets []appdto.PushTicket,
	sendErr error,
) {
	successIDs := make([]uuid.UUID, 0, len(tickets))
	failureIDs := make([]uuid.UUID, 0)
	disableIDs := make([]uuid.UUID, 0)

	ticketCount := len(tickets)
	if ticketCount > len(tokens) {
		ticketCount = len(tokens)
	}

	for i := range ticketCount {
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
		s.log(ctx).Warn("expo push send failed", zap.Error(sendErr),
			zap.Int("sent_ticket_count", len(tickets)), zap.Int("token_count", len(tokens)))
	}

	for i := ticketCount; i < len(tokens); i++ {
		failureIDs = append(failureIDs, tokens[i].ID)
	}

	s.countPushes(ctx, len(successIDs), "accepted")
	s.countPushes(ctx, len(failureIDs), "failed")
	s.countPushes(ctx, len(disableIDs), "device_gone")

	if err := s.tokenRepo.MarkSuccesses(ctx, successIDs); err != nil {
		s.log(ctx).Warn("failed to mark push successes", zap.Error(err), zap.Int("count", len(successIDs)))
	}

	if err := s.tokenRepo.MarkFailures(ctx, failureIDs, false); err != nil {
		s.log(ctx).Warn("failed to mark push failures", zap.Error(err), zap.Int("count", len(failureIDs)))
	}

	if err := s.tokenRepo.MarkFailures(ctx, disableIDs, true); err != nil {
		s.log(ctx).Warn("failed to disable failed push tokens", zap.Error(err), zap.Int("count", len(disableIDs)))
	}
}

func (s *NotificationService) countPushes(ctx context.Context, n int, result string) {
	s.pushes.AddN(ctx, n, attribute.String("result", result))
}

// log returns the logger of the event being handled, or the service's own outside one.
func (s *NotificationService) log(ctx context.Context) *zap.Logger {
	if l, ok := logger.FromCtx(ctx); ok {
		return l
	}

	return s.l
}

func validatePushTokenInput(deviceID, token, provider, platform string) error {
	if deviceID == "" {
		return errs.ErrInvalidInput("device_id is required", errEmptyDeviceID)
	}

	if provider != PushProviderExpo {
		return errs.ErrInvalidInput("provider must be expo", fmt.Errorf("%w: %s", errUnsupportedProvider, provider))
	}

	if platform != PlatformIOS && platform != PlatformAndroid {
		return errs.ErrInvalidInput("platform must be ios or android", fmt.Errorf("%w: %s", errUnsupportedPlatform, platform))
	}

	if !isExpoPushToken(token) {
		return errs.ErrInvalidInput("token must be a valid Expo push token", errInvalidPushToken)
	}

	return nil
}

func isExpoPushToken(token string) bool {
	return expoPushTokenPattern.MatchString(strings.TrimSpace(token))
}

func truncatePushBody(body string) string {
	if utf8.RuneCountInString(body) <= maxPushBodyRunes {
		return body
	}

	runes := []rune(body)

	return string(runes[:maxPushBodyRunes-3]) + "..."
}
