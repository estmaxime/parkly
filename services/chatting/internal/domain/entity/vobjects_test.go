package entity_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
)

func TestValueObjectIDs_ParseAndString(t *testing.T) {
	t.Parallel()

	raw := uuid.New()
	rawString := raw.String()
	testCases := []struct {
		name      string
		parse     func(string) (string, uuid.UUID, error)
		generated func() uuid.UUID
	}{
		{
			name: "user",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := entity.NewUserIDFromString(value)

				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return entity.NewUserID().UUID() },
		},
		{
			name: "conversation",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := entity.NewConversationIDFromString(value)

				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return entity.NewConversationID().UUID() },
		},
		{
			name: "message",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := entity.NewMessageIDFromString(value)

				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return entity.NewMessageID().UUID() },
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			stringID, parsedUUID, err := testCase.parse(rawString)
			if err != nil {
				t.Fatalf("parse valid id: %v", err)
			}

			if stringID != rawString || parsedUUID != raw {
				t.Fatalf("unexpected parsed id: string=%s uuid=%s", stringID, parsedUUID)
			}

			if generated := testCase.generated(); generated.Version() != 7 {
				t.Fatalf("generated id %s is not a UUIDv7", generated)
			}

			if _, _, err = testCase.parse("bad"); err == nil {
				t.Fatal("expected parse error for invalid uuid")
			}
		})
	}
}
