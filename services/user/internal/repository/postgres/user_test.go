package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v3"

	sharedpg "github.com/estmaxime/parkly/services/shared/storage/postgres"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/repository/postgres"
	appdto "github.com/estmaxime/parkly/services/user/internal/service/dto"
)

func newMockDB(t *testing.T) (*sharedpg.DB, pgxmock.PgxPoolIface) {
	t.Helper()

	mock, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}

	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unfulfilled expectations: %v", err)
		}

		mock.Close()
	})

	db := &sharedpg.DB{
		Pool:    mock,
		Builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}

	return db, mock
}

// anyArgs returns n AnyArg() matchers, for queries whose argument values don't matter to the test.
func anyArgs(n int) []any {
	args := make([]any, n)
	for i := range args {
		args[i] = pgxmock.AnyArg()
	}

	return args
}

func userRows(users ...*entity.User) *pgxmock.Rows {
	rows := pgxmock.NewRows([]string{
		"id", "email", "password", "first_name", "last_name",
		"avatar_storage_key", "avatar_content_type", "role", "created_at", "updated_at",
	})

	for _, u := range users {
		var password *string
		if u.Password != "" {
			password = &u.Password
		}

		rows.AddRow(u.ID.UUID(), u.Email, password, u.Firstname, u.Lastname,
			u.AvatarStorageKey, u.AvatarContentType, u.Role.String(), u.CreatedAt, u.UpdatedAt)
	}

	return rows
}

func newTestUser() *entity.User {
	now := time.Now().Truncate(time.Millisecond)

	return &entity.User{
		ID:        entity.NewUserID(),
		Email:     "test@example.com",
		Password:  "hashed_password",
		Firstname: "John",
		Lastname:  "Doe",
		Role:      entity.UserRoleRegular,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestUserRepository_Create(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		dbErr   error
		wantErr error
	}{
		{name: "inserts the user"},
		{name: "taken email", dbErr: &pgconn.PgError{Code: pgerrcode.UniqueViolation}, wantErr: repoerrs.ErrEmailAlreadyExists},
		{name: "check violation", dbErr: &pgconn.PgError{Code: pgerrcode.CheckViolation}, wantErr: repoerrs.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db, mock := newMockDB(t)
			exec := mock.ExpectExec("INSERT INTO users").WithArgs(anyArgs(10)...)

			if tt.dbErr != nil {
				exec.WillReturnError(tt.dbErr)
			} else {
				exec.WillReturnResult(pgxmock.NewResult("INSERT", 1))
			}

			err := postgres.NewUserRepository(db).Create(t.Context(), newTestUser())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create: got %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestUserRepository_GetByID(t *testing.T) {
	t.Parallel()

	t.Run("found", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		user := newTestUser()
		key, contentType := "users/x/avatar.png", "image/png"
		user.AvatarStorageKey, user.AvatarContentType = &key, &contentType

		mock.ExpectQuery(`SELECT .* FROM users WHERE id = \$1 AND deleted_at IS NULL`).
			WithArgs(user.ID.String()).
			WillReturnRows(userRows(user))

		got, err := postgres.NewUserRepository(db).GetByID(t.Context(), user.ID.UUID())
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}

		if got.Email != user.Email || got.Password != user.Password || *got.AvatarStorageKey != key {
			t.Fatalf("unexpected user %+v", got)
		}
	})

	t.Run("missing", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectQuery("SELECT .* FROM users").WithArgs(anyArgs(1)...).WillReturnError(pgx.ErrNoRows)

		if _, err := postgres.NewUserRepository(db).GetByID(t.Context(), uuid.New()); !errors.Is(err, repoerrs.ErrUserNotFound) {
			t.Fatalf("expected ErrUserNotFound, got %v", err)
		}
	})
}

func TestUserRepository_UpdateName(t *testing.T) {
	t.Parallel()

	t.Run("keeps the name that isn't sent", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		user := newTestUser()
		firstname := "Jane"
		user.Firstname = firstname

		mock.ExpectQuery(`UPDATE users SET first_name = COALESCE\(\$1::text, first_name\), `+
			`last_name = COALESCE\(\$2::text, last_name\) WHERE \(id = \$3 AND deleted_at IS NULL\) RETURNING`).
			WithArgs(&firstname, (*string)(nil), user.ID.String()).
			WillReturnRows(userRows(user))

		got, err := postgres.NewUserRepository(db).UpdateName(t.Context(), user.ID.UUID(), &firstname, nil)
		if err != nil || got.Firstname != "Jane" || got.Lastname != "Doe" {
			t.Fatalf("UpdateName: %+v, %v", got, err)
		}
	})

	t.Run("missing user", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectQuery("UPDATE users").WithArgs(anyArgs(3)...).WillReturnError(pgx.ErrNoRows)

		lastname := "Roe"

		_, err := postgres.NewUserRepository(db).UpdateName(t.Context(), uuid.New(), nil, &lastname)
		if !errors.Is(err, repoerrs.ErrUserNotFound) {
			t.Fatalf("expected ErrUserNotFound, got %v", err)
		}
	})
}

func TestUserRepository_UpdateRoleAndAvatar(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	repo := postgres.NewUserRepository(db)
	id := uuid.New()

	mock.ExpectExec(`UPDATE users SET role = \$1 WHERE \(id = \$2 AND deleted_at IS NULL\)`).
		WithArgs("parking_owner", id.String()).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectExec(`UPDATE users SET avatar_content_type = \$1, avatar_storage_key = \$2 WHERE`).
		WithArgs("image/png", "users/x/avatar.png", id.String()).
		WillReturnResult(pgxmock.NewResult("UPDATE", 0))

	if err := repo.UpdateRole(t.Context(), id, entity.OwnerRole); err != nil {
		t.Fatalf("UpdateRole: %v", err)
	}

	if err := repo.SetAvatar(t.Context(), id, "users/x/avatar.png", "image/png"); !errors.Is(err, repoerrs.ErrUserNotFound) {
		t.Fatalf("SetAvatar on a missing user: got %v, want ErrUserNotFound", err)
	}
}

func TestUserRepository_Delete(t *testing.T) {
	t.Parallel()

	t.Run("deletes, unlinks and revokes in one transaction", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		id := uuid.New()

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec(`UPDATE users SET deleted_at = now\(\) WHERE \(id = \$1 AND deleted_at IS NULL\)`).
			WithArgs(id.String()).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		mock.ExpectExec(`DELETE FROM oauth_providers WHERE user_id = \$1`).
			WithArgs(id.String()).WillReturnResult(pgxmock.NewResult("DELETE", 1))
		mock.ExpectExec(`UPDATE sessions SET revoked = \$1 WHERE revoked = \$2 AND user_id = \$3`).
			WithArgs(true, false, id.String()).WillReturnResult(pgxmock.NewResult("UPDATE", 2))
		mock.ExpectCommit()

		if err := postgres.NewUserRepository(db).Delete(t.Context(), id); err != nil {
			t.Fatalf("Delete: %v", err)
		}
	})

	t.Run("missing user rolls back", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec("UPDATE users").WithArgs(anyArgs(1)...).WillReturnResult(pgxmock.NewResult("UPDATE", 0))
		mock.ExpectRollback()

		if err := postgres.NewUserRepository(db).Delete(t.Context(), uuid.New()); !errors.Is(err, repoerrs.ErrUserNotFound) {
			t.Fatalf("expected ErrUserNotFound, got %v", err)
		}
	})
}

func TestUserRepository_ListAndCount(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	repo := postgres.NewUserRepository(db)
	user := newTestUser()
	search, role := "50%_off", "normal_user"
	pattern := `%50\%\_off%`

	mock.ExpectQuery(`SELECT .* FROM users WHERE \(deleted_at IS NULL AND \(first_name ILIKE \$1 OR last_name ILIKE \$2 `+
		`OR email ILIKE \$3\) AND role = \$4\) ORDER BY created_at DESC, id DESC LIMIT 20 OFFSET 40`).
		WithArgs(pattern, pattern, pattern, role).
		WillReturnRows(userRows(user))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users WHERE deleted_at IS NULL`).
		WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(int64(3)))

	users, err := repo.List(t.Context(), appdto.UserFilter{Search: &search, Role: &role}, 20, 40)
	if err != nil || len(users) != 1 || users[0].ID != user.ID {
		t.Fatalf("List: %v, %v", users, err)
	}

	if count, err := repo.Count(t.Context()); err != nil || count != 3 {
		t.Fatalf("Count: %d, %v", count, err)
	}
}
