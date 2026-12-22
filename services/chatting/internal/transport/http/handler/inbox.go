package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
)

// GetInbox implements GET /v1/chat/inbox.
func (h *Handler) GetInbox(ctx context.Context, request oapi.GetInboxRequestObject) (oapi.GetInboxResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	items, err := h.conversations.Inbox(ctx, userID,
		intOr(request.Params.Limit, defaultLimit), intOr(request.Params.Offset, 0))
	if err != nil {
		return nil, err
	}

	return oapi.GetInbox200JSONResponse(inbox(items)), nil
}

// RemoveFromInbox implements DELETE /v1/chat/inbox/{conversation_id}.
func (h *Handler) RemoveFromInbox(
	ctx context.Context,
	request oapi.RemoveFromInboxRequestObject,
) (oapi.RemoveFromInboxResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.conversations.RemoveFromInbox(ctx, request.ConversationId, userID); err != nil {
		return nil, err
	}

	return oapi.RemoveFromInbox204Response{}, nil
}
