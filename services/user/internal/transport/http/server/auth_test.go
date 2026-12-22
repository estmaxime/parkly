package server_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
)

func authResult(role string) *dto.AuthResult {
	return &dto.AuthResult{AccessToken: "access", RefreshToken: "refresh", UserID: uuid.New(), Role: role}
}

func expectTokens(t *testing.T, got oapi.AuthTokens, want *dto.AuthResult) {
	t.Helper()

	if got.AccessToken != want.AccessToken || got.RefreshToken != want.RefreshToken ||
		got.UserId != want.UserID || string(got.Role) != want.Role {
		t.Fatalf("tokens: got %+v, want %+v", got, want)
	}
}

func TestRegister(t *testing.T) {
	t.Parallel()

	const body = `{"firstname":"Olena","lastname":"Kovalenko","email":"olena@example.com",` +
		`"password":"correct horse battery","role":"parking_owner","device_id":"` + deviceID + `"}`

	t.Run("creates the account and signs it in", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		result := authResult("parking_owner")
		f.auth.EXPECT().Register(gomock.Any(), dto.Registration{
			Firstname: "Olena", Lastname: "Kovalenko", Email: "olena@example.com",
			Password: "correct horse battery", Role: "parking_owner", DeviceID: deviceID,
		}).Return(result, nil)

		got := expectJSON[oapi.AuthTokens](t, f.do(t, http.MethodPost, "/v1/auth/register", "", body), http.StatusCreated)
		expectTokens(t, got, result)
	})

	t.Run("role defaults to normal_user", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.auth.EXPECT().Register(gomock.Any(), gomock.Cond(func(in dto.Registration) bool { return in.Role == "normal_user" })).
			Return(authResult("normal_user"), nil)

		rec := f.do(t, http.MethodPost, "/v1/auth/register", "",
			`{"firstname":"Olena","lastname":"Kovalenko","email":"olena@example.com",`+
				`"password":"correct horse battery","device_id":"`+deviceID+`"}`)
		expectStatus(t, rec, http.StatusCreated)
	})

	for name, bad := range map[string]string{
		"password too short": `{"firstname":"Olena","lastname":"Kovalenko","email":"olena@example.com",` +
			`"password":"short","device_id":"` + deviceID + `"}`,
		"name too short": `{"firstname":"O","lastname":"Kovalenko","email":"olena@example.com",` +
			`"password":"correct horse battery","device_id":"` + deviceID + `"}`,
		"not an email": `{"firstname":"Olena","lastname":"Kovalenko","email":"olena",` +
			`"password":"correct horse battery","device_id":"` + deviceID + `"}`,
		"admin role": `{"firstname":"Olena","lastname":"Kovalenko","email":"olena@example.com",` +
			`"password":"correct horse battery","role":"admin","device_id":"` + deviceID + `"}`,
		"no device": `{"firstname":"Olena","lastname":"Kovalenko","email":"olena@example.com",` +
			`"password":"correct horse battery"}`,
	} {
		t.Run(name+" is rejected before the service", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.do(t, http.MethodPost, "/v1/auth/register", "", bad), http.StatusBadRequest)
		})
	}

	t.Run("taken email is 409", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.auth.EXPECT().Register(gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrEmailAlreadyExists("An account with this email already exists.", errors.New("dup")))

		expectDetail(t, f.do(t, http.MethodPost, "/v1/auth/register", "", body), http.StatusConflict,
			"An account with this email already exists.")
	})

	t.Run("password the service rejects is 400", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.auth.EXPECT().Register(gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrValidationFailed("The password is too common.", errors.New("common")))

		expectDetail(t, f.do(t, http.MethodPost, "/v1/auth/register", "", body), http.StatusBadRequest,
			"The password is too common.")
	})
}

func TestLogin(t *testing.T) {
	t.Parallel()

	const body = `{"email":"olena@example.com","password":"correct horse battery","device_id":"` + deviceID + `"}`

	t.Run("signs in", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		result := authResult("normal_user")
		f.auth.EXPECT().Login(gomock.Any(), "olena@example.com", "correct horse battery", deviceID).Return(result, nil)

		got := expectJSON[oapi.AuthTokens](t, f.do(t, http.MethodPost, "/v1/auth/login", "", body), http.StatusOK)
		expectTokens(t, got, result)
	})

	t.Run("wrong password is 401", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.auth.EXPECT().Login(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrWrongPassword("The email or password is wrong."))

		expectDetail(t, f.do(t, http.MethodPost, "/v1/auth/login", "", body), http.StatusUnauthorized,
			"The email or password is wrong.")
	})

	t.Run("missing device is rejected before the service", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodPost, "/v1/auth/login", "",
			`{"email":"olena@example.com","password":"x"}`), http.StatusBadRequest)
	})
}

func TestLoginWithGoogle(t *testing.T) {
	t.Parallel()

	const body = `{"id_token":"google-id-token","device_id":"` + deviceID + `"}`

	t.Run("signs in", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		result := authResult("normal_user")
		f.auth.EXPECT().LoginWithGoogle(gomock.Any(), "google-id-token", deviceID).Return(result, nil)

		got := expectJSON[oapi.AuthTokens](t, f.do(t, http.MethodPost, "/v1/auth/google", "", body), http.StatusOK)
		expectTokens(t, got, result)
	})

	t.Run("token Google rejects is 401", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.auth.EXPECT().LoginWithGoogle(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrUnauthenticated("Google rejected the ID token.", errors.New("expired")))

		expectProblem(t, f.do(t, http.MethodPost, "/v1/auth/google", "", body), http.StatusUnauthorized)
	})
}

func TestRefreshTokens(t *testing.T) {
	t.Parallel()

	const body = `{"refresh_token":"refresh","device_id":"` + deviceID + `"}`

	t.Run("rotates the token pair", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		result := authResult("parking_owner")
		f.auth.EXPECT().RefreshTokens(gomock.Any(), "refresh", deviceID).Return(result, nil)

		got := expectJSON[oapi.AuthTokens](t, f.do(t, http.MethodPost, "/v1/auth/refresh", "", body), http.StatusOK)
		expectTokens(t, got, result)
	})

	t.Run("unknown token is 401", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.auth.EXPECT().RefreshTokens(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrInvalidRefreshToken(errors.New("not found")))

		expectProblem(t, f.do(t, http.MethodPost, "/v1/auth/refresh", "", body), http.StatusUnauthorized)
	})
}

func TestLogout(t *testing.T) {
	t.Parallel()

	const body = `{"refresh_token":"refresh","device_id":"` + deviceID + `"}`

	t.Run("revokes the session", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.auth.EXPECT().Logout(gomock.Any(), "refresh", deviceID).Return(nil)

		expectStatus(t, f.do(t, http.MethodPost, "/v1/auth/logout", "", body), http.StatusNoContent)
	})

	t.Run("unknown token is 401", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.auth.EXPECT().Logout(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(errs.ErrInvalidRefreshToken(errors.New("not found")))

		expectProblem(t, f.do(t, http.MethodPost, "/v1/auth/logout", "", body), http.StatusUnauthorized)
	})
}
