package handler_test

import (
	"bytes"
	"context"
	"errors"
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
	"go.uber.org/mock/gomock"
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

func newUserSvcMock(t *testing.T) *mocks.MockUserService {
	t.Helper()
	return mocks.NewMockUserService(gomock.NewController(t))
}

func TestUserHandler_RegisterUser(t *testing.T) {
	t.Parallel()

	validBody := `{"firstname":"John","lastname":"Doe","password":"` + strongPassword + `","email":"john@example.com","role":"admin","device_id":"ios-1"}`

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/register", `{}`)

		require.NoError(t, h.RegisterUser(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid role is normalized and success returns 201", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			Register(
				gomock.Any(),
				"John", "Doe", strongPassword, "john@example.com",
				string(entity.UserRoleRegular), "ios-1",
			).
			Return(validAuthResult(userID, string(entity.UserRoleRegular)), nil)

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

		svc := newUserSvcMock(t)
		svc.EXPECT().
			Login(gomock.Any(), "john@example.com", strongPassword, "ios-2").
			Return(validAuthResult(userID, string(entity.OwnerRole)), nil)

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/login", validBody)

		require.NoError(t, h.LoginUser(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service wrong-password error returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)

		svc := newUserSvcMock(t)
		svc.EXPECT().
			Login(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrWrongPassword("wrong password"))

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

	svc := newUserSvcMock(t)
	svc.EXPECT().
		RefreshTokens(gomock.Any(), "refresh-1", "ios-3").
		Return(validAuthResult(userID, string(entity.UserRoleRegular)), nil)

	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodPost, "/auth/refresh", `{"refresh_token":"refresh-1","device_id":"ios-3"}`)

	require.NoError(t, h.RefreshToken(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestUserHandler_Logout(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)

	svc := newUserSvcMock(t)
	svc.EXPECT().
		Logout(gomock.Any(), "refresh-2", "ios-4").
		Return(nil)

	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodPost, "/auth/logout", `{"refresh_token":"refresh-2","device_id":"ios-4"}`)

	require.NoError(t, h.Logout(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestUserHandler_DeleteUserAccount(t *testing.T) {
	t.Parallel()

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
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

		svc := newUserSvcMock(t)
		svc.EXPECT().DeleteUser(gomock.Any(), userID).Return(nil)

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
		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/admin/users?role=invalid", "")

		require.NoError(t, h.GetAllUsers(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			GetUsers(
				gomock.Any(),
				gomock.Cond(func(f *appdto.UserFilter) bool {
					return f != nil &&
						f.SearchQuery != nil && *f.SearchQuery == "john" &&
						f.Role != nil && *f.Role == string(entity.UserRoleRegular)
				}),
				uint64(10), uint64(5),
			).
			Return([]*appdto.User{validUserAppDTO(userID)}, nil)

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

	svc := newUserSvcMock(t)
	svc.EXPECT().GetUserByID(gomock.Any(), userID).Return(validUserAppDTO(userID), nil)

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

	svc := newUserSvcMock(t)
	svc.EXPECT().UpdateName(gomock.Any(), userID, "Jane", "Smith").Return(nil)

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

		svc := newUserSvcMock(t)
		svc.EXPECT().
			UploadWithFile(gomock.Any(), userID, "image/png", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ uuid.UUID, _ string, body io.Reader) error {
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				assert.Equal(t, "avatar-bytes", string(bytes))
				return nil
			})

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

		svc := newUserSvcMock(t)
		// gif is unsupported -> handler short-circuits without calling service
		_ = svc

		h := handler.NewUserHandler(svc, zap.NewNop())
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

		svc := newUserSvcMock(t)
		svc.EXPECT().
			UploadWithFile(gomock.Any(), userID, "image/png", gomock.Any()).
			Return(nil)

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

		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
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

		svc := newUserSvcMock(t)
		svc.EXPECT().
			UploadURL(gomock.Any(), userID, "image/png").
			Return("https://upload.example.com", nil)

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

	svc := newUserSvcMock(t)
	svc.EXPECT().
		ConfirmAvatarUpload(gomock.Any(), userID, "image/webp").
		Return(nil)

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

	svc := newUserSvcMock(t)
	svc.EXPECT().
		DownloadAvatarURL(gomock.Any(), userID).
		Return("https://download.example.com", nil)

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

	svc := newUserSvcMock(t)
	svc.EXPECT().
		UpdateRole(gomock.Any(), userID, string(entity.OwnerRole)).
		Return(nil)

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

	svc := newUserSvcMock(t)
	svc.EXPECT().
		DownloadAvatarFile(gomock.Any(), userID).
		Return(io.NopCloser(strings.NewReader("avatar-stream")), "image/png", nil)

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

// ---------------------------------------------------------------------------
// CountUsers
// ---------------------------------------------------------------------------

func TestUserHandler_CountUsers(t *testing.T) {
	t.Parallel()

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newUserSvcMock(t)
		svc.EXPECT().CountUsers(gomock.Any()).Return(int64(7), nil)

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/admin/users/count", "")

		require.NoError(t, h.CountUsers(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "7")
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newUserSvcMock(t)
		svc.EXPECT().CountUsers(gomock.Any()).Return(int64(0), apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/admin/users/count", "")

		require.NoError(t, h.CountUsers(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// Additional missing cases
// ---------------------------------------------------------------------------

func TestUserHandler_DeleteUserAccount_ForbiddenCase(t *testing.T) {
	t.Parallel()

	t.Run("forbidden when caller is not owner and not admin returns 403", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		targetID := uuid.New()
		callerID := uuid.New()

		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/users/"+targetID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(targetID.String())
		withAuth(c, callerID, string(entity.UserRoleRegular))

		require.NoError(t, h.DeleteUserAccount(c))
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}

func TestUserHandler_LoginUser_ValidationFailure(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/login", `{}`)

		require.NoError(t, h.LoginUser(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestUserHandler_RefreshToken_Extra(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/refresh", `{}`)

		require.NoError(t, h.RefreshToken(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestUserHandler_Logout_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newUserSvcMock(t)
		svc.EXPECT().
			Logout(gomock.Any(), "refresh-err", "ios-err").
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/logout", `{"refresh_token":"refresh-err","device_id":"ios-err"}`)

		require.NoError(t, h.Logout(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestUserHandler_GetUserByID_Extra(t *testing.T) {
	t.Parallel()

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			GetUserByID(gomock.Any(), userID).
			Return(nil, apperrs.ErrUserNotFound("not found"))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/users/"+userID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(userID.String())

		require.NoError(t, h.GetUserByID(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			GetUserByID(gomock.Any(), userID).
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/users/"+userID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(userID.String())

		require.NoError(t, h.GetUserByID(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestUserHandler_UpdateName_NotFound(t *testing.T) {
	t.Parallel()

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			UpdateName(gomock.Any(), userID, gomock.Any(), gomock.Any()).
			Return(apperrs.ErrUserNotFound("not found"))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/users/"+userID.String()+"/name", `{"firstname":"Jane","lastname":"Smith"}`)
		c.SetParamNames("id")
		c.SetParamValues(userID.String())

		require.NoError(t, h.UpdateName(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestUserHandler_ConfirmAvatarUpload_Extra(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/users/"+userID.String()+"/avatar/confirm", `{"content_type":"image/webp"}`)
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		// No withAuth call so JWT is missing

		require.NoError(t, h.ConfirmAvatarUpload(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

// TestRequireJWTOwner_NoAuth tests the requireJWTOwner utility via CreateAvatarUploadURL
// when there is no JWT token in context at all.
func TestRequireJWTOwner_NoAuth(t *testing.T) {
	t.Parallel()

	t.Run("missing auth on CreateAvatarUploadURL returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/users/"+userID.String()+"/avatar/upload-url", `{"content_type":"image/png"}`)
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		// No withAuth — no JWT

		require.NoError(t, h.CreateAvatarUploadURL(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

// TestLoggerWithUsecase_NilLogger tests the nil-logger branch in loggerWithUsecase.
// We use a validation failure path which uses badRequest (nil-safe) rather than handleError.
func TestLoggerWithUsecase_NilLogger(t *testing.T) {
	t.Parallel()

	t.Run("nil logger handler returns 400 on invalid UUID without panicking", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)

		svc := newUserSvcMock(t)

		// Pass nil logger — the handler calls loggerWithUsecase(nil, ...) which returns nil.
		// DeleteUserAccount will hit the invalid UUID path and call badRequest(c, nil, ...)
		// which checks if l != nil before logging.
		h := handler.NewUserHandler(svc, nil)
		c, rec := jsonCtx(e, http.MethodDelete, "/users/not-a-uuid", "")
		c.SetParamNames("id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.DeleteUserAccount(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// Service error cases for avatar / role / getAllUsers endpoints
// ---------------------------------------------------------------------------

func TestUserHandler_UpdateAvatar_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			UploadWithFile(gomock.Any(), userID, gomock.Any(), gomock.Any()).
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPatch, "/users/"+userID.String()+"/avatar", "image", "avatar.png", "image/png", []byte("data"))
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.UpdateAvatar(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("mismatched user returns 403", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		pathUserID := uuid.New()
		authUserID := uuid.New()

		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPatch, "/users/"+pathUserID.String()+"/avatar", "image", "avatar.png", "image/png", []byte("data"))
		c.SetParamNames("id")
		c.SetParamValues(pathUserID.String())
		withAuth(c, authUserID, string(entity.UserRoleRegular))

		require.NoError(t, h.UpdateAvatar(c))
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}

func TestUserHandler_CreateAvatarUploadURL_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			UploadURL(gomock.Any(), userID, "image/png").
			Return("", apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/users/"+userID.String()+"/avatar/upload-url", `{"content_type":"image/png"}`)
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.CreateAvatarUploadURL(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestUserHandler_ConfirmAvatarUpload_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			ConfirmAvatarUpload(gomock.Any(), userID, "image/webp").
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/users/"+userID.String()+"/avatar/confirm", `{"content_type":"image/webp"}`)
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.ConfirmAvatarUpload(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestUserHandler_GetAvatarDownloadURL_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			DownloadAvatarURL(gomock.Any(), userID).
			Return("", apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/users/"+userID.String()+"/avatar/url", "")
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.GetAvatarDownloadURL(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/users/"+userID.String()+"/avatar/url", "")
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		// No withAuth — no JWT

		require.NoError(t, h.GetAvatarDownloadURL(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

func TestUserHandler_UpdateUserRole_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			UpdateRole(gomock.Any(), userID, string(entity.OwnerRole)).
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/users/"+userID.String()+"/role", `{"role":"parking_owner"}`)
		c.SetParamNames("id")
		c.SetParamValues(userID.String())

		require.NoError(t, h.UpdateUserRole(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/users/"+userID.String()+"/role", `{}`)
		c.SetParamNames("id")
		c.SetParamValues(userID.String())

		require.NoError(t, h.UpdateUserRole(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestUserHandler_GetAvatarFile_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			DownloadAvatarFile(gomock.Any(), userID).
			Return(nil, "", apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/users/"+userID.String()+"/avatar/file", "")
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.GetAvatarFile(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/users/"+userID.String()+"/avatar/file", "")
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		// No withAuth — no JWT

		require.NoError(t, h.GetAvatarFile(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

func TestUserHandler_GetAllUsers_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)

		svc := newUserSvcMock(t)
		svc.EXPECT().
			GetUsers(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/admin/users", "")

		require.NoError(t, h.GetAllUsers(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestUserHandler_UpdateName_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			UpdateName(gomock.Any(), userID, "Jane", "Smith").
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/users/"+userID.String()+"/name", `{"firstname":"Jane","lastname":"Smith"}`)
		c.SetParamNames("id")
		c.SetParamValues(userID.String())

		require.NoError(t, h.UpdateName(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestUserHandler_DeleteUserAccount_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newUserSvcMock(t)
		svc.EXPECT().
			DeleteUser(gomock.Any(), userID).
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/users/"+userID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(userID.String())
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.DeleteUserAccount(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestUserHandler_Logout_ValidationFailure(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		svc := newUserSvcMock(t)
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/logout", `{}`)

		require.NoError(t, h.Logout(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestUserHandler_RegisterUser_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("email already exists returns 409", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)

		svc := newUserSvcMock(t)
		svc.EXPECT().
			Register(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrEmailAlreadyExists("email in use", nil))

		validBody := `{"firstname":"John","lastname":"Doe","password":"` + strongPassword + `","email":"john@example.com","role":"admin","device_id":"ios-1"}`
		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/register", validBody)

		require.NoError(t, h.RegisterUser(c))
		assert.Equal(t, http.StatusConflict, rec.Code)
	})
}

func TestUserHandler_RefreshToken_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("invalid refresh token returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)

		svc := newUserSvcMock(t)
		svc.EXPECT().
			RefreshTokens(gomock.Any(), "bad-token", "ios-X").
			Return(nil, apperrs.ErrInvalidRefreshToken(errors.New("token invalid")))

		h := handler.NewUserHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/auth/refresh", `{"refresh_token":"bad-token","device_id":"ios-X"}`)

		require.NoError(t, h.RefreshToken(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestUserHandler_RegisterUser_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/auth/register", `{broken`)
	require.NoError(t, h.RegisterUser(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_LoginUser_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/auth/login", `{broken`)
	require.NoError(t, h.LoginUser(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_RefreshToken_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/auth/refresh", `{broken`)
	require.NoError(t, h.RefreshToken(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_Logout_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/auth/logout", `{broken`)
	require.NoError(t, h.Logout(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_DeleteUserAccount_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodDelete, "/users/"+uuid.New().String(), "")
	require.NoError(t, h.DeleteUserAccount(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_GetUserByID_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/users/"+uuid.New().String(), "")
	require.NoError(t, h.GetUserByID(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_UpdateAvatar_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/users/"+uuid.New().String()+"/avatar", "")
	require.NoError(t, h.UpdateAvatar(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_GetAvatarDownloadURL_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/users/"+uuid.New().String()+"/avatar/download-url", "")
	require.NoError(t, h.GetAvatarDownloadURL(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_GetAvatarFile_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/users/"+uuid.New().String()+"/avatar", "")
	require.NoError(t, h.GetAvatarFile(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_GetAllUsers_BindError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/admin/users?limit=not-a-number", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	require.NoError(t, h.GetAllUsers(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_UpdateName_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/users/"+uuid.New().String()+"/name", `{broken`)
	require.NoError(t, h.UpdateName(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_CreateAvatarUploadURL_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/users/"+uuid.New().String()+"/avatar/upload-url", `{broken`)
	require.NoError(t, h.CreateAvatarUploadURL(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_ConfirmAvatarUpload_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/users/"+uuid.New().String()+"/avatar/confirm", `{broken`)
	require.NoError(t, h.ConfirmAvatarUpload(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_UpdateUserRole_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/users/"+uuid.New().String()+"/role", `{broken`)
	require.NoError(t, h.UpdateUserRole(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// USER – validate error paths (no validator → ErrValidatorNotRegistered)
// These cover the c.Validate() → validationError fallback path.
// ---------------------------------------------------------------------------

func TestUserHandler_GetUserByID_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	userID := uuid.New()
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/users/"+userID.String(), "")
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	require.NoError(t, h.GetUserByID(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_UpdateName_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	userID := uuid.New()
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/users/"+userID.String()+"/name", `{"firstname":"Jane","lastname":"Smith"}`)
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	require.NoError(t, h.UpdateName(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_UpdateAvatar_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	userID := uuid.New()
	c, rec := multipartCtxWithContentType(t, e, http.MethodPatch, "/users/"+userID.String()+"/avatar", "image", "avatar.png", "image/png", []byte("data"))
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	withAuth(c, userID, string(entity.UserRoleRegular))
	require.NoError(t, h.UpdateAvatar(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_CreateAvatarUploadURL_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	userID := uuid.New()
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/users/"+userID.String()+"/avatar/upload-url", `{"content_type":"image/png"}`)
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	withAuth(c, userID, string(entity.UserRoleRegular))
	require.NoError(t, h.CreateAvatarUploadURL(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_ConfirmAvatarUpload_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	userID := uuid.New()
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/users/"+userID.String()+"/avatar/confirm", `{"content_type":"image/webp"}`)
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	withAuth(c, userID, string(entity.UserRoleRegular))
	require.NoError(t, h.ConfirmAvatarUpload(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_GetAvatarDownloadURL_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	userID := uuid.New()
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/users/"+userID.String()+"/avatar/download-url", "")
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	withAuth(c, userID, string(entity.UserRoleRegular))
	require.NoError(t, h.GetAvatarDownloadURL(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUserHandler_GetAvatarFile_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	userID := uuid.New()
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/users/"+userID.String()+"/avatar", "")
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	withAuth(c, userID, string(entity.UserRoleRegular))
	require.NoError(t, h.GetAvatarFile(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// USER – UpdateAvatar specific paths
// ---------------------------------------------------------------------------

// user.go:424-426 FormFile error: call UpdateAvatar without multipart form
func TestUserHandler_UpdateAvatar_FormFileError(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	svc := newUserSvcMock(t)
	userID := uuid.New()
	h := handler.NewUserHandler(svc, zap.NewNop())
	// Send plain JSON instead of multipart – FormFile("image") will fail
	c, rec := jsonCtx(e, http.MethodPatch, "/users/"+userID.String()+"/avatar", `{}`)
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	withAuth(c, userID, string(entity.UserRoleRegular))
	require.NoError(t, h.UpdateAvatar(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// user.go:439-441 empty file (size == 0)
func TestUserHandler_UpdateAvatar_EmptyFile(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	svc := newUserSvcMock(t)
	userID := uuid.New()
	h := handler.NewUserHandler(svc, zap.NewNop())
	// Upload a zero-byte file
	c, rec := multipartCtxWithContentType(t, e, http.MethodPatch, "/users/"+userID.String()+"/avatar", "image", "avatar.png", "image/png", []byte{})
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	withAuth(c, userID, string(entity.UserRoleRegular))
	require.NoError(t, h.UpdateAvatar(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}


// ---------------------------------------------------------------------------
// User – DeleteUserAccount unauthorized path (line 242)
// ---------------------------------------------------------------------------

func TestUserHandler_DeleteUserAccount_Unauthorized(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	userID := uuid.New()
	c, rec := jsonCtx(e, http.MethodDelete, "/users/"+userID.String(), "")
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	// No withAuth → no JWT
	require.NoError(t, h.DeleteUserAccount(c))
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

// ---------------------------------------------------------------------------
// UpdateName – validate error
// ---------------------------------------------------------------------------

func TestUserHandler_UpdateName_ValidateErrorDirect(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newUserSvcMock(t)
	h := handler.NewUserHandler(svc, zap.NewNop())
	userID := uuid.New()
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/users/"+userID.String()+"/name", `{"firstname":"Jane","lastname":"Smith"}`)
	c.SetParamNames("id")
	c.SetParamValues(userID.String())
	require.NoError(t, h.UpdateName(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
