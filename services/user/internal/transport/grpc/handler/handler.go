// Package handler implements the user service's gRPC API, the generated
// userv1.UserServiceServer, on top of the service layer.
package handler

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
)

// UserService reads users.
type UserService interface {
	GetUser(ctx context.Context, id uuid.UUID) (*dto.User, error)
}

// Handler answers other services' questions about users.
type Handler struct {
	userv1.UnimplementedUserServiceServer

	users UserService
}

var _ userv1.UserServiceServer = (*Handler)(nil)

// New returns a Handler that reads users from users.
func New(users UserService) *Handler {
	return &Handler{UnimplementedUserServiceServer: userv1.UnimplementedUserServiceServer{}, users: users}
}

// UserExists reports whether the user exists.
func (h *Handler) UserExists(ctx context.Context, req *userv1.UserExistsRequest) (*userv1.UserExistsResponse, error) {
	_, err := h.user(ctx, req.GetUserId())

	switch {
	case errors.Is(err, errs.ErrorUserNotFound):
		return &userv1.UserExistsResponse{Exists: false}, nil
	case err != nil:
		return nil, err
	}

	return &userv1.UserExistsResponse{Exists: true}, nil
}

// GetEmail returns the user's email.
func (h *Handler) GetEmail(ctx context.Context, req *userv1.GetEmailRequest) (*userv1.GetEmailResponse, error) {
	user, err := h.user(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}

	return &userv1.GetEmailResponse{Email: user.Email}, nil
}

// GetDisplayName returns the user's first and last name.
func (h *Handler) GetDisplayName(
	ctx context.Context, req *userv1.GetDisplayNameRequest,
) (*userv1.GetDisplayNameResponse, error) {
	user, err := h.user(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}

	return &userv1.GetDisplayNameResponse{DisplayName: strings.TrimSpace(user.Firstname + " " + user.Lastname)}, nil
}

// user reads the user a request's user_id names.
func (h *Handler) user(ctx context.Context, userID string) (*dto.User, error) {
	id, err := sharedgrpc.ParseID("user_id", userID)
	if err != nil {
		return nil, err
	}

	return h.users.GetUser(ctx, id)
}
