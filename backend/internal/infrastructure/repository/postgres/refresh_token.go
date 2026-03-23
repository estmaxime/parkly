package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type RefreshTokenRepository struct {
	db *postgres.DB
}

func NewRefreshTokenRepository(db *postgres.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func (r *RefreshTokenRepository) Create(ctx context.Context, userID uuid.UUID, token string, expiresAt time.Time) error {
	const query = `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3);`

	_, err := r.db.Exec(ctx, query, userID, hashToken(token), expiresAt)
	if err != nil {
		return fmt.Errorf("refreshTokenRepo.Create: %w", err)
	}
	return nil
}

func (r *RefreshTokenRepository) Validate(ctx context.Context, token string) (uuid.UUID, error) {
	const query = `SELECT user_id FROM refresh_tokens WHERE token_hash = $1 AND revoked = false AND expires_at > now();`

	var userID uuid.UUID
	err := r.db.QueryRow(ctx, query, hashToken(token)).Scan(&userID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("refreshTokenRepo.Validate: %w", err)
	}
	return userID, nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, token string) error {
	const query = `UPDATE refresh_tokens SET revoked = true WHERE token_hash = $1;`

	_, err := r.db.Exec(ctx, query, hashToken(token))
	if err != nil {
		return fmt.Errorf("refreshTokenRepo.Revoke: %w", err)
	}
	return nil
}

func (r *RefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	const query = `UPDATE refresh_tokens SET revoked = true WHERE user_id = $1 AND revoked = false;`

	_, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("refreshTokenRepo.RevokeAllForUser: %w", err)
	}
	return nil
}
