// Package postgres holds the user service's Postgres repositories: users,
// sessions and oauth_providers.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/repository/postgres/dto"
	"github.com/estmaxime/parkly/services/user/internal/service"
	appdto "github.com/estmaxime/parkly/services/user/internal/service/dto"
)

// UserRepository stores users in Postgres. A deleted user keeps its row with
// deleted_at set, and every read skips it.
type UserRepository struct {
	db *postgres.DB
}

var (
	_ service.UserRepository = (*UserRepository)(nil)
	_ service.UserLister     = (*UserRepository)(nil)
)

// NewUserRepository returns a UserRepository on db.
func NewUserRepository(db *postgres.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserts user. An email another live account uses is ErrEmailAlreadyExists.
func (r *UserRepository) Create(ctx context.Context, user *entity.User) error {
	const op = "postgres.(UserRepository).Create"

	row := dto.UserFromEntity(user)

	query, args, err := r.db.Builder.
		Insert(userTable).
		Columns(userColumns()...).
		Values(row.ID, row.Email, row.Password, row.FirstName, row.LastName,
			row.AvatarStorageKey, row.AvatarContentType, row.Role, row.CreatedAt, row.UpdatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err := r.db.Exec(ctx, query, args...); err != nil {
		if postgres.UniqueConstraintViolation(err) {
			return repoerrs.ErrEmailAlreadyExists
		}

		return translate(op, err)
	}

	return nil
}

// GetByID returns the user, or ErrUserNotFound.
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	return r.getOne(ctx, "postgres.(UserRepository).GetByID", sq.Eq{idColumn: id})
}

// GetByEmail returns the user with the email, or ErrUserNotFound.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	return r.getOne(ctx, "postgres.(UserRepository).GetByEmail", sq.Eq{emailColumn: email})
}

// List returns one page of users matching filter, newest first.
func (r *UserRepository) List(
	ctx context.Context,
	filter appdto.UserFilter,
	limit, offset uint64,
) ([]*entity.User, error) {
	const op = "postgres.(UserRepository).List"

	where := sq.And{sq.Expr(notDeleted)}

	if filter.Search != nil && *filter.Search != "" {
		pattern := "%" + escapeLike(*filter.Search) + "%"
		where = append(where, sq.Or{
			sq.ILike{firstNameColumn: pattern},
			sq.ILike{lastNameColumn: pattern},
			sq.ILike{emailColumn: pattern},
		})
	}

	if filter.Role != nil {
		where = append(where, sq.Eq{roleColumn: *filter.Role})
	}

	query, args, err := r.db.Builder.
		Select(userColumns()...).
		From(userTable).
		Where(where).
		OrderBy(createdAtColumn+" DESC", idColumn+" DESC").
		Limit(limit).
		Offset(offset).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()

	users := make([]*entity.User, 0, limit)

	for rows.Next() {
		var row dto.User
		if err = rows.Scan(row.ScanDest()...); err != nil {
			return nil, fmt.Errorf("%s: scan row: %w", op, err)
		}

		user, err := row.ToEntity()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate rows: %w", op, err)
	}

	return users, nil
}

// Count returns the number of live users.
func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	const op = "postgres.(UserRepository).Count"

	query, args, err := r.db.Builder.Select("COUNT(*)").From(userTable).Where(notDeleted).ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: build query: %w", op, err)
	}

	var count int64
	if err := r.db.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("%s: execute query: %w", op, err)
	}

	return count, nil
}

// UpdateName sets the names that aren't nil and returns the updated user.
// updated_at is set by the table's trigger.
func (r *UserRepository) UpdateName(
	ctx context.Context,
	id uuid.UUID,
	firstname, lastname *string,
) (*entity.User, error) {
	const op = "postgres.(UserRepository).UpdateName"

	query, args, err := r.db.Builder.
		Update(userTable).
		Set(firstNameColumn, sq.Expr("COALESCE(?::text, "+firstNameColumn+")", firstname)).
		Set(lastNameColumn, sq.Expr("COALESCE(?::text, "+lastNameColumn+")", lastname)).
		Where(sq.And{sq.Eq{idColumn: id}, sq.Expr(notDeleted)}).
		Suffix(returning(userColumns())).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var row dto.User
	if err = r.db.QueryRow(ctx, query, args...).Scan(row.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, repoerrs.ErrUserNotFound
		}

		return nil, translate(op, err)
	}

	user, err := row.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

// UpdateRole sets the user's role.
func (r *UserRepository) UpdateRole(ctx context.Context, id uuid.UUID, role entity.UserRole) error {
	return r.updateLive(ctx, "postgres.(UserRepository).UpdateRole", id, map[string]any{roleColumn: role.String()})
}

// SetAvatar points the user at the avatar image stored under storageKey.
func (r *UserRepository) SetAvatar(ctx context.Context, id uuid.UUID, storageKey, contentType string) error {
	return r.updateLive(ctx, "postgres.(UserRepository).SetAvatar", id, map[string]any{
		avatarStorageKeyColumn:  storageKey,
		avatarContentTypeColumn: contentType,
	})
}

// Delete marks the user deleted, removes their provider links (so the
// provider account can sign up again) and revokes their sessions, in one
// transaction.
func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const op = "postgres.(UserRepository).Delete"

	err := r.db.InTx(ctx, postgres.ReadCommitted, func(tx pgx.Tx) error {
		query, args, err := r.db.Builder.
			Update(userTable).
			Set(deletedAtColumn, sq.Expr("now()")).
			Where(sq.And{sq.Eq{idColumn: id}, sq.Expr(notDeleted)}).
			ToSql()
		if err != nil {
			return fmt.Errorf("build delete user: %w", err)
		}

		tag, err := tx.Exec(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("delete user: %w", err)
		}

		if tag.RowsAffected() == 0 {
			return repoerrs.ErrUserNotFound
		}

		query, args, err = r.db.Builder.Delete(oauthTable).Where(sq.Eq{userIDColumn: id}).ToSql()
		if err != nil {
			return fmt.Errorf("build unlink providers: %w", err)
		}

		if _, err = tx.Exec(ctx, query, args...); err != nil {
			return fmt.Errorf("unlink providers: %w", err)
		}

		query, args, err = r.db.Builder.
			Update(sessionTable).
			Set(revokedColumn, true).
			Where(sq.Eq{userIDColumn: id, revokedColumn: false}).
			ToSql()
		if err != nil {
			return fmt.Errorf("build revoke sessions: %w", err)
		}

		if _, err = tx.Exec(ctx, query, args...); err != nil {
			return fmt.Errorf("revoke sessions: %w", err)
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, repoerrs.ErrUserNotFound) {
			return err
		}

		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *UserRepository) getOne(ctx context.Context, op string, where sq.Eq) (*entity.User, error) {
	query, args, err := r.db.Builder.
		Select(userColumns()...).
		From(userTable).
		Where(where).
		Where(notDeleted).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var row dto.User
	if err = r.db.QueryRow(ctx, query, args...).Scan(row.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, repoerrs.ErrUserNotFound
		}

		return nil, fmt.Errorf("%s: %w", op, err)
	}

	user, err := row.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

// updateLive sets columns on a user that isn't deleted, or returns ErrUserNotFound.
func (r *UserRepository) updateLive(ctx context.Context, op string, id uuid.UUID, columns map[string]any) error {
	query, args, err := r.db.Builder.
		Update(userTable).
		SetMap(columns).
		Where(sq.And{sq.Eq{idColumn: id}, sq.Expr(notDeleted)}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return translate(op, err)
	}

	if tag.RowsAffected() == 0 {
		return repoerrs.ErrUserNotFound
	}

	return nil
}

// translate returns the sentinel for a Postgres constraint error, or err wrapped with op.
func translate(op string, err error) error {
	if translated := postgres.TranslatePostgresErr(err); !errors.Is(translated, err) {
		return translated
	}

	return fmt.Errorf("%s: %w", op, err)
}

// escapeLike escapes LIKE's wildcards, so a search matches them literally.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
