package aggregate_test

import (
	"strings"
	"testing"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMessage(t *testing.T) {
	t.Parallel()

	convID := entity.NewConversationID()
	senderID := entity.NewUserID()

	tests := []struct {
		name    string
		content string
		wantErr error
	}{
		{
			name:    "success",
			content: "Hello, is this spot available?",
		},
		{
			name:    "whitespace-only content",
			content: "   ",
			wantErr: errs.ErrEmptyMessageContent,
		},
		{
			name:    "empty content",
			content: "",
			wantErr: errs.ErrEmptyMessageContent,
		},
		{
			name:    "content at max length",
			content: strings.Repeat("a", 4000),
		},
		{
			name:    "content exceeds max length",
			content: strings.Repeat("a", 4001),
			wantErr: errs.ErrMessageContentTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m, err := aggregate.NewMessage(convID, senderID, tt.content)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, m)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, m)
			assert.Equal(t, entity.MessageStatusSent, m.Status)
			assert.Equal(t, convID, m.ConversationID)
			assert.Equal(t, senderID, m.SenderID)
			assert.False(t, m.IsEdited)
			assert.Nil(t, m.EditedAt)
		})
	}
}

func TestMessage_UpdateContent(t *testing.T) {
	t.Parallel()

	convID := entity.NewConversationID()
	senderID := entity.NewUserID()

	t.Run("success marks as edited", func(t *testing.T) {
		t.Parallel()
		m, _ := aggregate.NewMessage(convID, senderID, "original")
		require.NoError(t, m.UpdateContent("updated content"))
		assert.Equal(t, "updated content", m.Content)
		assert.True(t, m.IsEdited)
		assert.NotNil(t, m.EditedAt)
	})

	t.Run("empty content returns error", func(t *testing.T) {
		t.Parallel()
		m, _ := aggregate.NewMessage(convID, senderID, "original")
		err := m.UpdateContent("")
		assert.ErrorIs(t, err, errs.ErrEmptyMessageContent)
		assert.False(t, m.IsEdited)
	})

	t.Run("too long content returns error", func(t *testing.T) {
		t.Parallel()
		m, _ := aggregate.NewMessage(convID, senderID, "original")
		err := m.UpdateContent(strings.Repeat("x", 4001))
		assert.ErrorIs(t, err, errs.ErrMessageContentTooLong)
		assert.Equal(t, "original", m.Content)
	})
}

func TestMessage_IsSentBy(t *testing.T) {
	t.Parallel()

	senderID := entity.NewUserID()
	otherID := entity.NewUserID()
	m, _ := aggregate.NewMessage(entity.NewConversationID(), senderID, "hi")

	assert.True(t, m.IsSentBy(senderID))
	assert.False(t, m.IsSentBy(otherID))
}
