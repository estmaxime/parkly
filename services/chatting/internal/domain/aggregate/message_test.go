package aggregate_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/errs"
)

func TestMessage_NewMessageValidation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		want    string
		wantErr error
	}{
		{name: "valid", content: "hello", want: "hello", wantErr: nil},
		{name: "trimmed", content: "  hello \n", want: "hello", wantErr: nil},
		{name: "empty", content: "   ", want: "", wantErr: errs.ErrEmptyMessageContent},
		{name: "too long", content: strings.Repeat("a", 4001), want: "", wantErr: errs.ErrMessageContentTooLong},
		// The limit counts characters, as the API's maxLength does, not bytes.
		{name: "multibyte at the limit", content: strings.Repeat("ж", 4000), want: strings.Repeat("ж", 4000), wantErr: nil},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			msg, err := aggregate.NewMessage(entity.NewConversationID(), entity.NewUserID(), testCase.content)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}

			if testCase.wantErr != nil {
				return
			}

			if msg.Status != entity.MessageStatusSent || msg.Content != testCase.want {
				t.Fatalf("unexpected message %+v", msg)
			}
		})
	}
}

func TestMessage_UpdateContentAndSender(t *testing.T) {
	t.Parallel()

	senderID := entity.NewUserID()

	msg, err := aggregate.NewMessage(entity.NewConversationID(), senderID, "hello")
	if err != nil {
		t.Fatalf("NewMessage returned error: %v", err)
	}

	if !msg.IsSentBy(senderID) || msg.IsSentBy(entity.NewUserID()) {
		t.Fatal("unexpected sender check")
	}

	if err = msg.UpdateContent(" updated "); err != nil {
		t.Fatalf("UpdateContent returned error: %v", err)
	}

	if msg.Content != "updated" || !msg.IsEdited || msg.EditedAt == nil {
		t.Fatalf("expected edited message, got %+v", msg)
	}

	if err = msg.UpdateContent(""); !errors.Is(err, errs.ErrEmptyMessageContent) {
		t.Fatalf("expected empty-content error, got %v", err)
	}
}

// Postgres keeps microseconds, so a message must carry the times it will read back with.
func TestMessage_TimesAtStoredPrecision(t *testing.T) {
	t.Parallel()

	for range 50 {
		msg, err := aggregate.NewMessage(entity.NewConversationID(), entity.NewUserID(), "hello")
		if err != nil {
			t.Fatalf("NewMessage returned error: %v", err)
		}

		if err = msg.UpdateContent("edited"); err != nil {
			t.Fatalf("UpdateContent returned error: %v", err)
		}

		if !msg.SentAt.Equal(msg.SentAt.Truncate(time.Microsecond)) {
			t.Fatalf("SentAt %s is finer than microseconds", msg.SentAt.Format(time.RFC3339Nano))
		}

		if !msg.EditedAt.Equal(msg.EditedAt.Truncate(time.Microsecond)) {
			t.Fatalf("EditedAt %s is finer than microseconds", msg.EditedAt.Format(time.RFC3339Nano))
		}
	}
}
