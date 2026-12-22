package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	sq "github.com/Masterminds/squirrel"

	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	pgstore "github.com/estmaxime/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type OAuthProviderRepository struct {
	db *pgstore.DB
}

func NewOAuthProviderRepository(db *pgstore.DB) *OAuthProviderRepository {
	return &OAuthProviderRepository{db: db}
}

func (r *OAuthProviderRepository) FindUserByProvider(ctx context.Context, provider, providerUserID string) (uuid.UUID, error) {
	const op = "postgres.(OAuthProviderRepository).FindUserByProvider"
	query, args, err := r.db.Builder.
		Select(userIDColumn).
		From(oauthTable).
		Where(sq.Eq{providerColumn: provider, providerUserIDColumn: providerUserID}).
		ToSql()

	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var userID uuid.UUID
	err = r.db.QueryRow(ctx, query, args...).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, repoerrs.ErrUserNotFoundByOAuthProvider
		}
		return uuid.Nil, fmt.Errorf("%s: execute query: %w", op, err)
	}
	return userID, nil
}

func (r *OAuthProviderRepository) Link(ctx context.Context, userID uuid.UUID, provider, providerUserID string) error {
	const op = "postgres.(OAuthProviderRepository).Link"

	query, args, err := r.db.Builder.
		Insert(oauthTable).
		Columns(idColumn, userIDColumn, providerColumn, providerUserIDColumn).
		Values(uuid.Must(uuid.NewV7()), userID, provider, providerUserID).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}
	return nil
}
