package entity_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
)

func TestNewSession(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	expiresAt := time.Now().Add(time.Hour)

	session := entity.NewSession(userID, "device-1", "hash", expiresAt)
	if session.ID == uuid.Nil || session.UserID != userID || session.DeviceID != "device-1" ||
		session.TokenHash != "hash" || !session.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("unexpected session: %+v", session)
	}
}
