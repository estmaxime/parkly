package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
)

// Paging defaults of the shared Limit and Offset parameters. The request
// validator fills them in; these cover a call that bypasses it.
const (
	defaultLimit  = 20
	defaultOffset = 0
)

// ListUsers implements GET /v1/admin/users.
func (h *Handler) ListUsers(ctx context.Context, request oapi.ListUsersRequestObject) (oapi.ListUsersResponseObject, error) {
	params := request.Params

	limit, offset := defaultLimit, defaultOffset
	if params.Limit != nil {
		limit = *params.Limit
	}

	if params.Offset != nil {
		offset = *params.Offset
	}

	filter := dto.UserFilter{Search: params.Search, Role: nil}
	if params.Role != nil {
		role := string(*params.Role)
		filter.Role = &role
	}

	users, err := h.admin.ListUsers(ctx, filter, uint64(limit), uint64(offset))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	items := make([]oapi.User, 0, len(users))
	for _, user := range users {
		items = append(items, toUser(user))
	}

	return oapi.ListUsers200JSONResponse{Items: items}, nil
}

// CountUsers implements GET /v1/admin/users/count.
func (h *Handler) CountUsers(ctx context.Context, _ oapi.CountUsersRequestObject) (oapi.CountUsersResponseObject, error) {
	count, err := h.admin.CountUsers(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.CountUsers200JSONResponse{Count: count}, nil
}

// DeleteUser implements DELETE /v1/admin/users/{user_id}.
func (h *Handler) DeleteUser(ctx context.Context, request oapi.DeleteUserRequestObject) (oapi.DeleteUserResponseObject, error) {
	if err := h.admin.DeleteUser(ctx, request.UserId, true); err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.DeleteUser204Response{}, nil
}
