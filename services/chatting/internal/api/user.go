package api

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/chatting/internal/service"
	"github.com/estmaxime/parkly/services/chatting/internal/service/errs"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/ws/calls"
)

const unavailableMessage = "the user service is unavailable; try again later"

// UserClient asks the user service about users over gRPC.
type UserClient struct {
	client userv1.UserServiceClient
}

var (
	_ service.UserService = (*UserClient)(nil)
	_ calls.UserService   = (*UserClient)(nil)
)

// NewUserClient returns a client on conn, a connection to the user service.
func NewUserClient(conn grpc.ClientConnInterface) *UserClient {
	return &UserClient{client: userv1.NewUserServiceClient(conn)}
}

// UserExists reports whether the user exists.
func (c *UserClient) UserExists(ctx context.Context, userID uuid.UUID) (bool, error) {
	resp, err := c.client.UserExists(ctx, &userv1.UserExistsRequest{UserId: userID.String()})
	if err != nil {
		return false, callError(unavailableMessage, "user service: check user "+userID.String(), err)
	}

	return resp.GetExists(), nil
}

// DisplayName returns the name other users see, or ErrorUserNotFound.
func (c *UserClient) DisplayName(ctx context.Context, userID uuid.UUID) (string, error) {
	resp, err := c.client.GetDisplayName(ctx, &userv1.GetDisplayNameRequest{UserId: userID.String()})
	if status.Code(err) == codes.NotFound {
		return "", errs.ErrUserNotFound("the user does not exist")
	}

	if err != nil {
		return "", callError(unavailableMessage, "user service: read name of user "+userID.String(), err)
	}

	return resp.GetDisplayName(), nil
}
