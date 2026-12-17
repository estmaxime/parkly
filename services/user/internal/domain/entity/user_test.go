package entity_test

import (
	"errors"
	"testing"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	"github.com/estmaxime/parkly/services/user/internal/domain/errs"
)

func TestUser_NewUserValidation(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name      string
		firstname string
		lastname  string
		password  string
		email     string
		wantErr   error
	}{
		{name: "valid", firstname: "Ada", lastname: "Lovelace", password: "hash", email: "ada@parkly.test"},
		{name: "empty first name", lastname: "Lovelace", password: "hash", email: "ada@parkly.test", wantErr: errs.ErrEmptyFirstName},
		{name: "empty last name", firstname: "Ada", password: "hash", email: "ada@parkly.test", wantErr: errs.ErrEmptyLastName},
		{name: "empty email", firstname: "Ada", lastname: "Lovelace", password: "hash", wantErr: errs.ErrEmptyEmail},
		{name: "empty password", firstname: "Ada", lastname: "Lovelace", email: "ada@parkly.test", wantErr: errs.ErrEmptyPasswordHash},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			user, err := entity.NewUser(testCase.firstname, testCase.lastname, testCase.password, testCase.email, entity.UserRoleRegular)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if testCase.wantErr == nil && user.Role != entity.UserRoleRegular {
				t.Fatalf("expected regular role, got %s", user.Role)
			}
		})
	}
}

func TestUser_NewOAuthUserValidation(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name      string
		firstname string
		lastname  string
		email     string
		wantErr   error
	}{
		{name: "valid", firstname: "Ada", lastname: "Lovelace", email: "ada@parkly.test"},
		{name: "empty first name", lastname: "Lovelace", email: "ada@parkly.test", wantErr: errs.ErrEmptyFirstName},
		{name: "empty last name", firstname: "Ada", email: "ada@parkly.test", wantErr: errs.ErrEmptyLastName},
		{name: "empty email", firstname: "Ada", lastname: "Lovelace", wantErr: errs.ErrEmptyEmail},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			user, err := entity.NewOAuthUser(testCase.firstname, testCase.lastname, testCase.email, entity.OwnerRole)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if testCase.wantErr == nil && user.Password != "" {
				t.Fatalf("expected oauth user without password")
			}
		})
	}
}

func TestUser_UpdateMethods(t *testing.T) {
	t.Parallel()
	user, err := entity.NewUser("Ada", "Lovelace", "hash", "ada@parkly.test", entity.UserRoleRegular)
	if err != nil {
		t.Fatalf("NewUser returned error: %v", err)
	}

	if err = user.UpdateFirstname("Grace"); err != nil || user.Firstname != "Grace" {
		t.Fatalf("expected first name update, err=%v user=%+v", err, user)
	}
	if err = user.UpdateFirstname(""); !errors.Is(err, errs.ErrEmptyFirstName) {
		t.Fatalf("expected empty first name error, got %v", err)
	}

	user.Firstname = "Grace"
	if err = user.UpdateLastname("Hopper"); err != nil || user.Lastname != "Hopper" {
		t.Fatalf("expected last name update, err=%v user=%+v", err, user)
	}
	if err = user.UpdateLastname(""); !errors.Is(err, errs.ErrEmptyLastName) {
		t.Fatalf("expected empty last name error, got %v", err)
	}

	user.Lastname = "Hopper"
	if err = user.UpdateEmail("grace@parkly.test"); err != nil || user.Email != "grace@parkly.test" {
		t.Fatalf("expected email update, err=%v user=%+v", err, user)
	}
	if err = user.UpdateEmail(""); !errors.Is(err, errs.ErrEmptyEmail) {
		t.Fatalf("expected empty email error, got %v", err)
	}

	user.Email = "grace@parkly.test"
	if err = user.UpdatePassword("new-hash"); err != nil || user.Password != "new-hash" {
		t.Fatalf("expected password update, err=%v user=%+v", err, user)
	}
	if err = user.UpdatePassword(""); !errors.Is(err, errs.ErrEmptyPasswordHash) {
		t.Fatalf("expected empty password error, got %v", err)
	}
}

func TestUser_Avatar(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name        string
		storageKey  string
		contentType string
		wantErr     error
	}{
		{name: "valid", storageKey: "users/1/avatar.png", contentType: "image/png"},
		{name: "empty content type", storageKey: "users/1/avatar.png", wantErr: errs.ErrInvalidContentType},
		{name: "unsupported content type", storageKey: "users/1/avatar.pdf", contentType: "application/pdf", wantErr: errs.ErrUnsupportedContentType},
		{name: "empty storage key", contentType: "image/png", wantErr: errs.ErrInvalidStorageKey},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			user, err := entity.NewUser("Ada", "Lovelace", "hash", "ada@parkly.test", entity.UserRoleRegular)
			if err != nil {
				t.Fatalf("NewUser returned error: %v", err)
			}

			err = user.UpdateAvatar(testCase.storageKey, testCase.contentType)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if testCase.wantErr != nil {
				if user.AvatarStorageKey != nil || user.AvatarContentType != nil {
					t.Fatalf("expected no avatar after failed update, got %+v", user)
				}
				return
			}
			if user.AvatarStorageKey == nil || *user.AvatarStorageKey != testCase.storageKey ||
				user.AvatarContentType == nil || *user.AvatarContentType != testCase.contentType {
				t.Fatalf("expected avatar to be set, got %+v", user)
			}

			user.RemoveAvatar()
			if user.AvatarStorageKey != nil || user.AvatarContentType != nil {
				t.Fatalf("expected avatar to be removed, got %+v", user)
			}
		})
	}
}
