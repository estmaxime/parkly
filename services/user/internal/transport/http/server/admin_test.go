package server_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
)

func TestAdminOperationsNeedTheAdminRole(t *testing.T) {
	t.Parallel()

	for _, op := range []struct{ method, path string }{
		{http.MethodGet, "/v1/admin/users"},
		{http.MethodGet, "/v1/admin/users/count"},
		{http.MethodDelete, "/v1/admin/users/" + uuid.NewString()},
	} {
		t.Run(op.method+" "+op.path, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.do(t, op.method, op.path, f.token, ""), http.StatusForbidden)
		})
	}
}

func TestListUsers(t *testing.T) {
	t.Parallel()

	t.Run("pages with the spec's defaults", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		users := []*dto.User{testUser(uuid.New()), testUser(uuid.New())}
		f.admin.EXPECT().ListUsers(gomock.Any(), dto.UserFilter{Search: nil, Role: nil}, uint64(20), uint64(0)).Return(users, nil)

		got := expectJSON[oapi.UserList](t, f.do(t, http.MethodGet, "/v1/admin/users", f.adminToken, ""), http.StatusOK)
		if len(got.Items) != 2 || got.Items[0].Id != users[0].ID || string(got.Items[1].Email) != users[1].Email {
			t.Fatalf("unexpected list %+v", got)
		}
	})

	t.Run("passes the filter and page", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.admin.EXPECT().ListUsers(gomock.Any(), gomock.Cond(func(filter dto.UserFilter) bool {
			return filter.Search != nil && *filter.Search == "olena" && filter.Role != nil && *filter.Role == "parking_owner"
		}), uint64(5), uint64(10)).Return(nil, nil)

		got := expectJSON[oapi.UserList](t, f.do(t, http.MethodGet,
			"/v1/admin/users?search=olena&role=parking_owner&limit=5&offset=10", f.adminToken, ""), http.StatusOK)
		if got.Items == nil || len(got.Items) != 0 {
			t.Fatalf("an empty page must be an empty array, got %+v", got)
		}
	})

	for name, query := range map[string]string{
		"limit over 100": "?limit=500",
		"limit 0":        "?limit=0",
		"negative skip":  "?offset=-1",
		"unknown role":   "?role=superuser",
	} {
		t.Run(name+" is rejected before the service", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.do(t, http.MethodGet, "/v1/admin/users"+query, f.adminToken, ""), http.StatusBadRequest)
		})
	}
}

func TestCountUsers(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.admin.EXPECT().CountUsers(gomock.Any()).Return(int64(1342), nil)

	got := expectJSON[oapi.Count](t, f.do(t, http.MethodGet, "/v1/admin/users/count", f.adminToken, ""), http.StatusOK)
	if got.Count != 1342 {
		t.Fatalf("unexpected count %+v", got)
	}
}

func TestDeleteUser(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		query  string
		err    error
		status int
	}{
		"deleted": {"", nil, http.StatusNoContent},
		// Older clients may still send the removed option; it changes nothing.
		"the old listings option is ignored": {"?delete_listings_with_bookings=false", nil, http.StatusNoContent},
		"unknown user":                       {"", errs.ErrUserNotFound("The user doesn't exist."), http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			id := uuid.New()
			f.admin.EXPECT().DeleteUser(gomock.Any(), id, true).Return(tc.err)

			rec := f.do(t, http.MethodDelete, "/v1/admin/users/"+id.String()+tc.query, f.adminToken, "")
			if tc.err != nil {
				expectProblem(t, rec, tc.status)

				return
			}

			expectStatus(t, rec, tc.status)
		})
	}
}
