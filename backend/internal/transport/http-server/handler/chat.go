package handler

import (
	"context"
	"github.com/PureTeamLead/parkly/internal/application"
	"net/http"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

var (
	_ ConversationService = (*application.ConversationService)(nil)
	_ MessageService      = (*application.MessageService)(nil)
)

type ConversationService interface {
	GetOrCreate(ctx context.Context, senderID, recipientID uuid.UUID) (*aggregate.Conversation, error)
	GetConversation(ctx context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error)
	GetInbox(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error)
	DeleteInbox(ctx context.Context, userID uuid.UUID) error
	DeleteConversation(ctx context.Context, convID uuid.UUID) error
	DeleteConversationForUser(ctx context.Context, convID, userID uuid.UUID) error
}

type MessageService interface {
	SendMessage(ctx context.Context, convID, senderID uuid.UUID, content string) (*aggregate.Message, error)
	GetMessages(ctx context.Context, convID, requesterID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error)
	MarkRead(ctx context.Context, msgID, readerID uuid.UUID) error
	EditMessage(ctx context.Context, msgID, senderID uuid.UUID, newContent string) error
	DeleteMessage(ctx context.Context, msgID, senderID uuid.UUID) error
	MarkDelivered(ctx context.Context, msgID uuid.UUID) error
	GetUnreadCount(ctx context.Context, convID, readerID uuid.UUID) (int64, error)
	GetMessage(ctx context.Context, msgID uuid.UUID) (*aggregate.Message, error)
}

type ChatPresenceNotifier interface {
	NotifyConversationPresence(conv *aggregate.Conversation)
}

type ChatHandler struct {
	msgSvc           MessageService
	convSvc          ConversationService
	presenceNotifier ChatPresenceNotifier
	l                *zap.Logger
}

func NewChatHandler(
	convSvc ConversationService,
	msgSvc MessageService,
	presenceNotifier ChatPresenceNotifier,
	l *zap.Logger,
) *ChatHandler {
	return &ChatHandler{
		msgSvc:           msgSvc,
		convSvc:          convSvc,
		presenceNotifier: presenceNotifier,
		l:                l,
	}
}

func (h *ChatHandler) GetInbox(e echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetInbox")

	userID, ok := utils.GetUserID(e.Request().Context())
	if !ok {
		return unauthorized(e, logging)
	}

	var q request.GetInbox
	if err := e.Bind(&q); err != nil {
		return badRequest(e, logging, err, "invalid query params")
	}
	if err := e.Validate(&q); err != nil {
		return validationError(e, logging, err)
	}

	convs, err := h.convSvc.GetInbox(e.Request().Context(), userID, q.Limit, q.Offset)
	if err != nil {
		return handleError(e, err, logging)
	}

	logging.Info("inbox fetched", zap.String("user_id", userID.String()), zap.Int("count", len(convs)))
	return e.JSON(http.StatusOK, response.NewOkResponse("inbox fetched", response.ConversationsFromEntities(convs)))
}

func (h *ChatHandler) GetConversation(e echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetConversation")

	userID, ok := utils.GetUserID(e.Request().Context())
	if !ok {
		return unauthorized(e, logging)
	}

	var q request.GetConversationMessages
	if err := e.Bind(&q); err != nil {
		return badRequest(e, logging, err, "invalid request")
	}
	if err := e.Validate(&q); err != nil {
		return validationError(e, logging, err)
	}
	convID, _ := uuid.Parse(q.ConversationID)

	conv, err := h.convSvc.GetConversation(e.Request().Context(), convID, userID)
	if err != nil {
		return handleError(e, err, logging)
	}

	messages, err := h.msgSvc.GetMessages(e.Request().Context(), convID, userID, q.Limit, q.Offset)
	if err != nil {
		return handleError(e, err, logging)
	}

	logging.Info("conversation fetched",
		zap.String("user_id", userID.String()),
		zap.String("conversation_id", q.ConversationID),
		zap.Int("message_count", len(messages)),
	)
	return e.JSON(http.StatusOK, response.NewOkResponse(
		"conversation fetched",
		response.ConversationDetailsFromEntities(conv, messages),
	))
}

func (h *ChatHandler) SendMessage(e echo.Context) error {
	logging := loggerWithUsecase(h.l, "SendMessage")

	userID, ok := utils.GetUserID(e.Request().Context())
	if !ok {
		return unauthorized(e, logging)
	}

	var req request.SendMessage
	if err := e.Bind(&req); err != nil {
		return badRequest(e, logging, err, "invalid send message request")
	}
	if err := e.Validate(&req); err != nil {
		return validationError(e, logging, err)
	}
	convID, _ := uuid.Parse(req.ConversationID)

	msg, err := h.msgSvc.SendMessage(e.Request().Context(), convID, userID, req.Content)
	if err != nil {
		return handleError(e, err, logging)
	}

	logging.Info("message sent",
		zap.String("user_id", userID.String()),
		zap.String("conversation_id", req.ConversationID),
		zap.String("message_id", msg.ID.String()),
	)
	return e.JSON(http.StatusCreated, response.NewOkResponse("message sent", response.MessageFromEntity(msg)))
}

func (h *ChatHandler) CreateConversation(e echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateConversation")

	userID, ok := utils.GetUserID(e.Request().Context())
	if !ok {
		return unauthorized(e, logging)
	}

	var req request.CreateConversation
	if err := e.Bind(&req); err != nil {
		return badRequest(e, logging, err, "invalid create conversation request")
	}
	if err := e.Validate(&req); err != nil {
		return badRequest(e, logging, err, "invalid create conversation request")
	}

	recipientID, err := uuid.Parse(req.RecipientID)
	if err != nil {
		return badRequest(e, logging, err, "invalid recipient id")
	}

	conv, err := h.convSvc.GetOrCreate(e.Request().Context(), userID, recipientID)
	if err != nil {
		return handleError(e, err, logging)
	}

	logging.Info("conversation ready",
		zap.String("user_id", userID.String()),
		zap.String("conversation_id", conv.ID.String()),
		zap.String("recipient_id", recipientID.String()),
	)

	if h.presenceNotifier != nil {
		h.presenceNotifier.NotifyConversationPresence(conv)
	}

	return e.JSON(http.StatusCreated, response.NewOkResponse("conversation ready", response.ConversationFromEntity(conv)))
}

// DeleteConversationForAll deletes a conversation for both participants.
// Regular users may call this only if they are a participant; admins may delete any conversation.
func (h *ChatHandler) DeleteConversationForAll(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteConversationForAll")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	var cp request.ConversationParam
	if err := c.Bind(&cp); err != nil {
		return badRequest(c, logging, err, "invalid conversation_id")
	}
	if err := c.Validate(&cp); err != nil {
		return validationError(c, logging, err)
	}
	convID, _ := uuid.Parse(cp.ConversationID)

	role, _ := utils.GetUserRole(c.Request().Context())
	if role != string(entity.AdminRole) {
		if _, err := h.convSvc.GetConversation(c.Request().Context(), convID, userID); err != nil {
			return handleError(c, err, logging)
		}
	}

	if err := h.convSvc.DeleteConversation(c.Request().Context(), convID); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("conversation deleted for all",
		zap.String("conversation_id", cp.ConversationID),
		zap.String("user_id", userID.String()),
		zap.String("role", role),
	)
	return c.JSON(http.StatusOK, response.NewOkResponse("conversation deleted", nil))
}

// DeleteConversationForMe soft-deletes the conversation for the calling user only.
func (h *ChatHandler) DeleteConversationForMe(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteConversationForMe")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	var cp request.ConversationParam
	if err := c.Bind(&cp); err != nil {
		return badRequest(c, logging, err, "invalid conversation_id")
	}
	if err := c.Validate(&cp); err != nil {
		return validationError(c, logging, err)
	}
	convID, _ := uuid.Parse(cp.ConversationID)

	if err := h.convSvc.DeleteConversationForUser(c.Request().Context(), convID, userID); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("conversation deleted for user",
		zap.String("conversation_id", cp.ConversationID),
		zap.String("user_id", userID.String()),
	)
	return c.JSON(http.StatusOK, response.NewOkResponse("conversation deleted for you", nil))
}

// DeleteMessage soft-deletes a single message. Only the original sender may delete their message.
func (h *ChatHandler) DeleteMessage(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteMessage")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	var mp request.MessageParam
	if err := c.Bind(&mp); err != nil {
		return badRequest(c, logging, err, "invalid message_id")
	}
	if err := c.Validate(&mp); err != nil {
		return validationError(c, logging, err)
	}
	msgID, _ := uuid.Parse(mp.MessageID)

	if err := h.msgSvc.DeleteMessage(c.Request().Context(), msgID, userID); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("message deleted",
		zap.String("message_id", mp.MessageID),
		zap.String("user_id", userID.String()),
	)
	return c.JSON(http.StatusOK, response.NewOkResponse("message deleted", nil))
}
