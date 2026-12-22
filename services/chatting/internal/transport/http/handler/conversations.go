package handler

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/estmaxime/parkly/services/shared/auth"

	"github.com/estmaxime/parkly/services/chatting/internal/transport/apiconv"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
)

// errNoBody is returned for a request whose body the generated binder didn't
// fill; the request validator rejects such requests first.
var errNoBody = echo.NewHTTPError(http.StatusBadRequest, "A request body is required.")

// StartConversation implements POST /v1/chat/conversations: 201 for a new
// conversation, 200 for the one the users already had.
func (h *Handler) StartConversation(
	ctx context.Context,
	request oapi.StartConversationRequestObject,
) (oapi.StartConversationResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, errNoBody
	}

	conv, created, err := h.conversations.Start(ctx, userID, request.Body.RecipientId)
	if err != nil {
		return nil, err
	}

	h.realtime.ConversationStarted(conv)

	if created {
		return oapi.StartConversation201JSONResponse(apiconv.Conversation(conv)), nil
	}

	return oapi.StartConversation200JSONResponse(apiconv.Conversation(conv)), nil
}

// GetConversation implements GET /v1/chat/conversations/{conversation_id}.
func (h *Handler) GetConversation(
	ctx context.Context,
	request oapi.GetConversationRequestObject,
) (oapi.GetConversationResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	conv, err := h.conversations.Get(ctx, request.ConversationId, userID)
	if err != nil {
		return nil, err
	}

	return oapi.GetConversation200JSONResponse(apiconv.Conversation(conv)), nil
}

// DeleteConversation implements DELETE /v1/chat/conversations/{conversation_id},
// for a participant or an admin.
func (h *Handler) DeleteConversation(
	ctx context.Context,
	request oapi.DeleteConversationRequestObject,
) (oapi.DeleteConversationResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	role, _ := auth.RoleFromContext(ctx)

	conv, err := h.conversations.Delete(ctx, request.ConversationId, userID, role == auth.RoleAdmin)
	if err != nil {
		return nil, err
	}

	h.realtime.ConversationUpdated(conv)

	return oapi.DeleteConversation204Response{}, nil
}

// ListMessages implements GET /v1/chat/conversations/{conversation_id}/messages.
func (h *Handler) ListMessages(
	ctx context.Context,
	request oapi.ListMessagesRequestObject,
) (oapi.ListMessagesResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	msgs, err := h.messages.List(ctx, request.ConversationId, userID,
		request.Params.Before, intOr(request.Params.Limit, defaultLimit))
	if err != nil {
		return nil, err
	}

	return oapi.ListMessages200JSONResponse(oapi.MessageList{Items: apiconv.Messages(msgs)}), nil
}

// SendMessage implements POST /v1/chat/conversations/{conversation_id}/messages:
// 201 for a new message, 200 for one stored earlier with the same
// client_message_id. A new message also goes to the recipient's chat socket.
func (h *Handler) SendMessage(
	ctx context.Context,
	request oapi.SendMessageRequestObject,
) (oapi.SendMessageResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, errNoBody
	}

	sent, err := h.messages.Send(ctx, request.ConversationId, userID, request.Body.Content, request.Body.ClientMessageId)
	if err != nil {
		return nil, err
	}

	if !sent.Created {
		return oapi.SendMessage200JSONResponse(apiconv.Message(sent.Message)), nil
	}

	h.realtime.NewMessage(sent.Message, sent.RecipientID)

	return oapi.SendMessage201JSONResponse(apiconv.Message(sent.Message)), nil
}

// DeleteMessage implements DELETE /v1/chat/messages/{message_id}. The
// recipient's chat socket gets deleted_message.
func (h *Handler) DeleteMessage(
	ctx context.Context,
	request oapi.DeleteMessageRequestObject,
) (oapi.DeleteMessageResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	deleted, err := h.messages.Delete(ctx, request.MessageId, userID)
	if err != nil {
		return nil, err
	}

	h.realtime.MessageDeleted(deleted.Message, deleted.NotifyID)

	return oapi.DeleteMessage204Response{}, nil
}
