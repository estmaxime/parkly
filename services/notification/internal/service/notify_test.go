package service_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/notification/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/notification/internal/domain/entity"
	svc "github.com/estmaxime/parkly/services/notification/internal/service"
	"github.com/estmaxime/parkly/services/notification/internal/service/dto"
	"github.com/estmaxime/parkly/services/notification/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/notification/mocks/repository"
)

var errDown = errors.New("connection refused")

type fixture struct {
	devices *repomocks.MockPushTokenRepository
	events  *repomocks.MockProcessedEventRepository
	sender  *repomocks.MockPushSender
	service *svc.NotificationService
	eventID uuid.UUID
	userID  uuid.UUID
	tokens  []*aggregate.PushToken
}

// newFixture gives the user two devices.
func newFixture(t *testing.T) fixture {
	t.Helper()

	ctrl := gomock.NewController(t)
	f := fixture{
		devices: repomocks.NewMockPushTokenRepository(ctrl),
		events:  repomocks.NewMockProcessedEventRepository(ctrl),
		sender:  repomocks.NewMockPushSender(ctrl),
		eventID: uuid.New(),
		userID:  uuid.New(),
	}
	f.service = svc.NewNotificationService(f.devices, f.events, f.sender, zap.NewNop())
	f.tokens = []*aggregate.PushToken{
		{ID: uuid.New(), UserID: entity.UserID(f.userID), Token: "ExpoPushToken[first]"},
		{ID: uuid.New(), UserID: entity.UserID(f.userID), Token: "ExpoPushToken[second]"},
	}

	return f
}

func (f fixture) expectNewEvent() {
	f.events.EXPECT().Exists(gomock.Any(), f.eventID).Return(false, nil)
}

func (f fixture) expectSend(t *testing.T, check func(messages []dto.PushMessage), tickets []dto.PushTicket, err error) {
	t.Helper()

	f.devices.EXPECT().ListEnabledByUser(gomock.Any(), f.userID, svc.PushProviderExpo).Return(f.tokens, nil)
	f.sender.EXPECT().SendPush(gomock.Any(), gomock.Len(len(f.tokens))).
		DoAndReturn(func(_ context.Context, messages []dto.PushMessage) ([]dto.PushTicket, error) {
			for i, message := range messages {
				if message.To != f.tokens[i].Token {
					t.Errorf("message %d goes to %q", i, message.To)
				}
			}

			check(messages)

			return tickets, err
		})
}

func (f fixture) expectRecorded(ok, failed, disabled []uuid.UUID) {
	sameIDs := func(want []uuid.UUID) gomock.Matcher {
		return gomock.Cond(func(got []uuid.UUID) bool { return slices.Equal(got, want) })
	}

	f.devices.EXPECT().MarkSuccesses(gomock.Any(), sameIDs(ok)).Return(nil)
	f.devices.EXPECT().MarkFailures(gomock.Any(), sameIDs(failed), false).Return(nil)
	f.devices.EXPECT().MarkFailures(gomock.Any(), sameIDs(disabled), true).Return(nil)
}

func (f fixture) notify(t *testing.T) error {
	t.Helper()

	return f.service.NotifyBookingOverReview(t.Context(), f.eventID, f.userID, uuid.New(), uuid.New())
}

func ignore([]dto.PushMessage) {}

func okTickets() []dto.PushTicket { return []dto.PushTicket{{Status: "ok"}, {Status: "ok"}} }

func TestNotifyChatMessage(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct{ content, body string }{
		"short":     {" hi \n", "hi"},
		"too long":  {strings.Repeat("я", 200), strings.Repeat("я", 177) + "..."},
		"just fits": {strings.Repeat("я", 180), strings.Repeat("я", 180)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			conversationID, messageID, senderID := uuid.New(), uuid.New(), uuid.New()

			f.expectNewEvent()
			f.expectSend(t, func(messages []dto.PushMessage) {
				data := messages[0].Data
				if messages[0].Body != tc.body || messages[0].Title != "New message" {
					t.Errorf("pushed %q: %q", messages[0].Title, messages[0].Body)
				}

				if data["type"] != "chat_message" || data["conversationId"] != conversationID.String() ||
					data["messageId"] != messageID.String() || data["senderId"] != senderID.String() {
					t.Errorf("pushed the data %v", data)
				}
			}, okTickets(), nil)
			f.expectRecorded([]uuid.UUID{f.tokens[0].ID, f.tokens[1].ID}, nil, nil)
			f.events.EXPECT().Add(gomock.Any(), f.eventID).Return(nil)

			err := f.service.NotifyChatMessage(t.Context(), f.eventID, f.userID, conversationID, messageID, senderID, tc.content)
			if err != nil {
				t.Errorf("NotifyChatMessage: %v", err)
			}
		})
	}
}

func TestNotifyBookingOverReview(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	bookingID, parkingID := uuid.New(), uuid.New()

	f.expectNewEvent()
	f.expectSend(t, func(messages []dto.PushMessage) {
		data := messages[0].Data
		if messages[0].Title != "Booking ended" || data["type"] != "booking_over_review" ||
			data["bookingId"] != bookingID.String() || data["parkingId"] != parkingID.String() {
			t.Errorf("pushed %+v", messages[0])
		}
	}, okTickets(), nil)
	f.expectRecorded([]uuid.UUID{f.tokens[0].ID, f.tokens[1].ID}, nil, nil)
	f.events.EXPECT().Add(gomock.Any(), f.eventID).Return(nil)

	if err := f.service.NotifyBookingOverReview(t.Context(), f.eventID, f.userID, bookingID, parkingID); err != nil {
		t.Errorf("NotifyBookingOverReview: %v", err)
	}
}

func TestNotify_OncePerEvent(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.events.EXPECT().Exists(gomock.Any(), f.eventID).Return(true, nil)

	if err := f.notify(t); err != nil {
		t.Errorf("notify() of a handled event = %v", err)
	}
}

func TestNotify_NoDevices(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.expectNewEvent()
	f.devices.EXPECT().ListEnabledByUser(gomock.Any(), f.userID, svc.PushProviderExpo).Return(nil, nil)
	f.events.EXPECT().Add(gomock.Any(), f.eventID).Return(nil)

	if err := f.notify(t); err != nil {
		t.Errorf("notify() without devices = %v", err)
	}
}

// What was sent is never sent again; what wasn't is tried again by returning an error.
func TestNotify_Failures(t *testing.T) {
	t.Parallel()

	t.Run("one device is gone and one fails", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectNewEvent()
		f.expectSend(t, ignore, []dto.PushTicket{
			{Status: "error", Error: "DeviceNotRegistered"}, {Status: "error", Error: "MessageRateExceeded"},
		}, nil)
		f.expectRecorded(nil, []uuid.UUID{f.tokens[1].ID}, []uuid.UUID{f.tokens[0].ID})
		f.events.EXPECT().Add(gomock.Any(), f.eventID).Return(nil)

		if err := f.notify(t); err != nil {
			t.Errorf("notify() = %v, want the failures only recorded", err)
		}
	})

	t.Run("nothing was sent", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectNewEvent()
		f.expectSend(t, ignore, nil, errDown)

		if err := f.notify(t); !errors.Is(err, errs.ErrorInternal) {
			t.Errorf("notify() = %v, want an error, so it is tried again", err)
		}
	})

	t.Run("only a part was sent", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectNewEvent()
		f.expectSend(t, ignore, []dto.PushTicket{{Status: "ok"}}, errDown)
		f.expectRecorded([]uuid.UUID{f.tokens[0].ID}, []uuid.UUID{f.tokens[1].ID}, nil)
		f.events.EXPECT().Add(gomock.Any(), f.eventID).Return(nil)

		if err := f.notify(t); err != nil {
			t.Errorf("notify() = %v, want no second push to the first device", err)
		}
	})

	t.Run("the provider will never take it", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectNewEvent()
		f.expectSend(t, ignore, nil, errs.ErrorPushRejected)
		f.expectRecorded(nil, []uuid.UUID{f.tokens[0].ID, f.tokens[1].ID}, nil)
		f.events.EXPECT().Add(gomock.Any(), f.eventID).Return(nil)

		if err := f.notify(t); err != nil {
			t.Errorf("notify() = %v, want it given up", err)
		}
	})

	t.Run("the event can't be remembered", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectNewEvent()
		f.expectSend(t, ignore, okTickets(), nil)
		f.expectRecorded([]uuid.UUID{f.tokens[0].ID, f.tokens[1].ID}, nil, nil)
		f.events.EXPECT().Add(gomock.Any(), f.eventID).Return(errDown)

		if err := f.notify(t); err != nil {
			t.Errorf("notify() = %v, want nil: the push is sent", err)
		}
	})

	t.Run("the database is down", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.events.EXPECT().Exists(gomock.Any(), f.eventID).Return(false, errDown)

		if err := f.notify(t); !errors.Is(err, errs.ErrorInternal) {
			t.Errorf("notify() = %v, want an error", err)
		}

		f.expectNewEvent()
		f.devices.EXPECT().ListEnabledByUser(gomock.Any(), f.userID, svc.PushProviderExpo).Return(nil, errDown)

		if err := f.notify(t); !errors.Is(err, errs.ErrorInternal) {
			t.Errorf("notify() = %v, want an error", err)
		}
	})
}

func TestRemoveAllDevices(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.devices.EXPECT().DeleteByUser(gomock.Any(), f.userID).Return(nil)

	if err := f.service.RemoveAllDevices(t.Context(), f.userID); err != nil {
		t.Errorf("RemoveAllDevices: %v", err)
	}

	f.devices.EXPECT().DeleteByUser(gomock.Any(), f.userID).Return(errDown)

	if err := f.service.RemoveAllDevices(t.Context(), f.userID); !errors.Is(err, errs.ErrorInternal) {
		t.Errorf("RemoveAllDevices() = %v, want an error", err)
	}
}

func TestProcessedEventsJob(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		events := repomocks.NewMockProcessedEventRepository(gomock.NewController(t))

		var runs []time.Time

		events.EXPECT().DeleteBefore(gomock.Any(), gomock.Any()).Times(3).
			DoAndReturn(func(_ context.Context, before time.Time) (int64, error) {
				if age := time.Since(before); age != 8*24*time.Hour {
					t.Errorf("deletes events older than %v", age)
				}

				runs = append(runs, time.Now())

				return 1, errDown // a failed cleanup doesn't stop the next one
			})

		ctx, cancel := context.WithTimeout(t.Context(), 60*time.Hour)
		defer cancel()

		svc.NewProcessedEventsJob(events, zap.NewNop()).Run(ctx)

		if len(runs) != 3 || runs[1].Sub(runs[0]) != 24*time.Hour {
			t.Errorf("cleaned up at %v, want now and once a day", runs)
		}
	})
}
