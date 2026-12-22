package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
)

// GetIceServers implements GET /v1/calls/ice-servers.
func (h *Handler) GetIceServers(
	_ context.Context,
	_ oapi.GetIceServersRequestObject,
) (oapi.GetIceServersResponseObject, error) {
	return oapi.GetIceServers200JSONResponse(h.iceServers), nil
}
