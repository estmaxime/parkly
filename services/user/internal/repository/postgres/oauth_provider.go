package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/service"
)

// OAuthProviderRepository stores the links between users and their accounts
// at sign-in providers in Postgres.
type OAuthProviderRepository struct {
	db *postgres.DB
}

var _ service.OAuthProviderRepository = (*OAuthProviderRepository)(nil)

// NewOAuthProviderRepository returns an OAuthProviderRepository on db.
func NewOAuthProviderRepository(db *postgres.DB) *OAuthProviderRepository {
	return &OAuthProviderRepository{db: db}
}

// FindUserID returns the user linked to the provider account, or ErrOAuthLinkNotFound.
func (r *OAuthProviderRepository) FindUserID(ctx context.Context, provider, providerUserID string) (uuid.UUID, error) {
	const op = "postgres.(OAuthProviderRepository).FindUserID"

	query, args, err := r.db.Builder.
		Select(userIDColumn).
		From(oauthTable).
		Where(sq.Eq{providerColumn: provider, providerUserIDColumn: providerUserID}).
		ToSql()
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var userID uuid.UUID
	if err := r.db.QueryRow(ctx, query, args...).Scan(&userID); err != nil {
		if postgres.NoRowsFound(err) {
			return uuid.Nil, repoerrs.ErrOAuthLinkNotFound
		}

		return uuid.Nil, fmt.Errorf("%s: execute query: %w", op, err)
	}

	return userID, nil
}

// Link links the user to the provider account. A user has one account per
// provider, so linking a second one is ErrConstraintViolation.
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

	if _, err := r.db.Exec(ctx, query, args...); err != nil {
		return translate(op, err)
	}

	return nil
}
