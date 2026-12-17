package aggregate_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/errs"
)

func TestMessage_NewMessageValidation(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name    string
		content string
		wantErr error
	}{
		{name: "valid", content: "hello"},
		{name: "empty", content: "   ", wantErr: errs.ErrEmptyMessageContent},
		{name: "too long", content: strings.Repeat("a", 4001), wantErr: errs.ErrMessageContentTooLong},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			msg, err := aggregate.NewMessage(entity.NewConversationID(), entity.NewUserID(), testCase.content)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if testCase.wantErr == nil && msg.Status != entity.MessageStatusSent {
				t.Fatalf("expected sent status, got %s", msg.Status)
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
		t.Fatalf("unexpected sender check")
	}

	if err = msg.UpdateContent("updated"); err != nil {
		t.Fatalf("UpdateContent returned error: %v", err)
	}
	if msg.Content != "updated" || !msg.IsEdited || msg.EditedAt == nil {
		t.Fatalf("expected edited message, got %+v", msg)
	}

	if err = msg.UpdateContent(""); !errors.Is(err, errs.ErrEmptyMessageContent) {
		t.Fatalf("expected empty-content error, got %v", err)
	}
}
