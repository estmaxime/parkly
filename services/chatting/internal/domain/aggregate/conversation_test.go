package aggregate_test

import (
	"testing"
	"time"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
)

func TestConversation_Participants(t *testing.T) {
	t.Parallel()

	user1 := entity.NewUserID()
	user2 := entity.NewUserID()
	other := entity.NewUserID()
	removed := time.Now()
	conversation := &aggregate.Conversation{
		ID:             entity.NewConversationID(),
		User1ID:        user1,
		User2ID:        user2,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		DeletedAtUser1: nil,
		DeletedAtUser2: &removed,
	}

	testCases := []struct {
		name        string
		userID      entity.UserID
		participant bool
		inInbox     bool
		otherUser   entity.UserID
	}{
		{name: "first user", userID: user1, participant: true, inInbox: true, otherUser: user2},
		{name: "second user removed it", userID: user2, participant: true, inInbox: false, otherUser: user1},
		{name: "outside user", userID: other, participant: false, inInbox: false, otherUser: user1},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if conversation.IsParticipant(testCase.userID) != testCase.participant {
				t.Fatal("unexpected participant result")
			}

			if conversation.InInboxOf(testCase.userID) != testCase.inInbox {
				t.Fatal("unexpected inbox result")
			}

			if got := conversation.OtherParticipant(testCase.userID); got != testCase.otherUser {
				t.Fatalf("expected other user %s, got %s", testCase.otherUser, got)
			}
		})
	}
}
