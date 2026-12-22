package server_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/user/internal/service/errs"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
)

func TestGetUser(t *testing.T) {
	t.Parallel()

	t.Run("returns the public profile without the email", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		other := uuid.New()
		f.accounts.EXPECT().GetUser(gomock.Any(), other).Return(testUser(other), nil)

		rec := f.do(t, http.MethodGet, "/v1/users/"+other.String(), f.token, "")
		got := expectJSON[oapi.UserProfile](t, rec, http.StatusOK)

		if got.Id != other || got.Firstname != "Olena" || got.Lastname != "Kovalenko" || !got.HasAvatar {
			t.Fatalf("unexpected profile %+v", got)
		}

		var raw map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("decode: %v", err)
		}

		if _, ok := raw["email"]; ok {
			t.Fatalf("the public profile must not carry the email: %s", rec.Body.String())
		}
	})

	t.Run("id that isn't a uuid is rejected before the service", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/users/not-a-uuid", f.token, ""), http.StatusBadRequest)
	})

	t.Run("unknown user is 404", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.accounts.EXPECT().GetUser(gomock.Any(), gomock.Any()).Return(nil, errs.ErrUserNotFound("The user doesn't exist."))

		expectProblem(t, f.do(t, http.MethodGet, "/v1/users/"+uuid.NewString(), f.token, ""), http.StatusNotFound)
	})
}

func TestGetUserAvatarUrl(t *testing.T) {
	t.Parallel()

	t.Run("returns the download URL", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		other := uuid.New()
		f.avatars.EXPECT().AvatarDownloadURL(gomock.Any(), other).Return("https://storage/download", nil)

		got := expectJSON[oapi.AvatarDownloadUrl](t, f.do(t, http.MethodGet, "/v1/users/"+other.String()+"/avatar/url",
			f.token, ""), http.StatusOK)
		if got.DownloadUrl != "https://storage/download" {
			t.Fatalf("unexpected body %+v", got)
		}
	})

	t.Run("no avatar is 404", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.avatars.EXPECT().AvatarDownloadURL(gomock.Any(), gomock.Any()).
			Return("", errs.ErrAvatarNotFound("The user has no avatar.", errors.New("none")))

		expectProblem(t, f.do(t, http.MethodGet, "/v1/users/"+uuid.NewString()+"/avatar/url", f.token, ""),
			http.StatusNotFound)
	})
}
