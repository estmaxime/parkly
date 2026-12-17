package entity_test

import (
	"testing"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	"github.com/google/uuid"
)

func TestSession_NewSession(t *testing.T) {
	t.Parallel()
	id := uuid.New()
	userID := uuid.New()

	session := entity.NewSession(id, userID, "device-1", "hash")
	if session.ID != id || session.UserID != userID || session.DeviceID != "device-1" || session.TokenHash != "hash" {
		t.Fatalf("unexpected session: %+v", session)
	}
}
