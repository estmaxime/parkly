package api

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
)

// UserClient asks the user service about users over gRPC.
type UserClient struct {
	client userv1.UserServiceClient
}

var _ service.UserService = (*UserClient)(nil)

// NewUserClient returns a client on conn, a connection to the user service.
func NewUserClient(conn grpc.ClientConnInterface) *UserClient {
	return &UserClient{client: userv1.NewUserServiceClient(conn)}
}

// UserExists reports whether the user exists.
func (c *UserClient) UserExists(ctx context.Context, userID uuid.UUID) (bool, error) {
	resp, err := c.client.UserExists(ctx, &userv1.UserExistsRequest{UserId: userID.String()})
	if err != nil {
		return false, callError("listings can't be created right now; try again later",
			"user service: check user "+userID.String(), err)
	}

	return resp.GetExists(), nil
}
