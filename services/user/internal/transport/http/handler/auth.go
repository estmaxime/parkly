package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
)

// Register implements POST /v1/auth/register.
func (h *Handler) Register(ctx context.Context, request oapi.RegisterRequestObject) (oapi.RegisterResponseObject, error) {
	body := request.Body

	role := ""
	if body.Role != nil {
		role = string(*body.Role)
	}

	result, err := h.auth.Register(ctx, dto.Registration{
		Firstname: body.Firstname,
		Lastname:  body.Lastname,
		Email:     string(body.Email),
		Password:  body.Password,
		Role:      role,
		DeviceID:  body.DeviceId,
	})
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.Register201JSONResponse(toAuthTokens(result)), nil
}

// Login implements POST /v1/auth/login.
func (h *Handler) Login(ctx context.Context, request oapi.LoginRequestObject) (oapi.LoginResponseObject, error) {
	body := request.Body

	result, err := h.auth.Login(ctx, string(body.Email), body.Password, body.DeviceId)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.Login200JSONResponse(toAuthTokens(result)), nil
}

// LoginWithGoogle implements POST /v1/auth/google.
func (h *Handler) LoginWithGoogle(
	ctx context.Context,
	request oapi.LoginWithGoogleRequestObject,
) (oapi.LoginWithGoogleResponseObject, error) {
	result, err := h.auth.LoginWithGoogle(ctx, request.Body.IdToken, request.Body.DeviceId)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.LoginWithGoogle200JSONResponse(toAuthTokens(result)), nil
}

// RefreshTokens implements POST /v1/auth/refresh.
func (h *Handler) RefreshTokens(
	ctx context.Context,
	request oapi.RefreshTokensRequestObject,
) (oapi.RefreshTokensResponseObject, error) {
	result, err := h.auth.RefreshTokens(ctx, request.Body.RefreshToken, request.Body.DeviceId)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.RefreshTokens200JSONResponse(toAuthTokens(result)), nil
}

// Logout implements POST /v1/auth/logout.
func (h *Handler) Logout(ctx context.Context, request oapi.LogoutRequestObject) (oapi.LogoutResponseObject, error) {
	if err := h.auth.Logout(ctx, request.Body.RefreshToken, request.Body.DeviceId); err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.Logout204Response{}, nil
}
