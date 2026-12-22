package service_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/shared/auth"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	"github.com/estmaxime/parkly/services/user/internal/hasher"
	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
)

func registration() dto.Registration {
	return dto.Registration{
		Firstname: "Olena",
		Lastname:  "Kovalenko",
		Email:     "olena@example.com",
		Password:  "correct horse battery",
		Role:      "parking_owner",
		DeviceID:  deviceID,
	}
}

func TestRegister_IssuesTokensOtherServicesAccept(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.cacheMiss()

	var created *entity.User

	f.users.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(func(_ any, user *entity.User) error {
		created = user

		return nil
	})

	var session *entity.Session

	f.sessions.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(func(_ any, s *entity.Session) error {
		session = s

		return nil
	})

	result, err := f.svc.Register(t.Context(), registration())
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	if created.Role != entity.OwnerRole || created.Email != "olena@example.com" ||
		!hasher.CheckStr("correct horse battery", created.Password) {
		t.Fatalf("unexpected stored user %+v", created)
	}

	f.expectAccessToken(t, result.AccessToken, created.ID.UUID(), auth.RoleOwner)

	if result.UserID != created.ID.UUID() || result.Role != "parking_owner" {
		t.Fatalf("unexpected result %+v", result)
	}

	if session.UserID != created.ID.UUID() || session.DeviceID != deviceID {
		t.Fatalf("unexpected session %+v", session)
	}

	if result.RefreshToken == "" || session.TokenHash != sha256Hex(result.RefreshToken) {
		t.Fatalf("the session must store the refresh token's hash, not the token: %+v", session)
	}

	if d := time.Until(session.ExpiresAt); d < refreshTTL-time.Minute || d > refreshTTL {
		t.Fatalf("session expires in %v, want %v", d, refreshTTL)
	}
}

func TestRegister_DefaultsToDriver(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.cacheMiss()
	f.users.EXPECT().Create(gomock.Any(), gomock.Cond(func(u *entity.User) bool { return u.Role == entity.UserRoleRegular })).
		Return(nil)
	f.sessions.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

	in := registration()
	in.Role = ""

	result, err := f.svc.Register(t.Context(), in)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	f.expectAccessToken(t, result.AccessToken, result.UserID, auth.RoleUser)
}

func TestRegister_RejectsBeforeStoring(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(*dto.Registration){
		"admin role":         func(r *dto.Registration) { r.Role = "admin" },
		"unknown role":       func(r *dto.Registration) { r.Role = "superuser" },
		"invalid email":      func(r *dto.Registration) { r.Email = "Olena <olena@example.com>" },
		"short password":     func(r *dto.Registration) { r.Password = "short" },
		"common password":    func(r *dto.Registration) { r.Password = "password123" },
		"password > 72 byte": func(r *dto.Registration) { r.Password = strings.Repeat("я", 37) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			in := registration()
			change(&in)

			_, err := f.svc.Register(t.Context(), in)
			expectErr(t, err, errs.ErrorValidationFailed)
		})
	}
}

func TestRegister_TakenEmail(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.users.EXPECT().Create(gomock.Any(), gomock.Any()).Return(repoerrs.ErrEmailAlreadyExists)

	_, err := f.svc.Register(t.Context(), registration())
	expectErr(t, err, errs.ErrorEmailAlreadyExists)
}

func TestLogin(t *testing.T) {
	t.Parallel()

	t.Run("signs in with the right password", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		user := newUser(t, "correct horse battery", entity.UserRoleRegular)
		f.users.EXPECT().GetByEmail(gomock.Any(), user.Email).Return(user, nil)
		f.sessions.EXPECT().Create(gomock.Any(), gomock.Cond(func(s *entity.Session) bool {
			return s.UserID == user.ID.UUID() && s.DeviceID == deviceID
		})).Return(nil)

		result, err := f.svc.Login(t.Context(), user.Email, "correct horse battery", deviceID)
		if err != nil {
			t.Fatalf("Login: %v", err)
		}

		f.expectAccessToken(t, result.AccessToken, user.ID.UUID(), auth.RoleUser)
	})

	t.Run("wrong password and unknown email answer alike", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		user := newUser(t, "correct horse battery", entity.UserRoleRegular)
		f.users.EXPECT().GetByEmail(gomock.Any(), user.Email).Return(user, nil)
		f.users.EXPECT().GetByEmail(gomock.Any(), "nobody@example.com").Return(nil, repoerrs.ErrUserNotFound)

		_, wrongPassword := f.svc.Login(t.Context(), user.Email, "wrong password", deviceID)
		expectErr(t, wrongPassword, errs.ErrorWrongPassword)

		_, unknownEmail := f.svc.Login(t.Context(), "nobody@example.com", "whatever", deviceID)
		expectErr(t, unknownEmail, errs.ErrorWrongPassword)

		if appMessage(t, wrongPassword) != appMessage(t, unknownEmail) {
			t.Fatalf("the messages tell which emails have accounts: %q vs %q",
				appMessage(t, wrongPassword), appMessage(t, unknownEmail))
		}
	})

	t.Run("account without a password signs in with Google", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)

		user, err := entity.NewOAuthUser("Olena", "Kovalenko", "olena@example.com", entity.UserRoleRegular)
		if err != nil {
			t.Fatalf("NewOAuthUser: %v", err)
		}

		f.users.EXPECT().GetByEmail(gomock.Any(), user.Email).Return(user, nil)

		_, err = f.svc.Login(t.Context(), user.Email, "", deviceID)
		expectErr(t, err, errs.ErrorWrongPassword)

		if !strings.Contains(appMessage(t, err), "Google") {
			t.Fatalf("unexpected message %q", appMessage(t, err))
		}
	})
}

func TestRefreshTokens(t *testing.T) {
	t.Parallel()

	t.Run("rotates the session", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.cacheMiss()

		user := newUser(t, "correct horse battery", entity.OwnerRole)
		old := entity.NewSession(user.ID.UUID(), deviceID, sha256Hex("old-token"), time.Now().Add(time.Hour))

		f.sessions.EXPECT().FindActive(gomock.Any(), sha256Hex("old-token"), deviceID).Return(old, nil)
		f.users.EXPECT().GetByID(gomock.Any(), user.ID.UUID()).Return(user, nil)

		var next *entity.Session

		f.sessions.EXPECT().Rotate(gomock.Any(), old.ID, gomock.Any()).DoAndReturn(func(_, _ any, s *entity.Session) error {
			next = s

			return nil
		})

		result, err := f.svc.RefreshTokens(t.Context(), "old-token", deviceID)
		if err != nil {
			t.Fatalf("RefreshTokens: %v", err)
		}

		f.expectAccessToken(t, result.AccessToken, user.ID.UUID(), auth.RoleOwner)

		if result.RefreshToken == "old-token" || next.TokenHash != sha256Hex(result.RefreshToken) || next.DeviceID != deviceID {
			t.Fatalf("the new session must hold the new refresh token: %+v", next)
		}
	})

	t.Run("unknown token", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.sessions.EXPECT().FindActive(gomock.Any(), gomock.Any(), deviceID).Return(nil, repoerrs.ErrSessionNotFound)

		_, err := f.svc.RefreshTokens(t.Context(), "nope", deviceID)
		expectErr(t, err, errs.ErrorInvalidRefreshToken)
	})

	t.Run("token used twice at once", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.cacheMiss()

		user := newUser(t, "correct horse battery", entity.UserRoleRegular)
		old := entity.NewSession(user.ID.UUID(), deviceID, sha256Hex("old-token"), time.Now().Add(time.Hour))

		f.sessions.EXPECT().FindActive(gomock.Any(), gomock.Any(), gomock.Any()).Return(old, nil)
		f.users.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(user, nil)
		f.sessions.EXPECT().Rotate(gomock.Any(), old.ID, gomock.Any()).Return(repoerrs.ErrSessionNotFound)

		_, err := f.svc.RefreshTokens(t.Context(), "old-token", deviceID)
		expectErr(t, err, errs.ErrorInvalidRefreshToken)
	})

	t.Run("deleted user", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.cacheMiss()

		old := entity.NewSession(uuid.New(), deviceID, sha256Hex("old-token"), time.Now().Add(time.Hour))
		f.sessions.EXPECT().FindActive(gomock.Any(), gomock.Any(), gomock.Any()).Return(old, nil)
		f.users.EXPECT().GetByID(gomock.Any(), old.UserID).Return(nil, repoerrs.ErrUserNotFound)

		_, err := f.svc.RefreshTokens(t.Context(), "old-token", deviceID)
		expectErr(t, err, errs.ErrorInvalidRefreshToken)
	})
}

func TestLogout(t *testing.T) {
	t.Parallel()

	t.Run("revokes the session", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		session := entity.NewSession(uuid.New(), deviceID, sha256Hex("token"), time.Now().Add(time.Hour))
		f.sessions.EXPECT().FindActive(gomock.Any(), sha256Hex("token"), deviceID).Return(session, nil)
		f.sessions.EXPECT().Revoke(gomock.Any(), session.ID).Return(nil)

		if err := f.svc.Logout(t.Context(), "token", deviceID); err != nil {
			t.Fatalf("Logout: %v", err)
		}
	})

	t.Run("unknown token", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.sessions.EXPECT().FindActive(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrSessionNotFound)

		expectErr(t, f.svc.Logout(t.Context(), "token", deviceID), errs.ErrorInvalidRefreshToken)
	})
}

func googleIdentity() *dto.GoogleIdentity {
	return &dto.GoogleIdentity{
		Subject: "google-sub", Email: "olena@example.com", EmailVerified: true, GivenName: "Olena", FamilyName: "Kovalenko",
	}
}

func TestLoginWithGoogle(t *testing.T) {
	t.Parallel()

	t.Run("linked account", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.cacheMiss()

		user := newUser(t, "correct horse battery", entity.UserRoleRegular)

		f.google.EXPECT().Verify(gomock.Any(), "id-token").Return(googleIdentity(), nil)
		f.oauth.EXPECT().FindUserID(gomock.Any(), "google", "google-sub").Return(user.ID.UUID(), nil)
		f.users.EXPECT().GetByID(gomock.Any(), user.ID.UUID()).Return(user, nil)
		f.sessions.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

		result, err := f.svc.LoginWithGoogle(t.Context(), "id-token", deviceID)
		if err != nil {
			t.Fatalf("LoginWithGoogle: %v", err)
		}

		f.expectAccessToken(t, result.AccessToken, user.ID.UUID(), auth.RoleUser)
	})

	t.Run("links the account with the same email", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		user := newUser(t, "correct horse battery", entity.OwnerRole)

		f.google.EXPECT().Verify(gomock.Any(), gomock.Any()).Return(googleIdentity(), nil)
		f.oauth.EXPECT().FindUserID(gomock.Any(), gomock.Any(), gomock.Any()).Return(uuid.Nil, repoerrs.ErrOAuthLinkNotFound)
		f.users.EXPECT().GetByEmail(gomock.Any(), "olena@example.com").Return(user, nil)
		f.oauth.EXPECT().Link(gomock.Any(), user.ID.UUID(), "google", "google-sub").Return(nil)
		f.sessions.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

		result, err := f.svc.LoginWithGoogle(t.Context(), "id-token", deviceID)
		if err != nil || result.UserID != user.ID.UUID() {
			t.Fatalf("LoginWithGoogle: %+v, %v", result, err)
		}
	})

	t.Run("creates an account without a password", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.google.EXPECT().Verify(gomock.Any(), gomock.Any()).Return(googleIdentity(), nil)
		f.oauth.EXPECT().FindUserID(gomock.Any(), gomock.Any(), gomock.Any()).Return(uuid.Nil, repoerrs.ErrOAuthLinkNotFound)
		f.users.EXPECT().GetByEmail(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrUserNotFound)
		f.users.EXPECT().Create(gomock.Any(), gomock.Cond(func(u *entity.User) bool {
			return u.Password == "" && u.Role == entity.UserRoleRegular && u.Firstname == "Olena"
		})).Return(nil)
		f.oauth.EXPECT().Link(gomock.Any(), gomock.Any(), "google", "google-sub").Return(nil)
		f.sessions.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

		if _, err := f.svc.LoginWithGoogle(t.Context(), "id-token", deviceID); err != nil {
			t.Fatalf("LoginWithGoogle: %v", err)
		}
	})

	t.Run("rejected token", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.google.EXPECT().Verify(gomock.Any(), gomock.Any()).Return(nil, errors.New("token expired"))

		_, err := f.svc.LoginWithGoogle(t.Context(), "id-token", deviceID)
		expectErr(t, err, errs.ErrorUnauthenticated)
	})

	t.Run("unverified email", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		identity := googleIdentity()
		identity.EmailVerified = false
		f.google.EXPECT().Verify(gomock.Any(), gomock.Any()).Return(identity, nil)

		_, err := f.svc.LoginWithGoogle(t.Context(), "id-token", deviceID)
		expectErr(t, err, errs.ErrorValidationFailed)
	})
}

func TestEnsureAdmin(t *testing.T) {
	t.Parallel()

	t.Run("creates the admin", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.users.EXPECT().GetByEmail(gomock.Any(), "admin@parkly.test").Return(nil, repoerrs.ErrUserNotFound)
		f.users.EXPECT().Create(gomock.Any(), gomock.Cond(func(u *entity.User) bool {
			return u.Role == entity.AdminRole && hasher.CheckStr("admin password 1", u.Password)
		})).Return(nil)

		if err := f.svc.EnsureAdmin(t.Context(), "admin@parkly.test", "admin password 1"); err != nil {
			t.Fatalf("EnsureAdmin: %v", err)
		}
	})

	t.Run("keeps an existing account", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.users.EXPECT().GetByEmail(gomock.Any(), gomock.Any()).Return(newUser(t, "x", entity.AdminRole), nil)

		if err := f.svc.EnsureAdmin(t.Context(), "admin@parkly.test", "admin password 1"); err != nil {
			t.Fatalf("EnsureAdmin: %v", err)
		}
	})

	t.Run("another replica created it first", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.users.EXPECT().GetByEmail(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrUserNotFound)
		f.users.EXPECT().Create(gomock.Any(), gomock.Any()).Return(repoerrs.ErrEmailAlreadyExists)

		if err := f.svc.EnsureAdmin(t.Context(), "admin@parkly.test", "admin password 1"); err != nil {
			t.Fatalf("EnsureAdmin: %v", err)
		}
	})
}
