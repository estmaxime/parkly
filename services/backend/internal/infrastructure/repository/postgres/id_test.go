package postgres

import (
	"testing"
	"time"

	"github.com/google/uuid"

	pgxmock "github.com/pashagolub/pgxmock/v3"
)

// uuidV7 is a query argument that must be a UUIDv7.
type uuidV7 struct{}

// Match implements pgxmock.Argument.
func (uuidV7) Match(arg any) bool {
	id, ok := arg.(uuid.UUID)

	return ok && id.Version() == 7
}

// These two inserts have no entity that makes their id, and once left it to the
// column's default, a random UUIDv4.
func TestInserts_PassAUUIDv7(t *testing.T) {
	t.Parallel()

	userID := uuid.New()

	t.Run("session", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		defer mock.Close()

		expiresAt := time.Now().Add(time.Hour)
		mock.ExpectExec(`INSERT INTO sessions \(id,user_id,token_hash,device_id,expires_at\)`).
			WithArgs(uuidV7{}, userID, "hash", "device-1", expiresAt).
			WillReturnResult(pgxmock.NewResult("INSERT", 1))

		if err := NewRefreshTokenRepository(db).Create(t.Context(), userID, "hash", "device-1", expiresAt); err != nil {
			t.Fatalf("Create: %v", err)
		}
	})

	t.Run("oauth provider", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		defer mock.Close()

		mock.ExpectExec(`INSERT INTO oauth_providers \(id,user_id,provider,provider_user_id\)`).
			WithArgs(uuidV7{}, userID, "google", "google-1").
			WillReturnResult(pgxmock.NewResult("INSERT", 1))

		if err := NewOAuthProviderRepository(db).Link(t.Context(), userID, "google", "google-1"); err != nil {
			t.Fatalf("Link: %v", err)
		}
	})
}
