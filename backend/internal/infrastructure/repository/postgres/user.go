package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type UserRepository struct {
	db *postgres.DB
}

func NewUserRepository(db *postgres.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (u *UserRepository) Create(ctx context.Context, user *entities.User) (uuid.UUID, error) {
	var id uuid.UUID
	const query = `INSERT INTO users(id, first_name, last_name, password, email, isadmin, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id;`

	err := u.db.QueryRow(ctx, query, user.ID, user.Firstname, user.Lastname, user.Password, user.Email, user.Role, user.CreatedAt, user.UpdatedAt).Scan(&id)
	if err != nil {
		if postgres.UniqueConstraintViolation(err) {
			return uuid.Nil, errs.ErrEmailAlreadyExists
		}
		return uuid.Nil, fmt.Errorf("failed creating new user: %w", err)
	}

	return id, nil
}

func (u *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	var user entities.User
	const query = `SELECT id, first_name, last_name, password, email, isadmin, created_at, updated_at FROM users WHERE id = $1;`

	err := u.db.QueryRow(ctx, query, id).Scan(&user.ID, &user.Firstname, &user.Lastname, &user.Password, &user.Email, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to fetch user: %w", err)
	}

	return &user, nil
}

func (u *UserRepository) GetAll(ctx context.Context) ([]*entities.User, error) {
	var users []*entities.User
	const query = `SELECT id, first_name, last_name, password, email, isadmin, created_at, updated_at FROM users;`

	rows, err := u.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch users: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user entities.User
		err = rows.Scan(&user.ID, &user.Firstname, &user.Lastname, &user.Password, &user.Email, &user.Role, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan structs: %w", err)
		}
		users = append(users, &user)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("failed to iterate over users: %w", err)
	}

	return users, nil
}

func (u *UserRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	var user entities.User
	const query = `SELECT id, first_name, last_name, password, email, isadmin, created_at, updated_at FROM users WHERE email = $1;`

	err := u.db.QueryRow(ctx, query, email).Scan(&user.ID, &user.Firstname, &user.Lastname, &user.Password, &user.Email, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to fetch user by email: %w", err)
	}

	return &user, nil
}

func (u *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	var returnedID uuid.UUID
	const query = `DELETE FROM users WHERE id = $1 RETURNING id;`

	err := u.db.QueryRow(ctx, query, id).Scan(&returnedID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errs.ErrUserNotFound
		}
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

func (u *UserRepository) Update(ctx context.Context, user *entities.User) error {
	const query = `UPDATE users SET username = $1, password = $2, email = $3, isadmin = $4, updated_at = $5 WHERE id = $6;`

	_, err := u.db.Exec(ctx, query, user.Firstname, user.Lastname, user.Password, user.Email,
		user.Role, user.UpdatedAt, user.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return errs.ErrUserNotFound
	}
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}
