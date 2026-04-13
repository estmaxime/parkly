package handler

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"golang.org/x/net/websocket"
)

type ConversationService interface {
	GetOrCreate(ctx context.Context, senderID, recipientID uuid.UUID) (*aggregate.Conversation, error)
	GetConversation(ctx context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error)
	GetInbox(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error)
	DeleteInbox(ctx context.Context, userID uuid.UUID) error
	DeleteConversation(ctx context.Context, convID uuid.UUID) error
}

type MessageService interface {
	SendMessage(ctx context.Context, convID, senderID uuid.UUID, content string) (*aggregate.Message, error)
	GetMessages(ctx context.Context, convID, requesterID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error)
	MarkConversationRead(ctx context.Context, convID, readerID uuid.UUID) error
	EditMessage(ctx context.Context, msgID, senderID uuid.UUID, newContent string) error
	DeleteMessage(ctx context.Context, msgID, senderID uuid.UUID) error
	MarkDelivered(ctx context.Context, msgID uuid.UUID) error
	GetUnreadCount(ctx context.Context, convID, readerID uuid.UUID) (int64, error)
}

type ChatHandler struct {
	msgSvc  MessageService
	convSvc ConversationService
	l       *zap.Logger
}

func NewChatHandler(convSvc ConversationService, msgSvc MessageService, l *zap.Logger) *ChatHandler {
	return &ChatHandler{
		msgSvc:  msgSvc,
		convSvc: convSvc,
		l:       l,
	}
}

type wsClientEvent struct {
	Type      string `json:"type"`
	ConvID    string `json:"conversation_id,omitempty"`
	MessageID string `json:"message_id,omitempty"`
	Content   string `json:"content,omitempty"`
	Limit     uint64 `json:"limit,omitempty"`
	Offset    uint64 `json:"offset,omitempty"`
}

type wsServerEvent struct {
	Type    string      `json:"type"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// HandleWS godoc
//
//	@Summary		Open chat websocket
//	@Description	Upgrades the connection to a websocket for real-time chat events.
//	@Tags			Chat
//	@Produce		json
//	@Security		parkly_access
//	@Success		101	{string}	string	"Switching Protocols"
//	@Failure		401	{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/chat/ws [get]
func (h *ChatHandler) HandleWS(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ChatWS")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing authentication"))
	}

	websocket.Handler(func(ws *websocket.Conn) {
		defer ws.Close()

		for {
			var event wsClientEvent
			if err := websocket.JSON.Receive(ws, &event); err != nil {
				if logging != nil {
					logging.Warn("chat websocket receive failed", zap.Error(err), zap.String("user_id", userID.String()))
				}
				return
			}

			if err := h.handleWSEvent(c.Request().Context(), ws, userID, event); err != nil {
				if logging != nil {
					logging.Warn("chat websocket event failed", zap.Error(err), zap.String("type", event.Type), zap.String("user_id", userID.String()))
				}
				_ = websocket.JSON.Send(ws, wsServerEvent{Type: "error", Message: err.Error()})
			}
		}
	}).ServeHTTP(c.Response(), c.Request())

	return nil
}

// GetInbox godoc
//
//	@Summary		Get chat inbox
//	@Description	Returns the authenticated user's conversation inbox.
//	@Tags			Chat
//	@Produce		json
//	@Security		parkly_access
//	@Param			limit	query		int						false	"Page size"
//	@Param			offset	query		int						false	"Page offset"
//	@Success		200		{object}	response.Response		"Inbox fetched"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/chat/inbox [get]
func (h *ChatHandler) GetInbox(e echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetInbox")

	userID, ok := utils.GetUserID(e.Request().Context())
	if !ok {
		return e.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing authentication"))
	}

	var q request.GetInbox
	if err := e.Bind(&q); err != nil {
		return badRequest(e, logging, err, "invalid inbox query")
	}

	convs, err := h.convSvc.GetInbox(e.Request().Context(), userID, q.Limit, q.Offset)
	if err != nil {
		return handleError(e, err, logging)
	}

	return e.JSON(http.StatusOK, response.NewOkResponse("inbox fetched", response.ConversationsFromEntities(convs)))
}

// GetConversation godoc
//
//	@Summary		Get conversation
//	@Description	Returns conversation details and paginated messages for the authenticated user.
//	@Tags			Chat
//	@Produce		json
//	@Security		parkly_access
//	@Param			conversation_id	path		string					true	"Conversation ID (UUID)"
//	@Param			limit			query		int						false	"Page size"
//	@Param			offset			query		int						false	"Page offset"
//	@Success		200				{object}	response.Response		"Conversation fetched"
//	@Failure		400				{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401				{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403				{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404				{object}	response.APIErrorResponse	"Conversation not found"
//	@Failure		500				{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/chat/conversations/{conversation_id} [get]
func (h *ChatHandler) GetConversation(e echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetConversation")

	userID, ok := utils.GetUserID(e.Request().Context())
	if !ok {
		return e.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing authentication"))
	}

	convID, err := parseUUIDParam(e, "conversation_id")
	if err != nil {
		return badRequest(e, logging, err, "invalid conversation id")
	}

	var q request.GetConversationMessages
	if err = e.Bind(&q); err != nil {
		return badRequest(e, logging, err, "invalid conversation query")
	}

	conv, err := h.convSvc.GetConversation(e.Request().Context(), convID, userID)
	if err != nil {
		return handleError(e, err, logging)
	}

	messages, err := h.msgSvc.GetMessages(e.Request().Context(), convID, userID, q.Limit, q.Offset)
	if err != nil {
		return handleError(e, err, logging)
	}

	return e.JSON(http.StatusOK, response.NewOkResponse(
		"conversation fetched",
		response.ConversationDetailsFromEntities(conv, messages),
	))
}

// SendMessage godoc
//
//	@Summary		Send chat message
//	@Description	Sends a message in an existing conversation.
//	@Tags			Chat
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			conversation_id	path		string					true	"Conversation ID (UUID)"
//	@Param			request			body		request.SendMessage		true	"Send message payload"
//	@Success		201				{object}	response.Response		"Message sent"
//	@Failure		400				{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401				{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403				{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404				{object}	response.APIErrorResponse	"Conversation not found"
//	@Failure		500				{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/chat/conversations/{conversation_id}/messages [post]
func (h *ChatHandler) SendMessage(e echo.Context) error {
	logging := loggerWithUsecase(h.l, "SendMessage")

	userID, ok := utils.GetUserID(e.Request().Context())
	if !ok {
		return e.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing authentication"))
	}

	convID, err := parseUUIDParam(e, "conversation_id")
	if err != nil {
		return badRequest(e, logging, err, "invalid conversation id")
	}

	var req request.SendMessage
	if err = e.Bind(&req); err != nil {
		return badRequest(e, logging, err, "invalid send message request")
	}
	if err = e.Validate(&req); err != nil {
		return badRequest(e, logging, err, "invalid send message request")
	}

	msg, err := h.msgSvc.SendMessage(e.Request().Context(), convID, userID, req.Content)
	if err != nil {
		return handleError(e, err, logging)
	}

	return e.JSON(http.StatusCreated, response.NewOkResponse("message sent", response.MessageFromEntity(msg)))
}

// CreateConversation godoc
//
//	@Summary		Create conversation
//	@Description	Creates or fetches a direct conversation between the authenticated user and a recipient.
//	@Tags			Chat
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			request	body		request.CreateConversation	true	"Create conversation payload"
//	@Success		201		{object}	response.Response			"Conversation ready"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/chat/conversations [post]
func (h *ChatHandler) CreateConversation(e echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateConversation")

	userID, ok := utils.GetUserID(e.Request().Context())
	if !ok {
		return e.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing authentication"))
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

	return e.JSON(http.StatusCreated, response.NewOkResponse("conversation ready", response.ConversationFromEntity(conv)))
}

func (h *ChatHandler) handleWSEvent(ctx context.Context, ws *websocket.Conn, userID uuid.UUID, event wsClientEvent) error {
	switch strings.ToLower(strings.TrimSpace(event.Type)) {
	case "ping":
		return websocket.JSON.Send(ws, wsServerEvent{Type: "pong", Data: map[string]string{"at": time.Now().UTC().Format(time.RFC3339Nano)}})
	case "send_message":
		convID, err := parseUUID(event.ConvID, "conversation_id")
		if err != nil {
			return err
		}
		content := strings.TrimSpace(event.Content)
		if content == "" {
			return fmt.Errorf("content is required")
		}

		msg, err := h.msgSvc.SendMessage(ctx, convID, userID, content)
		if err != nil {
			return err
		}
		return websocket.JSON.Send(ws, wsServerEvent{Type: "message_sent", Data: response.MessageFromEntity(msg)})
	case "get_messages":
		convID, err := parseUUID(event.ConvID, "conversation_id")
		if err != nil {
			return err
		}
		messages, err := h.msgSvc.GetMessages(ctx, convID, userID, event.Limit, event.Offset)
		if err != nil {
			return err
		}
		return websocket.JSON.Send(ws, wsServerEvent{Type: "messages", Data: response.MessagesFromEntities(messages)})
	case "mark_read":
		convID, err := parseUUID(event.ConvID, "conversation_id")
		if err != nil {
			return err
		}
		if err = h.msgSvc.MarkConversationRead(ctx, convID, userID); err != nil {
			return err
		}
		return websocket.JSON.Send(ws, wsServerEvent{Type: "marked_read", Data: map[string]string{"conversation_id": convID.String()}})
	case "mark_delivered":
		msgID, err := parseUUID(event.MessageID, "message_id")
		if err != nil {
			return err
		}
		if err = h.msgSvc.MarkDelivered(ctx, msgID); err != nil {
			return err
		}
		return websocket.JSON.Send(ws, wsServerEvent{Type: "marked_delivered", Data: map[string]string{"message_id": msgID.String()}})
	default:
		return fmt.Errorf("unsupported websocket event type: %s", event.Type)
	}
}

func parseUUID(raw, field string) (uuid.UUID, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return uuid.Nil, fmt.Errorf("%s is required", field)
	}
	id, err := uuid.Parse(trimmed)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s must be a valid UUID", field)
	}
	return id, nil
}
