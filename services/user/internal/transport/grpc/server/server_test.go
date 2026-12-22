package server_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/grpc/grpctest"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
	"github.com/estmaxime/parkly/services/user/internal/transport/grpc/handler"
	"github.com/estmaxime/parkly/services/user/internal/transport/grpc/server"
	grpcmocks "github.com/estmaxime/parkly/services/user/mocks/grpc"
)

var errDB = errors.New("connection refused 10.0.0.7")

// newClient serves the real gRPC API over a mocked service and returns a client
// that calls it as caller.
func newClient(t *testing.T, caller auth.Service) (userv1.UserServiceClient, *grpcmocks.MockUserService) {
	t.Helper()

	users := grpcmocks.NewMockUserService(gomock.NewController(t))
	signer, verifier := grpctest.Keys(t, auth.ServiceUser, caller)

	srv, err := server.New(sharedgrpc.ServerConfig{Host: "127.0.0.1", Port: "0"}, zap.NewNop(), verifier, handler.New(users))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	return userv1.NewUserServiceClient(grpctest.Connect(t, srv, auth.ServiceUser, signer)), users
}

func testUser(id uuid.UUID) *dto.User {
	return &dto.User{
		ID: id, Firstname: "Ada", Lastname: "Lovelace", Email: "ada@example.com", Role: "normal_user", HasAvatar: false,
		CreatedAt: time.Time{}, UpdatedAt: time.Time{},
	}
}

func TestUserExists(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		user     *dto.User
		err      error
		want     bool
		wantCode codes.Code
	}{
		{name: "exists", user: testUser(uuid.New()), err: nil, want: true, wantCode: codes.OK},
		{name: "unknown or deleted", user: nil, err: errs.ErrUserNotFound("The user does not exist."), want: false, wantCode: codes.OK},
		{name: "database down is not a no", user: nil, err: errs.ErrInternal("unexpected", errDB), want: false, wantCode: codes.Internal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, users := newClient(t, auth.ServiceChatting)
			id := uuid.New()
			users.EXPECT().GetUser(gomock.Any(), id).Return(tt.user, tt.err)

			resp, err := client.UserExists(t.Context(), &userv1.UserExistsRequest{UserId: id.String()})
			if status.Code(err) != tt.wantCode || resp.GetExists() != tt.want {
				t.Errorf("UserExists = %v, %v", resp.GetExists(), err)
			}
		})
	}
}

func TestGetEmail(t *testing.T) {
	t.Parallel()

	client, users := newClient(t, auth.ServiceBookingPayment)
	known, unknown := uuid.New(), uuid.New()
	users.EXPECT().GetUser(gomock.Any(), known).Return(testUser(known), nil)
	users.EXPECT().GetUser(gomock.Any(), unknown).Return(nil, errs.ErrUserNotFound("The user does not exist."))

	if resp, err := client.GetEmail(t.Context(), &userv1.GetEmailRequest{UserId: known.String()}); err != nil ||
		resp.GetEmail() != "ada@example.com" {
		t.Errorf("GetEmail = %q, %v", resp.GetEmail(), err)
	}

	if _, err := client.GetEmail(t.Context(), &userv1.GetEmailRequest{UserId: unknown.String()}); status.Code(err) != codes.NotFound {
		t.Errorf("unknown user: got %v, want NotFound", err)
	}

	if _, err := client.GetEmail(t.Context(), &userv1.GetEmailRequest{UserId: "42"}); status.Code(err) != codes.InvalidArgument {
		t.Errorf("bad id: got %v, want InvalidArgument", err)
	}
}

func TestGetDisplayName(t *testing.T) {
	t.Parallel()

	client, users := newClient(t, auth.ServiceChatting)
	id := uuid.New()
	users.EXPECT().GetUser(gomock.Any(), id).Return(testUser(id), nil)

	resp, err := client.GetDisplayName(t.Context(), &userv1.GetDisplayNameRequest{UserId: id.String()})
	if err != nil || resp.GetDisplayName() != "Ada Lovelace" {
		t.Errorf("GetDisplayName = %q, %v", resp.GetDisplayName(), err)
	}
}

// TestAccess pins who may call what, as user_service.proto says.
func TestAccess(t *testing.T) {
	t.Parallel()

	exists := func(c userv1.UserServiceClient, opts ...grpc.CallOption) error {
		_, err := c.UserExists(t.Context(), &userv1.UserExistsRequest{UserId: ""}, opts...)

		return err
	}
	email := func(c userv1.UserServiceClient, opts ...grpc.CallOption) error {
		_, err := c.GetEmail(t.Context(), &userv1.GetEmailRequest{UserId: ""}, opts...)

		return err
	}
	name := func(c userv1.UserServiceClient, opts ...grpc.CallOption) error {
		_, err := c.GetDisplayName(t.Context(), &userv1.GetDisplayNameRequest{UserId: ""}, opts...)

		return err
	}

	// An allowed call gets as far as the empty id: InvalidArgument.
	const allowed, denied = codes.InvalidArgument, codes.PermissionDenied

	for caller, want := range map[auth.Service][3]codes.Code{
		auth.ServiceChatting:         {allowed, denied, allowed},
		auth.ServiceParkingOperation: {allowed, denied, denied},
		auth.ServiceBookingPayment:   {denied, allowed, denied},
		auth.ServiceFindParking:      {denied, denied, denied},
		auth.ServiceUser:             {denied, denied, denied},
	} {
		client, _ := newClient(t, caller)

		got := [3]codes.Code{status.Code(exists(client)), status.Code(email(client)), status.Code(name(client))}
		if got != want {
			t.Errorf("%s: UserExists, GetEmail, GetDisplayName = %v, want %v", caller, got, want)
		}
	}
}
