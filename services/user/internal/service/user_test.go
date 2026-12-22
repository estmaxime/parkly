package service_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
)

func ptr(s string) *string { return &s }

func TestGetUser(t *testing.T) {
	t.Parallel()

	t.Run("served from the cache", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		user := newUser(t, "x", entity.UserRoleRegular)
		f.cache.EXPECT().GetByID(gomock.Any(), user.ID.UUID()).Return(user, nil)

		got, err := f.svc.GetUser(t.Context(), user.ID.UUID())
		if err != nil || got.Email != user.Email || got.HasAvatar {
			t.Fatalf("GetUser: %+v, %v", got, err)
		}
	})

	t.Run("a broken cache falls back to the database", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		user := newUser(t, "x", entity.UserRoleRegular)

		f.cache.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(nil, errors.New("redis down"))
		f.users.EXPECT().GetByID(gomock.Any(), user.ID.UUID()).Return(user, nil)
		f.cache.EXPECT().SetUser(gomock.Any(), user).Return(errors.New("redis down"))

		if _, err := f.svc.GetUser(t.Context(), user.ID.UUID()); err != nil {
			t.Fatalf("GetUser: %v", err)
		}
	})

	t.Run("unknown user", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.cacheMiss()
		f.users.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrUserNotFound)

		_, err := f.svc.GetUser(t.Context(), uuid.New())
		expectErr(t, err, errs.ErrorUserNotFound)
	})
}

func TestUpdateName(t *testing.T) {
	t.Parallel()

	t.Run("changes only the names sent", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		user := newUser(t, "x", entity.UserRoleRegular)
		user.Firstname = "Jane"
		id := user.ID.UUID()

		f.users.EXPECT().UpdateName(gomock.Any(), id, gomock.Cond(func(s *string) bool { return s != nil && *s == "Jane" }),
			gomock.Nil()).Return(user, nil)
		f.cache.EXPECT().DeleteUser(gomock.Any(), id).Return(nil)

		got, err := f.svc.UpdateName(t.Context(), id, dto.NameUpdate{Firstname: ptr("Jane"), Lastname: nil})
		if err != nil || got.Firstname != "Jane" || got.Lastname != "Kovalenko" {
			t.Fatalf("UpdateName: %+v, %v", got, err)
		}
	})

	for name, update := range map[string]dto.NameUpdate{
		"nothing to change": {Firstname: nil, Lastname: nil},
		"blank name":        {Firstname: ptr("Jane"), Lastname: ptr("   ")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)

			_, err := f.svc.UpdateName(t.Context(), uuid.New(), update)
			expectErr(t, err, errs.ErrorValidationFailed)
		})
	}

	t.Run("deleted user", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.users.EXPECT().UpdateName(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrUserNotFound)

		_, err := f.svc.UpdateName(t.Context(), uuid.New(), dto.NameUpdate{Firstname: nil, Lastname: ptr("Roe")})
		expectErr(t, err, errs.ErrorUserNotFound)
	})
}

func TestUpdateRole(t *testing.T) {
	t.Parallel()

	t.Run("switches to owner", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		id := uuid.New()
		f.users.EXPECT().UpdateRole(gomock.Any(), id, entity.OwnerRole).Return(nil)
		f.cache.EXPECT().DeleteUser(gomock.Any(), id).Return(nil)

		if err := f.svc.UpdateRole(t.Context(), id, "parking_owner"); err != nil {
			t.Fatalf("UpdateRole: %v", err)
		}
	})

	t.Run("admin is not self-assignable", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectErr(t, f.svc.UpdateRole(t.Context(), uuid.New(), "admin"), errs.ErrorValidationFailed)
	})
}

func TestDeleteUser(t *testing.T) {
	t.Parallel()

	for name, byAdmin := range map[string]bool{"by the user": false, "by an admin": true} {
		t.Run("deletes and publishes in one transaction, "+name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			user := newUser(t, "x", entity.OwnerRole)
			id := user.ID.UUID()

			gomock.InOrder(
				f.users.EXPECT().GetByID(inTx(), id).Return(user, nil),
				f.users.EXPECT().Delete(inTx(), id).Return(nil),
				f.events.EXPECT().UserDeleted(inTx(), dto.UserDeleted{
					UserID: id, Email: "olena@example.com", Firstname: "Olena", ByAdmin: byAdmin,
				}).Return(nil),
				f.cache.EXPECT().DeleteUser(gomock.Any(), id).Return(nil),
			)

			if err := f.svc.DeleteUser(t.Context(), id, byAdmin); err != nil {
				t.Errorf("DeleteUser() = %v", err)
			}
		})
	}

	t.Run("unknown user", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.users.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrUserNotFound)

		expectErr(t, f.svc.DeleteUser(t.Context(), uuid.New(), false), errs.ErrorUserNotFound)
	})

	t.Run("fails when the event can't be saved", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		user := newUser(t, "x", entity.UserRoleRegular)
		f.users.EXPECT().GetByID(gomock.Any(), user.ID.UUID()).Return(user, nil)
		f.users.EXPECT().Delete(gomock.Any(), user.ID.UUID()).Return(nil)
		f.events.EXPECT().UserDeleted(gomock.Any(), gomock.Any()).Return(errors.New("outbox"))

		expectErr(t, f.svc.DeleteUser(t.Context(), user.ID.UUID(), false), errs.ErrorInternal)
	})
}

func TestListAndCountUsers(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	filter := dto.UserFilter{Search: ptr("olena"), Role: nil}
	f.lister.EXPECT().List(gomock.Any(), filter, uint64(20), uint64(40)).
		Return([]*entity.User{newUser(t, "x", entity.UserRoleRegular)}, nil)
	f.lister.EXPECT().Count(gomock.Any()).Return(int64(7), nil)

	users, err := f.svc.ListUsers(t.Context(), filter, 20, 40)
	if err != nil || len(users) != 1 || users[0].Email != "olena@example.com" {
		t.Fatalf("ListUsers: %+v, %v", users, err)
	}

	if count, err := f.svc.CountUsers(t.Context()); err != nil || count != 7 {
		t.Fatalf("CountUsers: %d, %v", count, err)
	}
}

func TestAvatars(t *testing.T) {
	t.Parallel()

	t.Run("upload stores a new key and drops the cached user", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		id := uuid.New()
		prefix := "users/" + id.String() + "/avatars/"

		var key string

		f.avatars.EXPECT().UploadFile(gomock.Any(), gomock.Any(), "image/webp", gomock.Any()).
			DoAndReturn(func(_, _ any, _, k string) error {
				key = k

				return nil
			})
		f.users.EXPECT().SetAvatar(gomock.Any(), id, gomock.Any(), "image/webp").
			DoAndReturn(func(_, _ any, k, _ string) error {
				if k != key {
					t.Errorf("stored key %q, uploaded %q", k, key)
				}

				return nil
			})
		f.cache.EXPECT().DeleteUser(gomock.Any(), id).Return(nil)

		if err := f.svc.UploadAvatar(t.Context(), id, "image/webp", bytes.NewReader([]byte("img"))); err != nil {
			t.Fatalf("UploadAvatar: %v", err)
		}

		if !strings.HasPrefix(key, prefix) || !strings.HasSuffix(key, ".webp") {
			t.Fatalf("unexpected key %q", key)
		}
	})

	t.Run("confirm needs the upload to exist", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		id := uuid.New()
		key := "users/" + id.String() + "/avatar.png"
		f.reader.EXPECT().Exists(gomock.Any(), key).Return(false, nil)

		expectErr(t, f.svc.ConfirmAvatarUpload(t.Context(), id, "image/png"), errs.ErrorAvatarNotFound)
	})

	t.Run("confirm stores the pre-signed key", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		id := uuid.New()
		key := "users/" + id.String() + "/avatar.png"

		f.avatars.EXPECT().CreateUploadLink(gomock.Any(), "image/png", key).Return("https://storage/put", nil)
		f.reader.EXPECT().Exists(gomock.Any(), key).Return(true, nil)
		f.users.EXPECT().SetAvatar(gomock.Any(), id, key, "image/png").Return(nil)
		f.cache.EXPECT().DeleteUser(gomock.Any(), id).Return(nil)

		if url, err := f.svc.AvatarUploadURL(t.Context(), id, "image/png"); err != nil || url != "https://storage/put" {
			t.Fatalf("AvatarUploadURL: %q, %v", url, err)
		}

		if err := f.svc.ConfirmAvatarUpload(t.Context(), id, "image/png"); err != nil {
			t.Fatalf("ConfirmAvatarUpload: %v", err)
		}
	})

	t.Run("unsupported type", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)

		_, err := f.svc.AvatarUploadURL(t.Context(), uuid.New(), "image/svg+xml")
		expectErr(t, err, errs.ErrorValidationFailed)
	})

	t.Run("download URL needs an avatar", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.cacheMiss()

		user := newUser(t, "x", entity.UserRoleRegular)
		f.users.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(user, nil)

		_, err := f.svc.AvatarDownloadURL(t.Context(), user.ID.UUID())
		expectErr(t, err, errs.ErrorAvatarNotFound)
	})

	t.Run("download URL of the stored key", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.cacheMiss()

		user := newUser(t, "x", entity.UserRoleRegular)
		if err := user.UpdateAvatar("users/x/avatar.png", "image/png"); err != nil {
			t.Fatalf("UpdateAvatar: %v", err)
		}

		f.users.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(user, nil)
		f.avatars.EXPECT().CreateDownloadLink(gomock.Any(), "users/x/avatar.png").Return("https://storage/get", nil)

		if url, err := f.svc.AvatarDownloadURL(t.Context(), user.ID.UUID()); err != nil || url != "https://storage/get" {
			t.Fatalf("AvatarDownloadURL: %q, %v", url, err)
		}
	})
}
