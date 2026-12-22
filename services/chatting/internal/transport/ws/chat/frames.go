package chat

import (
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/apiconv"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
)

func newMessageFrame(msg *aggregate.Message) oapi.ChatNewMessageFrame {
	return oapi.ChatNewMessageFrame{Type: oapi.NewMessage, Data: apiconv.Message(msg)}
}

func messageSentFrame(msg *aggregate.Message, clientMessageID *string) oapi.ChatMessageSentFrame {
	var frame oapi.ChatMessageSentFrame

	frame.Type = oapi.MessageSent
	frame.Data.Message = apiconv.Message(msg)
	frame.Data.ClientMessageId = clientMessageID

	return frame
}

func markedDeliveredFrame(msg *aggregate.Message) oapi.ChatMarkedDeliveredFrame {
	return oapi.ChatMarkedDeliveredFrame{Type: oapi.MarkedDelivered, Data: apiconv.MessageRef(msg)}
}

func markedReadFrame(msg *aggregate.Message, readerID uuid.UUID) oapi.ChatMarkedReadFrame {
	var frame oapi.ChatMarkedReadFrame

	frame.Type = oapi.MarkedRead
	frame.Data.ConversationId = msg.ConversationID.UUID()
	frame.Data.MessageId = msg.ID.UUID()
	frame.Data.ReaderId = readerID

	return frame
}

func editedMessageFrame(msg *aggregate.Message) oapi.ChatEditedMessageFrame {
	var frame oapi.ChatEditedMessageFrame

	frame.Type = oapi.EditedMessage
	frame.Data.ConversationId = msg.ConversationID.UUID()
	frame.Data.MessageId = msg.ID.UUID()
	frame.Data.Content = msg.Content

	if msg.EditedAt != nil {
		frame.Data.EditedAt = *msg.EditedAt
	}

	return frame
}

func deletedMessageFrame(msg *aggregate.Message) oapi.ChatDeletedMessageFrame {
	return oapi.ChatDeletedMessageFrame{Type: oapi.DeletedMessage, Data: apiconv.MessageRef(msg)}
}

func conversationUpdatedFrame(convID uuid.UUID) oapi.ChatConversationUpdatedFrame {
	var frame oapi.ChatConversationUpdatedFrame

	frame.Type = oapi.ConversationUpdated
	frame.Data.ConversationId = convID

	return frame
}

func presenceFrame(userID uuid.UUID, online bool) oapi.ChatPresenceUpdateFrame {
	var frame oapi.ChatPresenceUpdateFrame

	frame.Type = oapi.PresenceUpdate
	frame.Data.UserId = userID
	frame.Data.Status = oapi.Offline

	if online {
		frame.Data.Status = oapi.Online
	}

	return frame
}

func pongFrame(at time.Time) oapi.ChatPongFrame {
	var frame oapi.ChatPongFrame

	frame.Type = oapi.Pong
	frame.Data.At = at.UTC()

	return frame
}

func errorFrame(message string, clientMessageID *string) oapi.ChatErrorFrame {
	var frame oapi.ChatErrorFrame

	frame.Type = oapi.Error
	frame.Data.Message = message
	frame.Data.ClientMessageId = clientMessageID

	return frame
}
