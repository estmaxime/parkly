package handler_test

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const strongPassword = "V3ry$trongPass123!"

func validAuthResult(userID uuid.UUID, role string) *appdto.AuthResult {
	return &appdto.AuthResult{
		TokenPair: appdto.TokenPair{
			AccessToken:  "access-token",
			RefreshToken: "refresh-token",
		},
		UserID: userID,
		Role:   role,
	}
}

func validUserAppDTO(userID uuid.UUID) *appdto.User {
	now := time.Now().UTC()
	return &appdto.User{
		ID:        userID,
		Firstname: "John",
		Lastname:  "Doe",
		Email:     "john@example.com",
		Role:      string(entity.UserRoleRegular),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func multipartCtxWithContentType(t *testing.T, e *echo.Echo, method, path, fieldName, filename, contentType string, payload []byte) (echo.Context, *httptest.ResponseRecorder) {
	t.Helper()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="`+fieldName+`"; filename="`+filename+`"`)
	if contentType != "" {
		header.Set("Content-Type", contentType)
	}

	part, err := writer.CreatePart(header)
	require.NoError(t, err)
	_, err = part.Write(payload)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	req := httptest.NewRequest(method, path, body)
	req.Header.Set(echo.HeaderContentType, writer.FormDataContentType())
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec), rec
}

func TestUserHandler_RegisterUser(t *testing.T) {
	t.Parallel()

	validBody := `{"firstname":"John","lastname":"Doe","password":"` + strongPassword + `","email":"john@example.com","role":"admin","device_id":"ios-1"}`

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		h := handler.NewUserHandler(&mocks.FakeUserService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/register", `{}`)

		require.NoError(t, h.RegisterUser(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid role is normalized and success returns 201", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		svc := &mocks.FakeUserService{
			RegisterFn: func(_ context.Context, firstname, lastname, password, email, role, deviceID string) (*appdto.AuthResult, error) {
				assert.Equal(t, "John", firstname)
				assert.Equal(t, "Doe", lastname)
				assert.Equal(t, strongPassword, password)
				assert.Equal(t, "john@example.com", email)
				assert.Equal(t, string(entity.UserRoleRegular), role)
				assert.Equal(t, "ios-1", deviceID)
				return validAuthResult(userID, string(entity.UserRoleRegular)), nil
			},
		}

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/register", validBody)

		require.NoError(t, h.RegisterUser(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Contains(t, rec.Body.String(), userID.String())
	})
}

func TestUserHandler_LoginUser(t *testing.T) {
	t.Parallel()

	validBody := `{"email":"john@example.com","password":"` + strongPassword + `","device_id":"ios-2"}`

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		svc := &mocks.FakeUserService{
			LoginFn: func(_ context.Context, email, password, deviceID string) (*appdto.AuthResult, error) {
				assert.Equal(t, "john@example.com", email)
				assert.Equal(t, strongPassword, password)
				assert.Equal(t, "ios-2", deviceID)
				return validAuthResult(userID, string(entity.OwnerRole)), nil
			},
		}

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/login", validBody)

		require.NoError(t, h.LoginUser(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service wrong-password error returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := &mocks.FakeUserService{
			LoginFn: func(_ context.Context, _, _, _ string) (*appdto.AuthResult, error) {
				return nil, apperrs.ErrWrongPassword("wrong password")
			},
		}

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/login", validBody)

		require.NoError(t, h.LoginUser(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

func TestUserHandler_RefreshToken(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	userID := uuid.New()
	svc := &mocks.FakeUserService{
		RefreshTokensFn: func(_ context.Context, refreshToken, deviceID string) (*appdto.AuthResult, error) {
			assert.Equal(t, "refresh-1", refreshToken)
			assert.Equal(t, "ios-3", deviceID)
			return validAuthResult(userID, string(entity.UserRoleRegular)), nil
		},
	}

	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodPost, "/auth/refresh", `{"refresh_token":"refresh-1","device_id":"ios-3"}`)

	require.NoError(t, h.RefreshToken(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestUserHandler_Logout(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	called := false
	svc := &mocks.FakeUserService{
		LogoutFn: func(_ context.Context, refreshToken, deviceID string) error {
			called = true
			assert.Equal(t, "refresh-2", refreshToken)
			assert.Equal(t, "ios-4", deviceID)
			return nil
		},
	}

	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodPost, "/auth/logout", `{"refresh_token":"refresh-2","device_id":"ios-4"}`)

	require.NoError(t, h.Logout(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, called)
}

func TestUserHandler_DeleteUserAccount(t *testing.T) {
	t.Parallel()

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		h := handler.NewUserHandler(&mocks.FakeUserService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/users/bad-id", "")
		c.SetParamNames("id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.DeleteUserAccount(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		svc := &mocks.FakeUserService{
			DeleteUserFn: func(_ context.Context, id uuid.UUID) error {
				assert.Equal(t, userID, id)
				return nil
			},
		}

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/users/"+userID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		withAuth(c, userID, "normal_user")

		require.NoError(t, h.DeleteUserAccount(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestUserHandler_GetAllUsers(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		h := handler.NewUserHandler(&mocks.FakeUserService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/admin/users?role=invalid", "")

		require.NoError(t, h.GetAllUsers(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		svc := &mocks.FakeUserService{
			GetUsersFn: func(_ context.Context, filter *appdto.UserFilter, limit, offset uint64) ([]*appdto.User, error) {
				require.NotNil(t, filter)
				require.NotNil(t, filter.SearchQuery)
				require.NotNil(t, filter.Role)
				assert.Equal(t, "john", *filter.SearchQuery)
				assert.Equal(t, string(entity.UserRoleRegular), *filter.Role)
				assert.Equal(t, uint64(10), limit)
				assert.Equal(t, uint64(5), offset)
				return []*appdto.User{validUserAppDTO(userID)}, nil
			},
		}

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/admin/users", `{"limit":10,"offset":5,"search":"john","role":"normal_user"}`)

		require.NoError(t, h.GetAllUsers(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestUserHandler_GetUserByID(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	userID := uuid.New()
	svc := &mocks.FakeUserService{
		GetUserByIDFn: func(_ context.Context, id uuid.UUID) (*appdto.User, error) {
			assert.Equal(t, userID, id)
			return validUserAppDTO(userID), nil
		},
	}

	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodGet, "/users/"+userID.String(), "")
	c.SetParamNames("id")
	c.SetParamValues(userID.String())

	require.NoError(t, h.GetUserByID(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestUserHandler_UpdateName(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	userID := uuid.New()
	svc := &mocks.FakeUserService{
		UpdateNameFn: func(_ context.Context, id uuid.UUID, firstname, lastname string) error {
			assert.Equal(t, userID, id)
			assert.Equal(t, "Jane", firstname)
			assert.Equal(t, "Smith", lastname)
			return nil
		},
	}

	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodPatch, "/users/"+userID.String()+"/name", `{"firstname":"Jane","lastname":"Smith"}`)
	c.SetParamNames("id")
	c.SetParamValues(userID.String())

	require.NoError(t, h.UpdateName(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestUserHandler_UpdateAvatar(t *testing.T) {
	t.Parallel()

	t.Run("success uploads avatar for authenticated user", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		svc := &mocks.FakeUserService{
			UploadWithFileFn: func(_ context.Context, id uuid.UUID, contentType string, body io.Reader) error {
				assert.Equal(t, userID, id)
				assert.Equal(t, "image/png", contentType)
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				assert.Equal(t, "avatar-bytes", string(bytes))
				return nil
			},
		}

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPatch, "/users/"+userID.String()+"/avatar", "image", "avatar.png", "image/png", []byte("avatar-bytes"))
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.UpdateAvatar(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("unsupported extension returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		h := handler.NewUserHandler(&mocks.FakeUserService{}, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPatch, "/users/"+userID.String()+"/avatar", "image", "avatar.gif", "image/gif", []byte("gif-bytes"))
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.UpdateAvatar(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("normalizes octet-stream uploads by extension", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		svc := &mocks.FakeUserService{
			UploadWithFileFn: func(_ context.Context, id uuid.UUID, contentType string, body io.Reader) error {
				assert.Equal(t, userID, id)
				assert.Equal(t, "image/png", contentType)
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				assert.Equal(t, "avatar-bytes", string(bytes))
				return nil
			},
		}

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPatch, "/users/"+userID.String()+"/avatar", "image", "avatar.png", "application/octet-stream", []byte("avatar-bytes"))
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.UpdateAvatar(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestUserHandler_CreateAvatarUploadURL(t *testing.T) {
	t.Parallel()

	t.Run("mismatched user returns 403", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		pathUserID := uuid.New()
		authUserID := uuid.New()

		h := handler.NewUserHandler(&mocks.FakeUserService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/users/"+pathUserID.String()+"/avatar/upload-url", `{"content_type":"image/png"}`)
		c.SetParamNames("id")
		c.SetParamValues(pathUserID.String())
		withAuth(c, authUserID, string(entity.UserRoleRegular))

		require.NoError(t, h.CreateAvatarUploadURL(c))
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		svc := &mocks.FakeUserService{
			UploadURLFn: func(_ context.Context, id uuid.UUID, contentType string) (string, error) {
				assert.Equal(t, userID, id)
				assert.Equal(t, "image/png", contentType)
				return "https://upload.example.com", nil
			},
		}

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/users/"+userID.String()+"/avatar/upload-url", `{"content_type":"image/png"}`)
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.CreateAvatarUploadURL(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestUserHandler_ConfirmAvatarUpload(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	userID := uuid.New()
	svc := &mocks.FakeUserService{
		ConfirmAvatarUploadFn: func(_ context.Context, id uuid.UUID, contentType string) error {
			assert.Equal(t, userID, id)
			assert.Equal(t, "image/webp", contentType)
			return nil
		},
	}

	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodPost, "/users/"+userID.String()+"/avatar/confirm", `{"content_type":"image/webp"}`)
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	withAuth(c, userID, string(entity.UserRoleRegular))

	require.NoError(t, h.ConfirmAvatarUpload(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestUserHandler_GetAvatarDownloadURL(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	userID := uuid.New()
	svc := &mocks.FakeUserService{
		DownloadAvatarURLFn: func(_ context.Context, id uuid.UUID) (string, error) {
			assert.Equal(t, userID, id)
			return "https://download.example.com", nil
		},
	}

	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodGet, "/users/"+userID.String()+"/avatar/download-url", "")
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	withAuth(c, userID, string(entity.UserRoleRegular))

	require.NoError(t, h.GetAvatarDownloadURL(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestUserHandler_UpdateUserRole(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	userID := uuid.New()
	svc := &mocks.FakeUserService{
		UpdateRoleFn: func(_ context.Context, id uuid.UUID, role string) error {
			assert.Equal(t, userID, id)
			assert.Equal(t, string(entity.OwnerRole), role)
			return nil
		},
	}

	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodPatch, "/users/"+userID.String()+"/role", `{"role":"parking_owner"}`)
	c.SetParamNames("id")
	c.SetParamValues(userID.String())

	require.NoError(t, h.UpdateUserRole(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestUserHandler_GetAvatarFile(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	userID := uuid.New()
	svc := &mocks.FakeUserService{
		DownloadAvatarFileFn: func(_ context.Context, id uuid.UUID) (io.ReadCloser, string, error) {
			assert.Equal(t, userID, id)
			return io.NopCloser(strings.NewReader("avatar-stream")), "image/png", nil
		},
	}

	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodGet, "/users/"+userID.String()+"/avatar", "")
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	withAuth(c, userID, string(entity.UserRoleRegular))

	require.NoError(t, h.GetAvatarFile(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "avatar-stream", rec.Body.String())
	assert.Equal(t, "image/png", rec.Header().Get(echo.HeaderContentType))
}
