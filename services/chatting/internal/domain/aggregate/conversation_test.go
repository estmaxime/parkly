package aggregate_test

import (
	"testing"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
)

func TestConversation_Participants(t *testing.T) {
	t.Parallel()
	user1 := entity.NewUserID()
	user2 := entity.NewUserID()
	other := entity.NewUserID()
	conversation := &aggregate.Conversation{User1ID: user1, User2ID: user2}

	testCases := []struct {
		name        string
		userID      entity.UserID
		participant bool
		otherUser   entity.UserID
	}{
		{name: "first user", userID: user1, participant: true, otherUser: user2},
		{name: "second user", userID: user2, participant: true, otherUser: user1},
		{name: "outside user", userID: other, participant: false, otherUser: user1},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if conversation.IsParticipant(testCase.userID) != testCase.participant {
				t.Fatalf("unexpected participant result")
			}
			if got := conversation.OtherParticipant(testCase.userID); got != testCase.otherUser {
				t.Fatalf("expected other user %s, got %s", testCase.otherUser, got)
			}
		})
	}
}
