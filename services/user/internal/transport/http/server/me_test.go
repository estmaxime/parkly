package server_test

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
)

// pngImage starts with the PNG signature, which is what content sniffing reads.
var pngImage = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0}, 32)...)

func TestGetMe(t *testing.T) {
	t.Parallel()

	t.Run("returns the caller's full profile", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		user := testUser(f.userID)
		f.accounts.EXPECT().GetUser(gomock.Any(), f.userID).Return(user, nil)

		got := expectJSON[oapi.User](t, f.do(t, http.MethodGet, "/v1/users/me", f.token, ""), http.StatusOK)
		if got.Id != f.userID || string(got.Email) != user.Email || got.Firstname != "Olena" || !got.HasAvatar ||
			got.Role != oapi.UserRoleNormalUser || !got.CreatedAt.Equal(user.CreatedAt) || !got.UpdatedAt.Equal(user.UpdatedAt) {
			t.Fatalf("unexpected user %+v", got)
		}
	})

	t.Run("deleted account is 404", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.accounts.EXPECT().GetUser(gomock.Any(), f.userID).Return(nil, errs.ErrUserNotFound("The user doesn't exist."))

		expectDetail(t, f.do(t, http.MethodGet, "/v1/users/me", f.token, ""), http.StatusNotFound, "The user doesn't exist.")
	})

	t.Run("needs a token", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/users/me", "", ""), http.StatusUnauthorized)
	})
}

func TestUpdateMe(t *testing.T) {
	t.Parallel()

	t.Run("changes only the name sent", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		updated := testUser(f.userID)
		updated.Firstname = "Jane"
		f.accounts.EXPECT().UpdateName(gomock.Any(), f.userID, gomock.Cond(func(u dto.NameUpdate) bool {
			return u.Firstname != nil && *u.Firstname == "Jane" && u.Lastname == nil
		})).Return(updated, nil)

		got := expectJSON[oapi.User](t, f.do(t, http.MethodPatch, "/v1/users/me", f.token, `{"firstname":"Jane"}`), http.StatusOK)
		if got.Firstname != "Jane" || got.Lastname != "Kovalenko" {
			t.Fatalf("unexpected user %+v", got)
		}
	})

	for name, bad := range map[string]string{
		"empty body":     `{}`,
		"name too short": `{"lastname":"K"}`,
		"name too long":  `{"firstname":"` + strings.Repeat("a", 51) + `"}`,
	} {
		t.Run(name+" is rejected before the service", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.do(t, http.MethodPatch, "/v1/users/me", f.token, bad), http.StatusBadRequest)
		})
	}

	t.Run("service rejection is 400", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.accounts.EXPECT().UpdateName(gomock.Any(), f.userID, gomock.Any()).
			Return(nil, errs.ErrValidationFailed("Names can't be blank.", errors.New("blank")))

		expectDetail(t, f.do(t, http.MethodPatch, "/v1/users/me", f.token, `{"firstname":"   "}`),
			http.StatusBadRequest, "Names can't be blank.")
	})
}

func TestDeleteMe(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.accounts.EXPECT().DeleteUser(gomock.Any(), f.userID, false).Return(nil)

	expectStatus(t, f.do(t, http.MethodDelete, "/v1/users/me", f.token, ""), http.StatusNoContent)
}

func TestUpdateMyRole(t *testing.T) {
	t.Parallel()

	t.Run("switches the role", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.accounts.EXPECT().UpdateRole(gomock.Any(), f.userID, "parking_owner").Return(nil)

		expectStatus(t, f.do(t, http.MethodPut, "/v1/users/me/role", f.token, `{"role":"parking_owner"}`), http.StatusNoContent)
	})

	t.Run("admin is not self-assignable", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodPut, "/v1/users/me/role", f.token, `{"role":"admin"}`), http.StatusBadRequest)
	})
}

func TestGetMyAvatar(t *testing.T) {
	t.Parallel()

	t.Run("streams the image", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.avatars.EXPECT().OpenAvatar(gomock.Any(), f.userID).Return(&dto.AvatarFile{
			Body: io.NopCloser(bytes.NewReader(pngImage)), ContentType: "image/png", Size: int64(len(pngImage)),
		}, nil)

		rec := f.do(t, http.MethodGet, "/v1/users/me/avatar", f.token, "")
		expectStatus(t, rec, http.StatusOK)

		if rec.Header().Get(echo.HeaderContentType) != "image/png" ||
			rec.Header().Get(echo.HeaderContentLength) != strconv.Itoa(len(pngImage)) ||
			!bytes.Equal(rec.Body.Bytes(), pngImage) {
			t.Fatalf("unexpected image response: %v %q", rec.Header(), rec.Body.Bytes())
		}
	})

	t.Run("no avatar is 404", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.avatars.EXPECT().OpenAvatar(gomock.Any(), f.userID).
			Return(nil, errs.ErrAvatarNotFound("You have no avatar.", errors.New("none")))

		expectDetail(t, f.do(t, http.MethodGet, "/v1/users/me/avatar", f.token, ""), http.StatusNotFound, "You have no avatar.")
	})
}

// multipartRequest builds a PUT /v1/users/me/avatar with one file field.
func multipartRequest(t *testing.T, field, filename string, content []byte) *http.Request {
	t.Helper()

	var body bytes.Buffer

	w := multipart.NewWriter(&body)

	part, err := w.CreateFormFile(field, filename)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}

	if _, err := part.Write(content); err != nil {
		t.Fatalf("write part: %v", err)
	}

	if err := w.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/v1/users/me/avatar", &body)
	req.Header.Set(echo.HeaderContentType, w.FormDataContentType())

	return req
}

func TestUploadMyAvatar(t *testing.T) {
	t.Parallel()

	t.Run("uploads the sniffed image", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.avatars.EXPECT().UploadAvatar(gomock.Any(), f.userID, "image/png", gomock.Any()).
			DoAndReturn(func(_, _, _ any, body io.Reader) error {
				got, err := io.ReadAll(body)
				if err != nil || !bytes.Equal(got, pngImage) {
					t.Errorf("uploaded %q, %v", got, err)
				}

				return nil
			})

		expectStatus(t, f.send(multipartRequest(t, "image", "me.PNG", pngImage), f.token), http.StatusNoContent)
	})

	for name, req := range map[string]func(t *testing.T) *http.Request{
		"extension not allowed": func(t *testing.T) *http.Request {
			t.Helper()

			return multipartRequest(t, "image", "me.gif", pngImage)
		},
		"content is not an image": func(t *testing.T) *http.Request {
			t.Helper()

			return multipartRequest(t, "image", "me.png", []byte("#!/bin/sh\necho hi\n"))
		},
		"empty image": func(t *testing.T) *http.Request {
			t.Helper()

			return multipartRequest(t, "image", "me.png", nil)
		},
		"no image field": func(t *testing.T) *http.Request {
			t.Helper()

			return multipartRequest(t, "photo", "me.png", pngImage)
		},
		"not multipart": func(t *testing.T) *http.Request {
			t.Helper()

			r := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/v1/users/me/avatar", strings.NewReader(`{}`))
			r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

			return r
		},
	} {
		t.Run(name+" is 400", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.send(req(t), f.token), http.StatusBadRequest)
		})
	}

	t.Run("image over the body limit is 413", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)

		big := append(bytes.Clone(pngImage), bytes.Repeat([]byte{1}, 2<<20)...)

		expectProblem(t, f.send(multipartRequest(t, "image", "me.png", big), f.token), http.StatusRequestEntityTooLarge)
	})
}

func TestCreateMyAvatarUploadUrl(t *testing.T) {
	t.Parallel()

	t.Run("returns the pre-signed URL", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.avatars.EXPECT().AvatarUploadURL(gomock.Any(), f.userID, "image/webp").Return("https://storage/upload", nil)

		got := expectJSON[oapi.AvatarUploadUrl](t, f.do(t, http.MethodPost, "/v1/users/me/avatar/upload-url", f.token,
			`{"content_type":"image/webp"}`), http.StatusOK)
		if got.UploadUrl != "https://storage/upload" {
			t.Fatalf("unexpected body %+v", got)
		}
	})

	t.Run("unknown content type is rejected before the service", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodPost, "/v1/users/me/avatar/upload-url", f.token,
			`{"content_type":"image/svg+xml"}`), http.StatusBadRequest)
	})
}

func TestConfirmMyAvatarUpload(t *testing.T) {
	t.Parallel()

	t.Run("sets the avatar", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.avatars.EXPECT().ConfirmAvatarUpload(gomock.Any(), f.userID, "image/jpeg").Return(nil)

		expectStatus(t, f.do(t, http.MethodPost, "/v1/users/me/avatar/confirm", f.token, `{"content_type":"image/jpeg"}`),
			http.StatusNoContent)
	})

	t.Run("nothing uploaded is 404", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.avatars.EXPECT().ConfirmAvatarUpload(gomock.Any(), f.userID, "image/jpeg").
			Return(errs.ErrAvatarNotFound("Nothing was uploaded.", errors.New("missing")))

		expectProblem(t, f.do(t, http.MethodPost, "/v1/users/me/avatar/confirm", f.token, `{"content_type":"image/jpeg"}`),
			http.StatusNotFound)
	})
}
