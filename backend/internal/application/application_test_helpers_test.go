package application_test

import (
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

// ── shared fixture constants ─────────────────────────────────────────────────

const (
	testEmail    = "test@parkly.local"
	testPassword = "Str0ng-Parkly-Password-2026"
	testDevice   = "device-1"
	testToken    = "ExpoPushToken[test_123]"
	testProvider = "expo"
	testPlatform = "ios"
)

// ── suite runner ─────────────────────────────────────────────────────────────

type applicationTestCase[T any] struct {
	name string
	run  func(suite *T, t *testing.T)
}

func runApplicationTestSuite[T any](t *testing.T, suite *T, testCases []applicationTestCase[T]) {
	t.Helper()

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			testCase.run(suite, t)
		})
	}
}

// ── domain object builders ───────────────────────────────────────────────────

func testUser(id uuid.UUID, role entity.UserRole) *entity.User {
	return &entity.User{
		ID:        entity.UserID(id),
		Firstname: "Test",
		Lastname:  "User",
		Email:     testEmail,
		Role:      role,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func testParkingDTO(parkingID, ownerID uuid.UUID) *dto.Parking {
	return &dto.Parking{
		Parking: &aggregate.Parking{
			ID:             entity.ParkingID(parkingID),
			OwnerID:        entity.UserID(ownerID),
			Title:          "Garage",
			SpotType:       entity.SpotTypeGarage,
			MaxVehicleSize: entity.VehicleSizeSUV,
			Rate: entity.ParkingRate{
				HourlyRate:                  float64Ptr(8),
				DailyRate:                   float64Ptr(64),
				MinimumBookingDurationHours: 1,
			},
			Rules: &entity.AccessRules{},
		},
	}
}

func testExploreParking(parkingID uuid.UUID) *dto.ExploreParking {
	return &dto.ExploreParking{
		ID:      parkingID.String(),
		Title:   "Garage",
		Address: "1 Main St",
		Lat:     48.1486,
		Lng:     17.1077,
		Price: &entity.ParkingRate{
			HourlyRate:                  float64Ptr(8),
			DailyRate:                   float64Ptr(64),
			MinimumBookingDurationHours: 1,
		},
		Perks: entity.NewParkingPerks(true, true, true, false, true),
		Stats: &dto.ParkingStats{},
	}
}

func testBooking(bookingID, userID, parkingID uuid.UUID, status entity.BookingStatus) *aggregate.Booking {
	now := time.Now()
	return &aggregate.Booking{
		ID:         entity.BookingID(bookingID),
		ParkingID:  entity.ParkingID(parkingID),
		UserID:     entity.UserID(userID),
		Status:     status,
		StartTime:  now.Add(3 * time.Hour),
		EndTime:    now.Add(5 * time.Hour),
		TotalPrice: 16,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

func testConversation(conversationID, userAID, userBID uuid.UUID) *aggregate.Conversation {
	return &aggregate.Conversation{
		ID:        entity.ConversationID(conversationID),
		User1ID:   entity.UserID(userAID),
		User2ID:   entity.UserID(userBID),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func testMessage(messageID, conversationID, senderID uuid.UUID, content string) *aggregate.Message {
	return &aggregate.Message{
		ID:             entity.MessageID(messageID),
		ConversationID: entity.ConversationID(conversationID),
		SenderID:       entity.UserID(senderID),
		Content:        content,
		Status:         entity.MessageStatusSent,
		SentAt:         time.Now(),
	}
}

func testReview(reviewID, parkingID, userID uuid.UUID) *aggregate.Review {
	return &aggregate.Review{
		ID:        entity.ReviewID(reviewID),
		ParkingID: entity.ParkingID(parkingID),
		UserID:    entity.UserID(userID),
		Rating:    5,
		Perks:     *entity.NewParkingPerks(true, true, true, false, true),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func testParkingPhoto(photoID, parkingID uuid.UUID, isCover bool, sortOrder int) *aggregate.ParkingPhoto {
	return &aggregate.ParkingPhoto{
		ID:        photoID,
		ParkingID: entity.ParkingID(parkingID),
		IsCover:   isCover,
		SortOrder: sortOrder,
		Photo: &entity.Photo{
			ID:          photoID,
			ContentType: "image/jpeg",
			StorageKey:  "parkings/test/photo.jpg",
			CreatedAt:   time.Now(),
		},
	}
}

// ── pointer helpers ──────────────────────────────────────────────────────────

func float64Ptr(value float64) *float64 { return &value }
func stringPtr(value string) *string    { return &value }
func intPtr(value int) *int             { return &value }
func boolPtr(value bool) *bool          { return &value }

// ── async helper ─────────────────────────────────────────────────────────────

func waitForNotification(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for async notification")
	}
}
