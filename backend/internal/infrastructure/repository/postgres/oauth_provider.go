package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	pgstore "github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type OAuthProviderRepository struct {
	db *pgstore.DB
}

func NewOAuthProviderRepository(db *pgstore.DB) *OAuthProviderRepository {
	return &OAuthProviderRepository{db: db}
}

func (r *OAuthProviderRepository) FindUserByProvider(ctx context.Context, provider, providerUserID string) (uuid.UUID, error) {
	const query = `SELECT user_id FROM oauth_providers WHERE provider = $1 AND provider_user_id = $2;`

	var userID uuid.UUID
	err := r.db.QueryRow(ctx, query, provider, providerUserID).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, repoerrs.ErrUserNotFound
		}
		return uuid.Nil, fmt.Errorf("oauthProviderRepo.FindUserByProvider: %w", err)
	}
	return userID, nil
}

func (r *OAuthProviderRepository) Link(ctx context.Context, userID uuid.UUID, provider, providerUserID string) error {
	const query = `INSERT INTO oauth_providers (user_id, provider, provider_user_id) VALUES ($1, $2, $3)
		ON CONFLICT (provider, provider_user_id) DO NOTHING;`

	_, err := r.db.Exec(ctx, query, userID, provider, providerUserID)
	if err != nil {
		return fmt.Errorf("oauthProviderRepo.Link: %w", err)
	}
	return nil
}
