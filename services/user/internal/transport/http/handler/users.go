package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
)

// GetUser implements GET /v1/users/{user_id}.
func (h *Handler) GetUser(ctx context.Context, request oapi.GetUserRequestObject) (oapi.GetUserResponseObject, error) {
	user, err := h.accounts.GetUser(ctx, request.UserId)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.GetUser200JSONResponse(toUserProfile(user)), nil
}

// GetUserAvatarUrl implements GET /v1/users/{user_id}/avatar/url.
func (h *Handler) GetUserAvatarUrl(
	ctx context.Context,
	request oapi.GetUserAvatarUrlRequestObject,
) (oapi.GetUserAvatarUrlResponseObject, error) {
	url, err := h.avatars.AvatarDownloadURL(ctx, request.UserId)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.GetUserAvatarUrl200JSONResponse{DownloadUrl: url}, nil
}
