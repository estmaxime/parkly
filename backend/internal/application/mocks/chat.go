package mocks

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type FakeConversationRepo struct {
	GetOrCreateFn       func(ctx context.Context, userAID, userBID uuid.UUID) (*aggregate.Conversation, error)
	GetByIDFn           func(ctx context.Context, id uuid.UUID) (*aggregate.Conversation, error)
	GetByIDForUserFn    func(ctx context.Context, convID, userID uuid.UUID) (*aggregate.Conversation, error)
	GetByUserIDFn       func(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error)
	DeleteInboxFn       func(ctx context.Context, userID uuid.UUID) error
	DeleteByIDFn        func(ctx context.Context, convID uuid.UUID) error
	DeleteByIDForUserFn func(ctx context.Context, convID, userID uuid.UUID) error
}

func (f *FakeConversationRepo) GetOrCreate(ctx context.Context, userAID, userBID uuid.UUID) (*aggregate.Conversation, error) {
	if f.GetOrCreateFn != nil {
		return f.GetOrCreateFn(ctx, userAID, userBID)
	}
	return nil, nil
}

func (f *FakeConversationRepo) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Conversation, error) {
	if f.GetByIDFn != nil {
		return f.GetByIDFn(ctx, id)
	}
	return nil, nil
}

func (f *FakeConversationRepo) GetByIDForUser(ctx context.Context, convID, userID uuid.UUID) (*aggregate.Conversation, error) {
	if f.GetByIDForUserFn != nil {
		return f.GetByIDForUserFn(ctx, convID, userID)
	}
	return nil, nil
}

func (f *FakeConversationRepo) GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error) {
	if f.GetByUserIDFn != nil {
		return f.GetByUserIDFn(ctx, userID, limit, offset)
	}
	return nil, nil
}

func (f *FakeConversationRepo) DeleteInbox(ctx context.Context, userID uuid.UUID) error {
	if f.DeleteInboxFn != nil {
		return f.DeleteInboxFn(ctx, userID)
	}
	return nil
}

func (f *FakeConversationRepo) DeleteByID(ctx context.Context, convID uuid.UUID) error {
	if f.DeleteByIDFn != nil {
		return f.DeleteByIDFn(ctx, convID)
	}
	return nil
}

func (f *FakeConversationRepo) DeleteByIDForUser(ctx context.Context, convID, userID uuid.UUID) error {
	if f.DeleteByIDForUserFn != nil {
		return f.DeleteByIDForUserFn(ctx, convID, userID)
	}
	return nil
}

type FakeConversationCache struct {
	SetConversationFn        func(ctx context.Context, conv *aggregate.Conversation) error
	GetConversationFn        func(ctx context.Context, id uuid.UUID) (*aggregate.Conversation, error)
	SetInboxFn               func(ctx context.Context, userID uuid.UUID, convs []*aggregate.Conversation) error
	GetInboxFn               func(ctx context.Context, userID uuid.UUID) ([]*aggregate.Conversation, error)
	InvalidateConversationFn func(ctx context.Context, convID, user1ID, user2ID uuid.UUID) error
	InvalidateInboxFn        func(ctx context.Context, userID uuid.UUID) error
}

func (f *FakeConversationCache) SetConversation(ctx context.Context, conv *aggregate.Conversation) error {
	if f.SetConversationFn != nil {
		return f.SetConversationFn(ctx, conv)
	}
	return nil
}

func (f *FakeConversationCache) GetConversation(ctx context.Context, id uuid.UUID) (*aggregate.Conversation, error) {
	if f.GetConversationFn != nil {
		return f.GetConversationFn(ctx, id)
	}
	return nil, errCacheMiss
}

func (f *FakeConversationCache) SetInbox(ctx context.Context, userID uuid.UUID, convs []*aggregate.Conversation) error {
	if f.SetInboxFn != nil {
		return f.SetInboxFn(ctx, userID, convs)
	}
	return nil
}

func (f *FakeConversationCache) GetInbox(ctx context.Context, userID uuid.UUID) ([]*aggregate.Conversation, error) {
	if f.GetInboxFn != nil {
		return f.GetInboxFn(ctx, userID)
	}
	return nil, errCacheMiss
}

func (f *FakeConversationCache) InvalidateConversation(ctx context.Context, convID, user1ID, user2ID uuid.UUID) error {
	if f.InvalidateConversationFn != nil {
		return f.InvalidateConversationFn(ctx, convID, user1ID, user2ID)
	}
	return nil
}

func (f *FakeConversationCache) InvalidateInbox(ctx context.Context, userID uuid.UUID) error {
	if f.InvalidateInboxFn != nil {
		return f.InvalidateInboxFn(ctx, userID)
	}
	return nil
}

type FakeMessageRepo struct {
	CreateFn                 func(ctx context.Context, msg *aggregate.Message) error
	GetByIDFn                func(ctx context.Context, id uuid.UUID) (*aggregate.Message, error)
	GetByConversationIDFn    func(ctx context.Context, convID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error)
	MarkDeliveredFn          func(ctx context.Context, id uuid.UUID) error
	MarkReadFn               func(ctx context.Context, msgID, readerID uuid.UUID) error
	MarkReadByConversationFn func(ctx context.Context, convID, readerID uuid.UUID) error
	EditFn                   func(ctx context.Context, id uuid.UUID, content string) error
	DeleteFn                 func(ctx context.Context, id uuid.UUID) error
	GetUnreadCountFn         func(ctx context.Context, convID, readerID uuid.UUID) (int64, error)
}

func (f *FakeMessageRepo) Create(ctx context.Context, msg *aggregate.Message) error {
	if f.CreateFn != nil {
		return f.CreateFn(ctx, msg)
	}
	return nil
}

func (f *FakeMessageRepo) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Message, error) {
	if f.GetByIDFn != nil {
		return f.GetByIDFn(ctx, id)
	}
	return nil, nil
}

func (f *FakeMessageRepo) GetByConversationID(ctx context.Context, convID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error) {
	if f.GetByConversationIDFn != nil {
		return f.GetByConversationIDFn(ctx, convID, limit, offset)
	}
	return nil, nil
}

func (f *FakeMessageRepo) MarkDelivered(ctx context.Context, id uuid.UUID) error {
	if f.MarkDeliveredFn != nil {
		return f.MarkDeliveredFn(ctx, id)
	}
	return nil
}

func (f *FakeMessageRepo) MarkRead(ctx context.Context, msgID, readerID uuid.UUID) error {
	if f.MarkReadFn != nil {
		return f.MarkReadFn(ctx, msgID, readerID)
	}
	return nil
}

func (f *FakeMessageRepo) MarkReadByConversation(ctx context.Context, convID, readerID uuid.UUID) error {
	if f.MarkReadByConversationFn != nil {
		return f.MarkReadByConversationFn(ctx, convID, readerID)
	}
	return nil
}

func (f *FakeMessageRepo) Edit(ctx context.Context, id uuid.UUID, content string) error {
	if f.EditFn != nil {
		return f.EditFn(ctx, id, content)
	}
	return nil
}

func (f *FakeMessageRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if f.DeleteFn != nil {
		return f.DeleteFn(ctx, id)
	}
	return nil
}

func (f *FakeMessageRepo) GetUnreadCount(ctx context.Context, convID, readerID uuid.UUID) (int64, error) {
	if f.GetUnreadCountFn != nil {
		return f.GetUnreadCountFn(ctx, convID, readerID)
	}
	return 0, nil
}

type FakeMessageCache struct {
	AddMessageFn                     func(ctx context.Context, msg *aggregate.Message) error
	GetMessageFn                     func(ctx context.Context, id uuid.UUID) (*aggregate.Message, error)
	GetMessagesFn                    func(ctx context.Context, convID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error)
	UpdateMessageFn                  func(ctx context.Context, msg *aggregate.Message) error
	RemoveMessageFn                  func(ctx context.Context, msgID, convID uuid.UUID) error
	InvalidateConversationMessagesFn func(ctx context.Context, convID uuid.UUID) error
	IncrUnreadFn                     func(ctx context.Context, convID, readerID uuid.UUID) error
	DecrUnreadFn                     func(ctx context.Context, convID, readerID uuid.UUID) error
	ResetUnreadFn                    func(ctx context.Context, convID, readerID uuid.UUID) error
	GetUnreadCountFn                 func(ctx context.Context, convID, readerID uuid.UUID) (int64, error)
}

func (f *FakeMessageCache) AddMessage(ctx context.Context, msg *aggregate.Message) error {
	if f.AddMessageFn != nil {
		return f.AddMessageFn(ctx, msg)
	}
	return nil
}

func (f *FakeMessageCache) GetMessage(ctx context.Context, id uuid.UUID) (*aggregate.Message, error) {
	if f.GetMessageFn != nil {
		return f.GetMessageFn(ctx, id)
	}
	return nil, errCacheMiss
}

func (f *FakeMessageCache) GetMessages(ctx context.Context, convID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error) {
	if f.GetMessagesFn != nil {
		return f.GetMessagesFn(ctx, convID, limit, offset)
	}
	return nil, errCacheMiss
}

func (f *FakeMessageCache) UpdateMessage(ctx context.Context, msg *aggregate.Message) error {
	if f.UpdateMessageFn != nil {
		return f.UpdateMessageFn(ctx, msg)
	}
	return nil
}

func (f *FakeMessageCache) RemoveMessage(ctx context.Context, msgID, convID uuid.UUID) error {
	if f.RemoveMessageFn != nil {
		return f.RemoveMessageFn(ctx, msgID, convID)
	}
	return nil
}

func (f *FakeMessageCache) InvalidateConversationMessages(ctx context.Context, convID uuid.UUID) error {
	if f.InvalidateConversationMessagesFn != nil {
		return f.InvalidateConversationMessagesFn(ctx, convID)
	}
	return nil
}

func (f *FakeMessageCache) IncrUnread(ctx context.Context, convID, readerID uuid.UUID) error {
	if f.IncrUnreadFn != nil {
		return f.IncrUnreadFn(ctx, convID, readerID)
	}
	return nil
}

func (f *FakeMessageCache) DecrUnread(ctx context.Context, convID, readerID uuid.UUID) error {
	if f.DecrUnreadFn != nil {
		return f.DecrUnreadFn(ctx, convID, readerID)
	}
	return nil
}

func (f *FakeMessageCache) ResetUnread(ctx context.Context, convID, readerID uuid.UUID) error {
	if f.ResetUnreadFn != nil {
		return f.ResetUnreadFn(ctx, convID, readerID)
	}
	return nil
}

func (f *FakeMessageCache) GetUnreadCount(ctx context.Context, convID, readerID uuid.UUID) (int64, error) {
	if f.GetUnreadCountFn != nil {
		return f.GetUnreadCountFn(ctx, convID, readerID)
	}
	return 0, nil
}

type FakeConversationAccessor struct {
	GetConversationFn func(ctx context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error)
}

func (f *FakeConversationAccessor) GetConversation(ctx context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error) {
	if f.GetConversationFn != nil {
		return f.GetConversationFn(ctx, convID, requesterID)
	}
	return nil, nil
}

type FakeConversationUserRepo struct {
	GetByIDFn func(ctx context.Context, userID entity.UserID) (*entity.User, error)
}

func (f *FakeConversationUserRepo) GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error) {
	if f.GetByIDFn != nil {
		return f.GetByIDFn(ctx, userID)
	}
	return nil, nil
}
