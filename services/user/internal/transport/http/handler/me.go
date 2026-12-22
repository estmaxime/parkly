package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
)

// GetMe implements GET /v1/users/me.
func (h *Handler) GetMe(ctx context.Context, _ oapi.GetMeRequestObject) (oapi.GetMeResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	user, err := h.accounts.GetUser(ctx, userID)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.GetMe200JSONResponse(toUser(user)), nil
}

// UpdateMe implements PATCH /v1/users/me.
func (h *Handler) UpdateMe(ctx context.Context, request oapi.UpdateMeRequestObject) (oapi.UpdateMeResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	user, err := h.accounts.UpdateName(ctx, userID, dto.NameUpdate{
		Firstname: request.Body.Firstname,
		Lastname:  request.Body.Lastname,
	})
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.UpdateMe200JSONResponse(toUser(user)), nil
}

// DeleteMe implements DELETE /v1/users/me.
func (h *Handler) DeleteMe(ctx context.Context, _ oapi.DeleteMeRequestObject) (oapi.DeleteMeResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.accounts.DeleteUser(ctx, userID, false); err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.DeleteMe204Response{}, nil
}

// UpdateMyRole implements PUT /v1/users/me/role.
func (h *Handler) UpdateMyRole(
	ctx context.Context,
	request oapi.UpdateMyRoleRequestObject,
) (oapi.UpdateMyRoleResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.accounts.UpdateRole(ctx, userID, string(request.Body.Role)); err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.UpdateMyRole204Response{}, nil
}
