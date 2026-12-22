package api

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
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

// GetEmail returns the user's email.
func (c *UserClient) GetEmail(ctx context.Context, userID uuid.UUID) (string, error) {
	resp, err := c.client.GetEmail(ctx, &userv1.GetEmailRequest{UserId: userID.String()})
	if err != nil {
		return "", callError("payments can't be started right now; try again later",
			"user service: read email of user "+userID.String(), err)
	}

	return resp.GetEmail(), nil
}
