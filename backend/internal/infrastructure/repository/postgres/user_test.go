package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	pgxmock "github.com/pashagolub/pgxmock/v3"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	pkgpostgres "github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

func newMockDB(t *testing.T) (*pkgpostgres.DB, pgxmock.PgxPoolIface) {
	t.Helper()
	mock, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}
	db := &pkgpostgres.DB{
		Pool:    mock,
		Builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
	return db, mock
}

// anyArgs returns n AnyArg() matchers — used when we don't want to pin exact arg values.
func anyArgs(n int) []interface{} {
	args := make([]interface{}, n)
	for i := range args {
		args[i] = pgxmock.AnyArg()
	}
	return args
}

func newTestUser() *entity.User {
	id := uuid.New()
	return &entity.User{
		ID:        entity.UserID(id),
		Email:     "test@example.com",
		Password:  "hashed_password",
		Firstname: "John",
		Lastname:  "Doe",
		Role:      entity.UserRoleRegular,
		PhotoID:   nil,
		CreatedAt: time.Now().Truncate(time.Millisecond),
		UpdatedAt: time.Now().Truncate(time.Millisecond),
	}
}

func TestUserRepository_Create_Success(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewUserRepository(db)
	user := newTestUser()
	returnedID := uuid.New()

	rows := pgxmock.NewRows([]string{"id"}).AddRow(returnedID)
	// INSERT INTO users (id, first_name, last_name, password, email, photo_id, role, created_at, updated_at)
	// VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id → 9 args
	mock.ExpectQuery("INSERT INTO users").WithArgs(anyArgs(9)...).WillReturnRows(rows)

	id, err := repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != returnedID {
		t.Errorf("ID mismatch: want %v got %v", returnedID, id)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Create_EmailExists(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewUserRepository(db)
	user := newTestUser()

	pgErr := &pgconn.PgError{Code: pgerrcode.UniqueViolation}
	mock.ExpectQuery("INSERT INTO users").WithArgs(anyArgs(9)...).WillReturnError(pgErr)

	_, err := repo.Create(context.Background(), user)
	if !errors.Is(err, repoerrs.ErrEmailAlreadyExists) {
		t.Errorf("expected ErrEmailAlreadyExists, got: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetByID_Success(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewUserRepository(db)
	userID := entity.UserID(uuid.New())
	now := time.Now().Truncate(time.Millisecond)

	rows := pgxmock.NewRows([]string{
		"id", "first_name", "last_name", "password",
		"email", "role", "photo_id", "stripe_customer_id",
		"created_at", "updated_at",
	}).AddRow(
		uuid.UUID(userID), "John", "Doe", "hashed",
		"john@example.com", "normal_user",
		sql.Null[uuid.UUID]{Valid: false},
		(*string)(nil),
		now, now,
	)

	// WHERE id=$1 AND deleted_at IS NULL → 1 arg
	mock.ExpectQuery("SELECT .* FROM users").WithArgs(anyArgs(1)...).WillReturnRows(rows)

	user, err := repo.GetByID(context.Background(), userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.Email != "john@example.com" {
		t.Errorf("email mismatch: want john@example.com got %v", user.Email)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewUserRepository(db)
	userID := entity.UserID(uuid.New())

	mock.ExpectQuery("SELECT .* FROM users").WithArgs(anyArgs(1)...).WillReturnError(pgx.ErrNoRows)

	_, err := repo.GetByID(context.Background(), userID)
	if !errors.Is(err, repoerrs.ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Count_Success(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewUserRepository(db)

	rows := pgxmock.NewRows([]string{"count"}).AddRow(int64(3))
	// SELECT COUNT(*) FROM users WHERE deleted_at IS NULL → 0 args
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(rows)

	count, err := repo.Count(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 3 {
		t.Errorf("count mismatch: want 3 got %v", count)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Delete_Success(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewUserRepository(db)
	userID := entity.UserID(uuid.New())

	// UPDATE users SET deleted_at=$1 WHERE id=$2 → 2 args
	mock.ExpectExec("UPDATE users").WithArgs(anyArgs(2)...).WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err := repo.Delete(context.Background(), userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Delete_NotFound(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewUserRepository(db)
	userID := entity.UserID(uuid.New())

	mock.ExpectExec("UPDATE users").WithArgs(anyArgs(2)...).WillReturnResult(pgxmock.NewResult("UPDATE", 0))

	err := repo.Delete(context.Background(), userID)
	if !errors.Is(err, repoerrs.ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_UpdateName_Success(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewUserRepository(db)
	userID := entity.UserID(uuid.New())

	// UPDATE users SET first_name=$1, last_name=$2, updated_at=$3 WHERE id=$4 → 4 args
	mock.ExpectExec("UPDATE users").WithArgs(anyArgs(4)...).WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err := repo.UpdateName(context.Background(), userID, "NewFirst", "NewLast")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_UpdateName_NotFound(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewUserRepository(db)
	userID := entity.UserID(uuid.New())

	mock.ExpectExec("UPDATE users").WithArgs(anyArgs(4)...).WillReturnResult(pgxmock.NewResult("UPDATE", 0))

	err := repo.UpdateName(context.Background(), userID, "NewFirst", "NewLast")
	if !errors.Is(err, repoerrs.ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
