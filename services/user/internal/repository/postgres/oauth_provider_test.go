package postgres_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/pashagolub/pgxmock/v3"

	"github.com/estmaxime/parkly/services/user/internal/repository/postgres"
)

// uuidV7 is a query argument that must be a UUIDv7.
type uuidV7 struct{}

// Match implements pgxmock.Argument.
func (uuidV7) Match(arg any) bool {
	id, ok := arg.(uuid.UUID)

	return ok && id.Version() == 7
}

func TestOAuthProviderRepository_Link(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	userID := uuid.New()

	mock.ExpectExec(`INSERT INTO oauth_providers \(id,user_id,provider,provider_user_id\) VALUES`).
		WithArgs(uuidV7{}, userID, "google", "google-1").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	if err := postgres.NewOAuthProviderRepository(db).Link(t.Context(), userID, "google", "google-1"); err != nil {
		t.Fatalf("Link: %v", err)
	}
}
