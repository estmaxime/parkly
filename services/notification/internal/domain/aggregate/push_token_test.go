package aggregate_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/notification/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/notification/internal/domain/entity"
)

func TestPushToken_Fields(t *testing.T) {
	t.Parallel()

	version := "1.2.3"
	successAt := time.Now()
	token := aggregate.PushToken{
		ID:            uuid.New(),
		UserID:        entity.NewUserID(),
		DeviceID:      "device-1",
		Token:         "ExpoPushToken[test]",
		Provider:      "expo",
		Platform:      "ios",
		AppVersion:    &version,
		Enabled:       true,
		LastSeenAt:    successAt,
		LastSuccessAt: &successAt,
	}

	if token.ID == uuid.Nil || !token.Enabled || token.AppVersion == nil || *token.AppVersion != version {
		t.Fatalf("unexpected push token fields: %+v", token)
	}
}
