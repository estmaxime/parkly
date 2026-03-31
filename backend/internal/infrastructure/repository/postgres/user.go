package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	application "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type userRepository struct {
	db *postgres.DB
}

func NewUserRepository(db *postgres.DB) *userRepository {
	return &userRepository{db: db}
}

func (u *userRepository) Create(ctx context.Context, user *entity.User) (uuid.UUID, error) {
	const op = "postgres.(userRepository).Create"

	userDTO := dto.FromUserEntity(user)

	query, args, err := u.db.Builder.
		Insert(userTable).
		Columns(idColumn, firstNameColumn, lastNameColumn, passwordColumn,
			emailColumn, avatarColumn, roleColumn,
			createdAtColumn, updatedAtColumn).
		Values(userDTO.ID, userDTO.FirstName, userDTO.LastName, userDTO.Password,
			userDTO.Email, userDTO.Avatar, userDTO.Role, userDTO.CreatedAt, userDTO.UpdatedAt).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var id uuid.UUID
	row := u.db.QueryRow(ctx, query, args...)
	err = row.Scan(&id)
	if err != nil {
		if postgres.UniqueConstraintViolation(err) {
			return uuid.Nil, errs.ErrEmailAlreadyExists
		}
		return uuid.Nil, fmt.Errorf("%s: execute query: %w", op, err)
	}

	return id, nil
}

func (u *userRepository) GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error) {
	const op = "postgres.(userRepository).GetByID"
	var userDTO dto.UserDTO
	query, args, err := u.db.Builder.
		Select(idColumn, firstNameColumn, lastNameColumn, passwordColumn,
			emailColumn, roleColumn, avatarColumn,
			createdAtColumn, updatedAtColumn, deletedAtColumn).
		From(userTable).
		Where(sq.Eq{"id": userID.UUID()}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	err = u.db.QueryRow(ctx, query, args...).Scan(
		&userDTO.ID, &userDTO.FirstName, &userDTO.LastName,
		&userDTO.Password, &userDTO.Email, &userDTO.Role,
		&userDTO.Avatar, &userDTO.CreatedAt, &userDTO.UpdatedAt, &userDTO.DeletedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrUserNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if userDTO.DeletedAt.Valid {
		return nil, errs.ErrUserNotFound
	}

	user, err := userDTO.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("%s: convert to entity: %w", op, err)
	}

	return user, nil
}

func (u *userRepository) GetAll(ctx context.Context, filter *application.UserFilter, limit, offset uint64) ([]*entity.User, error) {
	const op = "postgres.(userRepository).GetAll"

	if filter != nil && filter.Role != nil {
		if _, err := entity.NewUserRoleFromString(*filter.Role); err != nil {
			return nil, errs.ErrInvalidUserRole
		}
	}

	f := dto.UserFilterDTOFromApplicationFilter(filter)
	where := sq.And{}
	if f.SearchQuery != nil {
		pattern := "%" + *f.SearchQuery + "%"
		where = append(where, sq.Or{
			sq.ILike{firstNameColumn: pattern},
			sq.ILike{lastNameColumn: pattern},
			sq.Like{emailColumn: pattern},
		})
	}

	if f.Role != nil {
		where = append(where, sq.Eq{roleColumn: *f.Role})
	}

	query, args, err := u.db.Builder.
		Select(idColumn, firstNameColumn, lastNameColumn, passwordColumn,
			emailColumn, roleColumn, avatarColumn,
			createdAtColumn, updatedAtColumn, deletedAtColumn).
		From(userTable).
		Where(where).
		OrderBy(createdAtColumn + " desc").
		Limit(limit).
		Offset(offset).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := u.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()

	var users []*entity.User
	for rows.Next() {
		var userDTO dto.UserDTO
		err = rows.Scan(
			&userDTO.ID, &userDTO.FirstName, &userDTO.LastName,
			&userDTO.Password, &userDTO.Email, &userDTO.Role,
			&userDTO.Avatar, &userDTO.CreatedAt, &userDTO.UpdatedAt, &userDTO.DeletedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: scan row: %w", op, err)
		}

		if userDTO.DeletedAt.Valid {
			continue
		}

		var user *entity.User
		user, err = userDTO.ToEntity()
		if err != nil {
			return nil, fmt.Errorf("%s: convert to entity: %w", op, err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate rows: %w", op, err)
	}

	return users, nil
}

func (u *userRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	const op = "postgres.(userRepository).GetByEmail"
	var userDTO dto.UserDTO
	query, args, err := u.db.Builder.
		Select(idColumn, firstNameColumn, lastNameColumn, passwordColumn,
			emailColumn, roleColumn, avatarColumn,
			createdAtColumn, updatedAtColumn, deletedAtColumn).
		From(userTable).
		Where(sq.Eq{"email": email}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	err = u.db.QueryRow(ctx, query, args...).Scan(
		&userDTO.ID, &userDTO.FirstName, &userDTO.LastName,
		&userDTO.Password, &userDTO.Email, &userDTO.Role,
		&userDTO.Avatar, &userDTO.CreatedAt, &userDTO.UpdatedAt, &userDTO.DeletedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrUserNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if userDTO.DeletedAt.Valid {
		return nil, errs.ErrUserNotFound
	}

	user, err := userDTO.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("%s: convert to entity: %w", op, err)
	}

	return user, nil
}

func (u *userRepository) Delete(ctx context.Context, userID entity.UserID) error {
	const op = "postgres.(userRepository).Delete"
	query, args, err := u.db.Builder.
		Update(userTable).
		Set(deletedAtColumn, time.Now()).
		Where(sq.Eq{"id": userID.UUID()}).
		ToSql()

	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := u.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}

	return nil
}

func (u *userRepository) UpdateName(ctx context.Context, userID entity.UserID, firstName, lastName string) error {
	const op = "postgres.(userRepository).UpdateName"
	query, args, err := u.db.Builder.
		Update(userTable).
		Set(firstNameColumn, firstName).
		Set(lastNameColumn, lastName).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{"id": userID.UUID()}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	result, err := u.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}
	if result.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}
	return nil
}

func (u *userRepository) UpdateAvatar(ctx context.Context, userID entity.UserID, newAvatar []byte) error {
	const op = "postgres.(userRepository).UpdateAvatar"
	query, args, err := u.db.Builder.
		Update(userTable).
		Set(avatarColumn, newAvatar).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{"id": userID.UUID()}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	result, err := u.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}
	if result.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}
	return nil
}

func (u *userRepository) UpdatePassword(ctx context.Context, userID entity.UserID, newPassword string) error {
	const op = "postgres.(userRepository).UpdatePassword"
	query, args, err := u.db.Builder.
		Update(userTable).
		Set(passwordColumn, newPassword).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{"id": userID.UUID()}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	result, err := u.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}
	if result.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}
	return nil
}
