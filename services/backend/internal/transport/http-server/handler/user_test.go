package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	appdto "github.com/estmaxime/parkly/internal/application/dto"
	apperrs "github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/estmaxime/parkly/mocks/handler"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func authResultFixture(userID uuid.UUID, role string) *appdto.AuthResult {
	return &appdto.AuthResult{
		TokenPair: appdto.TokenPair{AccessToken: "access-token", RefreshToken: "refresh-token"},
		UserID:    userID,
		Role:      role,
	}
}

func TestUserHandlerRegisterUser(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	validBody := `{"firstname":"Jane","lastname":"Driver","email":"jane@example.com","password":"password123","role":"parking_owner","device_id":"ios-1"}`
	testCases := []struct {
		name       string
		body       string
		setup      func(*handlermocks.MockUserService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "validation error",
			body:       `{"firstname":"J","lastname":"Driver","email":"bad","password":"short","device_id":"ios-1"}`,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name: "service error",
			body: validBody,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					Register(gomock.Any(), "Jane", "Driver", "password123", "jane@example.com", string(entity.OwnerRole), "ios-1").
					Return(nil, apperrs.ErrEmailAlreadyExists("email exists", nil))
			},
			wantStatus: http.StatusConflict,
			wantMsg:    "email exists",
		},
		{
			name: "success",
			body: validBody,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					Register(gomock.Any(), "Jane", "Driver", "password123", "jane@example.com", string(entity.OwnerRole), "ios-1").
					Return(authResultFixture(userID, string(entity.OwnerRole)), nil)
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "user registered successfully",
		},
		{
			name: "defaults missing role to regular user",
			body: `{"firstname":"Jane","lastname":"Driver","email":"jane@example.com","password":"password123","device_id":"ios-1"}`,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					Register(gomock.Any(), "Jane", "Driver", "password123", "jane@example.com", string(entity.UserRoleRegular), "ios-1").
					Return(authResultFixture(userID, string(entity.UserRoleRegular)), nil)
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "user registered successfully",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockUserService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, http.MethodPost, "/auth/register", testCase.body)
			h := NewUserHandler(svc, zap.NewNop())
			if err := h.RegisterUser(c); err != nil {
				t.Fatalf("RegisterUser: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestUserHandlerAuthSessionEndpoints(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	testCases := []struct {
		name       string
		body       string
		run        func(*UserHandler, echo.Context) error
		setup      func(*handlermocks.MockUserService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "login validation error",
			body:       `{"email":"bad","password":"","device_id":"ios-1"}`,
			run:        (*UserHandler).LoginUser,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name:       "refresh validation error",
			body:       `{"refresh_token":"","device_id":"ios-1"}`,
			run:        (*UserHandler).RefreshToken,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name:       "logout validation error",
			body:       `{"refresh_token":"refresh","device_id":""}`,
			run:        (*UserHandler).Logout,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name: "login service error",
			body: `{"email":"jane@example.com","password":"password123","device_id":"ios-1"}`,
			run:  (*UserHandler).LoginUser,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					Login(gomock.Any(), "jane@example.com", "password123", "ios-1").
					Return(nil, apperrs.ErrUnauthenticated("invalid credentials"))
			},
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "invalid credentials",
		},
		{
			name: "login success",
			body: `{"email":"jane@example.com","password":"password123","device_id":"ios-1"}`,
			run:  (*UserHandler).LoginUser,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					Login(gomock.Any(), "jane@example.com", "password123", "ios-1").
					Return(authResultFixture(userID, string(entity.UserRoleRegular)), nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "logged in successfully",
		},
		{
			name: "refresh service error",
			body: `{"refresh_token":"refresh","device_id":"ios-1"}`,
			run:  (*UserHandler).RefreshToken,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					RefreshTokens(gomock.Any(), "refresh", "ios-1").
					Return(nil, apperrs.ErrUnauthenticated("invalid refresh token"))
			},
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "invalid refresh token",
		},
		{
			name: "refresh success",
			body: `{"refresh_token":"refresh","device_id":"ios-1"}`,
			run:  (*UserHandler).RefreshToken,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					RefreshTokens(gomock.Any(), "refresh", "ios-1").
					Return(authResultFixture(userID, string(entity.UserRoleRegular)), nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "tokens refreshed successfully",
		},
		{
			name: "logout service error",
			body: `{"refresh_token":"refresh","device_id":"ios-1"}`,
			run:  (*UserHandler).Logout,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					Logout(gomock.Any(), "refresh", "ios-1").
					Return(apperrs.ErrInvalidInput("logout failed", nil))
			},
			wantStatus: http.StatusBadRequest,
			wantMsg:    "logout failed",
		},
		{
			name: "logout success",
			body: `{"refresh_token":"refresh","device_id":"ios-1"}`,
			run:  (*UserHandler).Logout,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					Logout(gomock.Any(), "refresh", "ios-1").
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "logged out successfully",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockUserService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, http.MethodPost, "/auth", testCase.body)
			h := NewUserHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func userDTOFixture(userID uuid.UUID) *appdto.User {
	return &appdto.User{
		ID:        userID,
		Firstname: "Jane",
		Lastname:  "Driver",
		Email:     "jane@example.com",
		Role:      string(entity.UserRoleRegular),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func TestUserHandlerManagementEndpoints(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	otherID := uuid.New()
	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		authUserID *uuid.UUID
		run        func(*UserHandler, echo.Context) error
		setup      func(*handlermocks.MockUserService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "delete account success",
			method:     http.MethodDelete,
			target:     "/users/" + userID.String(),
			paramName:  "id",
			paramValue: userID.String(),
			authUserID: &userID,
			run:        (*UserHandler).DeleteUserAccount,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().DeleteUser(gomock.Any(), userID).Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "user deleted",
		},
		{
			name:       "delete account forbidden",
			method:     http.MethodDelete,
			target:     "/users/" + userID.String(),
			paramName:  "id",
			paramValue: userID.String(),
			authUserID: &otherID,
			run:        (*UserHandler).DeleteUserAccount,
			wantStatus: http.StatusForbidden,
			wantMsg:    "authenticated user does not match user id",
		},
		{
			name:       "delete account missing authentication",
			method:     http.MethodDelete,
			target:     "/users/" + userID.String(),
			paramName:  "id",
			paramValue: userID.String(),
			run:        (*UserHandler).DeleteUserAccount,
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing authentication",
		},
		{
			// Older app versions still send the removed delete_listings_with_bookings flag; it is ignored.
			name:       "admin delete success ignores the old listings flag",
			method:     http.MethodDelete,
			target:     "/admin/users/" + userID.String() + "?delete_listings_with_bookings=false",
			paramName:  "id",
			paramValue: userID.String(),
			run:        (*UserHandler).AdminDeleteUser,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().AdminDeleteUser(gomock.Any(), userID).Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "user deleted",
		},
		{
			name:   "count users",
			method: http.MethodGet,
			target: "/admin/users/count",
			run:    (*UserHandler).CountUsers,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().CountUsers(gomock.Any()).Return(int64(7), nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "Users count fetched",
		},
		{
			name:   "get all users",
			method: http.MethodGet,
			target: "/admin/users?limit=10&offset=2&search=jane&role=normal_user",
			run:    (*UserHandler).GetAllUsers,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					GetUsers(gomock.Any(), gomock.Any(), uint64(10), uint64(2)).
					Return([]*appdto.User{userDTOFixture(userID)}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "all users fetched",
		},
		{
			name:       "get user by id",
			method:     http.MethodGet,
			target:     "/users/" + userID.String(),
			paramName:  "id",
			paramValue: userID.String(),
			run:        (*UserHandler).GetUserByID,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().GetUserByID(gomock.Any(), userID).Return(userDTOFixture(userID), nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "user fetched",
		},
		{
			name:       "update name",
			method:     http.MethodPatch,
			target:     "/users/" + userID.String() + "/name",
			body:       `{"firstname":"Janet","lastname":"Driver"}`,
			paramName:  "id",
			paramValue: userID.String(),
			authUserID: &userID,
			run:        (*UserHandler).UpdateName,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().UpdateName(gomock.Any(), userID, "Janet", "Driver").Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "name updated",
		},
		{
			name:       "update name forbidden",
			method:     http.MethodPatch,
			target:     "/users/" + userID.String() + "/name",
			body:       `{"firstname":"Janet","lastname":"Driver"}`,
			paramName:  "id",
			paramValue: userID.String(),
			authUserID: &otherID,
			run:        (*UserHandler).UpdateName,
			wantStatus: http.StatusForbidden,
			wantMsg:    "authenticated user does not match user id",
		},
		{
			name:       "update name missing authentication",
			method:     http.MethodPatch,
			target:     "/users/" + userID.String() + "/name",
			body:       `{"firstname":"Janet","lastname":"Driver"}`,
			paramName:  "id",
			paramValue: userID.String(),
			run:        (*UserHandler).UpdateName,
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing authentication",
		},
		{
			name:       "create avatar upload url",
			method:     http.MethodPost,
			target:     "/users/" + userID.String() + "/avatar/upload-url",
			body:       `{"content_type":"image/png"}`,
			paramName:  "id",
			paramValue: userID.String(),
			authUserID: &userID,
			run:        (*UserHandler).CreateAvatarUploadURL,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().UploadURL(gomock.Any(), userID, "image/png").Return("https://upload.test/avatar", nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "avatar upload url created",
		},
		{
			name:       "confirm avatar upload",
			method:     http.MethodPost,
			target:     "/users/" + userID.String() + "/avatar/confirm",
			body:       `{"content_type":"image/png"}`,
			paramName:  "id",
			paramValue: userID.String(),
			authUserID: &userID,
			run:        (*UserHandler).ConfirmAvatarUpload,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().ConfirmAvatarUpload(gomock.Any(), userID, "image/png").Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "avatar upload confirmed",
		},
		{
			name:       "get avatar download url",
			method:     http.MethodGet,
			target:     "/users/" + userID.String() + "/avatar/url",
			paramName:  "id",
			paramValue: userID.String(),
			run:        (*UserHandler).GetAvatarDownloadURL,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().DownloadAvatarURL(gomock.Any(), userID).Return("https://download.test/avatar", nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "avatar download url created",
		},
		{
			name:       "update user role",
			method:     http.MethodPatch,
			target:     "/users/" + userID.String() + "/role",
			body:       `{"role":"parking_owner"}`,
			paramName:  "id",
			paramValue: userID.String(),
			authUserID: &userID,
			run:        (*UserHandler).UpdateUserRole,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().UpdateRole(gomock.Any(), userID, string(entity.OwnerRole)).Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "user role updated",
		},
		{
			name:       "update user role forbidden",
			method:     http.MethodPatch,
			target:     "/users/" + userID.String() + "/role",
			body:       `{"role":"parking_owner"}`,
			paramName:  "id",
			paramValue: userID.String(),
			authUserID: &otherID,
			run:        (*UserHandler).UpdateUserRole,
			wantStatus: http.StatusForbidden,
			wantMsg:    "authenticated user does not match user id",
		},
		{
			name:       "update user role missing authentication",
			method:     http.MethodPatch,
			target:     "/users/" + userID.String() + "/role",
			body:       `{"role":"parking_owner"}`,
			paramName:  "id",
			paramValue: userID.String(),
			run:        (*UserHandler).UpdateUserRole,
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing authentication",
		},
		{
			name:       "get avatar file",
			method:     http.MethodGet,
			target:     "/users/" + userID.String() + "/avatar/file",
			paramName:  "id",
			paramValue: userID.String(),
			authUserID: &userID,
			run:        (*UserHandler).GetAvatarFile,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().DownloadAvatarFile(gomock.Any(), userID).Return(io.NopCloser(bytes.NewReader([]byte("avatar"))), "image/png", nil)
			},
			wantStatus: http.StatusOK,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockUserService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			if testCase.authUserID != nil {
				withUser(c, *testCase.authUserID, string(entity.UserRoleRegular))
			}
			h := NewUserHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			if testCase.wantMsg != "" {
				got := decodeResponse(t, rec)
				if got.Message != testCase.wantMsg {
					t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
				}
			}
		})
	}
}

func TestUserHandlerGetUserByIDPrivateFields(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	otherID := uuid.New()
	stripeCustomerID := "cus_123"
	testCases := []struct {
		name        string
		authUserID  *uuid.UUID
		authRole    entity.UserRole
		wantPrivate bool
	}{
		{name: "own profile", authUserID: &userID, authRole: entity.UserRoleRegular, wantPrivate: true},
		{name: "admin", authUserID: &otherID, authRole: entity.AdminRole, wantPrivate: true},
		{name: "other regular user", authUserID: &otherID, authRole: entity.UserRoleRegular},
		{name: "other parking owner", authUserID: &otherID, authRole: entity.OwnerRole},
		{name: "missing authentication"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockUserService(ctrl)
			user := userDTOFixture(userID)
			user.StripeCustomerID = &stripeCustomerID
			svc.EXPECT().GetUserByID(gomock.Any(), userID).Return(user, nil)

			_, c, rec := newJSONContext(t, http.MethodGet, "/users/"+userID.String(), "")
			setPathParam(c, "id", userID.String())

			if testCase.authUserID != nil {
				withUser(c, *testCase.authUserID, string(testCase.authRole))
			}

			h := NewUserHandler(svc, zap.NewNop())
			if err := h.GetUserByID(c); err != nil {
				t.Fatalf("GetUserByID: %v", err)
			}

			if rec.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusOK, rec.Code, rec.Body.String())
			}

			var body struct {
				Attached map[string]any `json:"attached"`
			}

			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v; body=%s", err, rec.Body.String())
			}

			if body.Attached["id"] != userID.String() || body.Attached["firstname"] != "Jane" {
				t.Fatalf("expected public profile fields, got %v", body.Attached)
			}

			email, hasEmail := body.Attached["email"]
			stripeID, hasStripeID := body.Attached["stripe_customer_id"]

			switch {
			case testCase.wantPrivate && (email != "jane@example.com" || stripeID != stripeCustomerID):
				t.Fatalf("expected email and stripe_customer_id, got %v", body.Attached)
			case !testCase.wantPrivate && (hasEmail || hasStripeID):
				t.Fatalf("expected email and stripe_customer_id to be hidden, got %v", body.Attached)
			}
		})
	}
}

func TestUserHandlerUpdateAvatar(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	testCases := []struct {
		name       string
		authUserID uuid.UUID
		setup      func(*handlermocks.MockUserService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "forbidden",
			authUserID: uuid.New(),
			wantStatus: http.StatusForbidden,
			wantMsg:    "authenticated user does not match user id",
		},
		{
			name:       "success",
			authUserID: userID,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					UploadWithFile(gomock.Any(), userID, "image/jpeg", gomock.Any()).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "avatar updated",
		},
		{
			name:       "service error",
			authUserID: userID,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					UploadWithFile(gomock.Any(), userID, "image/jpeg", gomock.Any()).
					Return(apperrs.ErrInvalidInput("avatar upload failed", nil))
			},
			wantStatus: http.StatusBadRequest,
			wantMsg:    "avatar upload failed",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockUserService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			c, rec := newMultipartContext(t, "/users/"+userID.String()+"/avatar", "image", "avatar.jpg", "image/jpeg", []byte("avatar-bytes"))
			setPathParam(c, "id", userID.String())
			withUser(c, testCase.authUserID, string(entity.UserRoleRegular))
			h := NewUserHandler(svc, zap.NewNop())
			if err := h.UpdateAvatar(c); err != nil {
				t.Fatalf("UpdateAvatar: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestUserHandlerUpdateAvatarValidationErrors(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	testCases := []struct {
		name       string
		fileName   string
		content    []byte
		wantMsg    string
		wantStatus int
	}{
		{
			name:       "unsupported extension",
			fileName:   "avatar.gif",
			content:    []byte("avatar-bytes"),
			wantStatus: http.StatusBadRequest,
			wantMsg:    "unsupported image format; allowed: .jpg, .jpeg, .png, .webp",
		},
		{
			name:       "empty file",
			fileName:   "avatar.jpg",
			content:    nil,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "image file is empty",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockUserService(ctrl)
			c, rec := newMultipartContext(t, "/users/"+userID.String()+"/avatar", "image", testCase.fileName, "image/jpeg", testCase.content)
			setPathParam(c, "id", userID.String())
			withUser(c, userID, string(entity.UserRoleRegular))
			h := NewUserHandler(svc, zap.NewNop())
			if err := h.UpdateAvatar(c); err != nil {
				t.Fatalf("UpdateAvatar: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestUserHandlerValidationErrors(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		auth       bool
		run        func(*UserHandler, echo.Context) error
	}{
		{name: "admin delete invalid id", method: http.MethodDelete, target: "/admin/users/bad", paramName: "id", paramValue: "bad", run: (*UserHandler).AdminDeleteUser},
		{name: "get user invalid id", method: http.MethodGet, target: "/users/bad", paramName: "id", paramValue: "bad", run: (*UserHandler).GetUserByID},
		{name: "update name invalid body", method: http.MethodPatch, target: "/users/bad/name", body: `{}`, paramName: "id", paramValue: "bad", run: (*UserHandler).UpdateName},
		{name: "create avatar url invalid body", method: http.MethodPost, target: "/users/bad/avatar/upload-url", body: `{}`, paramName: "id", paramValue: "bad", auth: true, run: (*UserHandler).CreateAvatarUploadURL},
		{name: "create avatar url missing auth", method: http.MethodPost, target: "/users/" + userID.String() + "/avatar/upload-url", body: `{"content_type":"image/png"}`, paramName: "id", paramValue: userID.String(), run: (*UserHandler).CreateAvatarUploadURL},
		{name: "confirm avatar invalid body", method: http.MethodPost, target: "/users/bad/avatar/confirm", body: `{}`, paramName: "id", paramValue: "bad", auth: true, run: (*UserHandler).ConfirmAvatarUpload},
		{name: "confirm avatar missing auth", method: http.MethodPost, target: "/users/" + userID.String() + "/avatar/confirm", body: `{"content_type":"image/png"}`, paramName: "id", paramValue: userID.String(), run: (*UserHandler).ConfirmAvatarUpload},
		{name: "avatar download invalid id", method: http.MethodGet, target: "/users/bad/avatar/url", paramName: "id", paramValue: "bad", run: (*UserHandler).GetAvatarDownloadURL},
		{name: "update role invalid body", method: http.MethodPatch, target: "/users/bad/role", body: `{"role":"admin"}`, paramName: "id", paramValue: "bad", run: (*UserHandler).UpdateUserRole},
		{name: "avatar file invalid id", method: http.MethodGet, target: "/users/bad/avatar/file", paramName: "id", paramValue: "bad", auth: true, run: (*UserHandler).GetAvatarFile},
		{name: "avatar file missing auth", method: http.MethodGet, target: "/users/" + userID.String() + "/avatar/file", paramName: "id", paramValue: userID.String(), run: (*UserHandler).GetAvatarFile},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockUserService(ctrl)
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			if testCase.auth {
				withUser(c, userID, string(entity.UserRoleRegular))
			}
			h := NewUserHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			wantStatus := http.StatusBadRequest
			if testCase.name == "create avatar url missing auth" || testCase.name == "confirm avatar missing auth" || testCase.name == "avatar file missing auth" {
				wantStatus = http.StatusUnauthorized
			}
			if rec.Code != wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestUserHandlerServiceErrors(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	serviceErr := apperrs.ErrInvalidInput("user service failed", nil)
	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		auth       bool
		run        func(*UserHandler, echo.Context) error
		setup      func(*handlermocks.MockUserService)
	}{
		{
			name:       "delete account",
			method:     http.MethodDelete,
			target:     "/users/" + userID.String(),
			paramName:  "id",
			paramValue: userID.String(),
			auth:       true,
			run:        (*UserHandler).DeleteUserAccount,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().DeleteUser(gomock.Any(), userID).Return(serviceErr)
			},
		},
		{
			name:       "admin delete",
			method:     http.MethodDelete,
			target:     "/admin/users/" + userID.String(),
			paramName:  "id",
			paramValue: userID.String(),
			run:        (*UserHandler).AdminDeleteUser,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().AdminDeleteUser(gomock.Any(), userID).Return(serviceErr)
			},
		},
		{
			name:   "count users",
			method: http.MethodGet,
			target: "/admin/users/count",
			run:    (*UserHandler).CountUsers,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().CountUsers(gomock.Any()).Return(int64(0), serviceErr)
			},
		},
		{
			name:   "get all",
			method: http.MethodGet,
			target: "/admin/users",
			run:    (*UserHandler).GetAllUsers,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().GetUsers(gomock.Any(), gomock.Any(), uint64(0), uint64(0)).Return(nil, serviceErr)
			},
		},
		{
			name:       "get by id",
			method:     http.MethodGet,
			target:     "/users/" + userID.String(),
			paramName:  "id",
			paramValue: userID.String(),
			run:        (*UserHandler).GetUserByID,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().GetUserByID(gomock.Any(), userID).Return(nil, serviceErr)
			},
		},
		{
			name:       "update name",
			method:     http.MethodPatch,
			target:     "/users/" + userID.String() + "/name",
			body:       `{"firstname":"Janet","lastname":"Driver"}`,
			paramName:  "id",
			paramValue: userID.String(),
			auth:       true,
			run:        (*UserHandler).UpdateName,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().UpdateName(gomock.Any(), userID, "Janet", "Driver").Return(serviceErr)
			},
		},
		{
			name:       "avatar upload url",
			method:     http.MethodPost,
			target:     "/users/" + userID.String() + "/avatar/upload-url",
			body:       `{"content_type":"image/png"}`,
			paramName:  "id",
			paramValue: userID.String(),
			auth:       true,
			run:        (*UserHandler).CreateAvatarUploadURL,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().UploadURL(gomock.Any(), userID, "image/png").Return("", serviceErr)
			},
		},
		{
			name:       "confirm avatar",
			method:     http.MethodPost,
			target:     "/users/" + userID.String() + "/avatar/confirm",
			body:       `{"content_type":"image/png"}`,
			paramName:  "id",
			paramValue: userID.String(),
			auth:       true,
			run:        (*UserHandler).ConfirmAvatarUpload,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().ConfirmAvatarUpload(gomock.Any(), userID, "image/png").Return(serviceErr)
			},
		},
		{
			name:       "avatar download url",
			method:     http.MethodGet,
			target:     "/users/" + userID.String() + "/avatar/url",
			paramName:  "id",
			paramValue: userID.String(),
			run:        (*UserHandler).GetAvatarDownloadURL,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().DownloadAvatarURL(gomock.Any(), userID).Return("", serviceErr)
			},
		},
		{
			name:       "update role",
			method:     http.MethodPatch,
			target:     "/users/" + userID.String() + "/role",
			body:       `{"role":"parking_owner"}`,
			paramName:  "id",
			paramValue: userID.String(),
			auth:       true,
			run:        (*UserHandler).UpdateUserRole,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().UpdateRole(gomock.Any(), userID, string(entity.OwnerRole)).Return(serviceErr)
			},
		},
		{
			name:       "avatar file",
			method:     http.MethodGet,
			target:     "/users/" + userID.String() + "/avatar/file",
			paramName:  "id",
			paramValue: userID.String(),
			auth:       true,
			run:        (*UserHandler).GetAvatarFile,
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().DownloadAvatarFile(gomock.Any(), userID).Return(nil, "", serviceErr)
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockUserService(ctrl)
			testCase.setup(svc)
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			if testCase.auth {
				withUser(c, userID, string(entity.UserRoleRegular))
			}
			h := NewUserHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
			}
		})
	}
}
