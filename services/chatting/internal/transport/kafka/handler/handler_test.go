package handler_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/kafka"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/chatting/internal/transport/kafka/handler"
)

// fakeConversations records whose conversations were deleted.
type fakeConversations struct {
	deleted []uuid.UUID
	err     error
}

func (f *fakeConversations) DeleteAllOfUser(_ context.Context, userID uuid.UUID) error {
	f.deleted = append(f.deleted, userID)

	return f.err
}

func userDeleted(id string) *userv1.UserEvent {
	return &userv1.UserEvent{Event: &userv1.UserEvent_UserDeleted{UserDeleted: &userv1.UserDeleted{UserId: id}}}
}

func TestHandler_UserEvent(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	errDown := errors.New("database is down")

	testCases := []struct {
		name      string
		event     *userv1.UserEvent
		err       error
		deletes   int
		permanent bool
		wantErr   bool
	}{
		{name: "deleted user", event: userDeleted(userID.String()), deletes: 1},
		{name: "a failure is tried again", event: userDeleted(userID.String()), err: errDown, deletes: 1, wantErr: true},
		{name: "a bad id never works", event: userDeleted("nobody"), permanent: true, wantErr: true},
		{name: "an unknown event is skipped", event: &userv1.UserEvent{}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conversations := &fakeConversations{err: tc.err}

			err := handler.New(conversations).UserEvent(t.Context(), kafka.Meta{}, tc.event)
			if (err != nil) != tc.wantErr || kafka.IsPermanent(err) != tc.permanent {
				t.Errorf("UserEvent() = %v, want an error: %t, a permanent one: %t", err, tc.wantErr, tc.permanent)
			}

			if len(conversations.deleted) != tc.deletes || (tc.deletes > 0 && conversations.deleted[0] != userID) {
				t.Errorf("deleted the conversations of %v", conversations.deleted)
			}
		})
	}
}
