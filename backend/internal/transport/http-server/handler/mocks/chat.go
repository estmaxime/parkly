package mocks

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/google/uuid"
)

type FakeConversationService struct {
	GetOrCreateFn        func(ctx context.Context, senderID, recipientID uuid.UUID) (*aggregate.Conversation, error)
	GetConversationFn    func(ctx context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error)
	GetInboxFn           func(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error)
	DeleteInboxFn        func(ctx context.Context, userID uuid.UUID) error
	DeleteConversationFn func(ctx context.Context, convID uuid.UUID) error
}

func (f *FakeConversationService) GetOrCreate(ctx context.Context, senderID, recipientID uuid.UUID) (*aggregate.Conversation, error) {
	if f.GetOrCreateFn != nil {
		return f.GetOrCreateFn(ctx, senderID, recipientID)
	}
	return nil, nil
}

func (f *FakeConversationService) GetConversation(ctx context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error) {
	if f.GetConversationFn != nil {
		return f.GetConversationFn(ctx, convID, requesterID)
	}
	return nil, nil
}

func (f *FakeConversationService) GetInbox(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error) {
	if f.GetInboxFn != nil {
		return f.GetInboxFn(ctx, userID, limit, offset)
	}
	return nil, nil
}

func (f *FakeConversationService) DeleteInbox(ctx context.Context, userID uuid.UUID) error {
	if f.DeleteInboxFn != nil {
		return f.DeleteInboxFn(ctx, userID)
	}
	return nil
}

func (f *FakeConversationService) DeleteConversation(ctx context.Context, convID uuid.UUID) error {
	if f.DeleteConversationFn != nil {
		return f.DeleteConversationFn(ctx, convID)
	}
	return nil
}

type FakeMessageService struct {
	SendMessageFn          func(ctx context.Context, convID, senderID uuid.UUID, content string) (*aggregate.Message, error)
	GetMessagesFn          func(ctx context.Context, convID, requesterID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error)
	MarkConversationReadFn func(ctx context.Context, convID, readerID uuid.UUID) error
	EditMessageFn          func(ctx context.Context, msgID, senderID uuid.UUID, newContent string) error
	DeleteMessageFn        func(ctx context.Context, msgID, senderID uuid.UUID) error
	MarkDeliveredFn        func(ctx context.Context, msgID uuid.UUID) error
	GetUnreadCountFn       func(ctx context.Context, convID, readerID uuid.UUID) (int64, error)
}

func (f *FakeMessageService) SendMessage(ctx context.Context, convID, senderID uuid.UUID, content string) (*aggregate.Message, error) {
	if f.SendMessageFn != nil {
		return f.SendMessageFn(ctx, convID, senderID, content)
	}
	return nil, nil
}

func (f *FakeMessageService) GetMessages(ctx context.Context, convID, requesterID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error) {
	if f.GetMessagesFn != nil {
		return f.GetMessagesFn(ctx, convID, requesterID, limit, offset)
	}
	return nil, nil
}

func (f *FakeMessageService) MarkConversationRead(ctx context.Context, convID, readerID uuid.UUID) error {
	if f.MarkConversationReadFn != nil {
		return f.MarkConversationReadFn(ctx, convID, readerID)
	}
	return nil
}

func (f *FakeMessageService) EditMessage(ctx context.Context, msgID, senderID uuid.UUID, newContent string) error {
	if f.EditMessageFn != nil {
		return f.EditMessageFn(ctx, msgID, senderID, newContent)
	}
	return nil
}

func (f *FakeMessageService) DeleteMessage(ctx context.Context, msgID, senderID uuid.UUID) error {
	if f.DeleteMessageFn != nil {
		return f.DeleteMessageFn(ctx, msgID, senderID)
	}
	return nil
}

func (f *FakeMessageService) MarkDelivered(ctx context.Context, msgID uuid.UUID) error {
	if f.MarkDeliveredFn != nil {
		return f.MarkDeliveredFn(ctx, msgID)
	}
	return nil
}

func (f *FakeMessageService) GetUnreadCount(ctx context.Context, convID, readerID uuid.UUID) (int64, error) {
	if f.GetUnreadCountFn != nil {
		return f.GetUnreadCountFn(ctx, convID, readerID)
	}
	return 0, nil
}
