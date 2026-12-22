package api_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/grpc/grpctest"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/chatting/internal/api"
	"github.com/estmaxime/parkly/services/chatting/internal/service/errs"
)

// fakeUsers knows one user, and answers every call with err when it is set.
type fakeUsers struct {
	userv1.UnimplementedUserServiceServer

	known uuid.UUID
	err   error
}

func (f fakeUsers) UserExists(_ context.Context, req *userv1.UserExistsRequest) (*userv1.UserExistsResponse, error) {
	if f.err != nil {
		return nil, f.err
	}

	return &userv1.UserExistsResponse{Exists: req.GetUserId() == f.known.String()}, nil
}

func (f fakeUsers) GetDisplayName(
	_ context.Context, req *userv1.GetDisplayNameRequest,
) (*userv1.GetDisplayNameResponse, error) {
	switch {
	case f.err != nil:
		return nil, f.err
	case req.GetUserId() != f.known.String():
		return nil, status.Error(codes.NotFound, "no such user")
	}

	return &userv1.GetDisplayNameResponse{DisplayName: "Ada Lovelace"}, nil
}

func newClient(t *testing.T, known uuid.UUID, err error) *api.UserClient {
	t.Helper()

	return api.NewUserClient(grpctest.Fake(t, auth.ServiceUser, auth.ServiceChatting, &userv1.UserService_ServiceDesc,
		fakeUsers{UnimplementedUserServiceServer: userv1.UnimplementedUserServiceServer{}, known: known, err: err}))
}

func TestUserClient(t *testing.T) {
	t.Parallel()

	known := uuid.New()
	client := newClient(t, known, nil)

	if exists, err := client.UserExists(t.Context(), known); err != nil || !exists {
		t.Errorf("known user: UserExists = %v, %v", exists, err)
	}

	if exists, err := client.UserExists(t.Context(), uuid.New()); err != nil || exists {
		t.Errorf("unknown user: UserExists = %v, %v", exists, err)
	}

	if name, err := client.DisplayName(t.Context(), known); err != nil || name != "Ada Lovelace" {
		t.Errorf("DisplayName = %q, %v", name, err)
	}

	if _, err := client.DisplayName(t.Context(), uuid.New()); !errors.Is(err, errs.ErrorUserNotFound) {
		t.Errorf("unknown user: got %v, want ErrorUserNotFound", err)
	}
}

func TestUserClient_Errors(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		code codes.Code
		want error
	}{
		{code: codes.Unavailable, want: errs.ErrorDependencyUnavailable},
		{code: codes.Unauthenticated, want: errs.ErrorInternal},
	} {
		client := newClient(t, uuid.New(), status.Error(tt.code, "no"))

		if _, err := client.UserExists(t.Context(), uuid.New()); !errors.Is(err, tt.want) {
			t.Errorf("UserExists, %s: got %v, want %v", tt.code, err, tt.want)
		}

		if _, err := client.DisplayName(t.Context(), uuid.New()); !errors.Is(err, tt.want) {
			t.Errorf("DisplayName, %s: got %v, want %v", tt.code, err, tt.want)
		}
	}
}
