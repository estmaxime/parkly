package dto_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/repository/postgres/dto"
)

func TestParkingDTO_RoundTrip(t *testing.T) {
	t.Parallel()

	now := time.Now().Truncate(time.Millisecond).UTC()
	hourly, code := 3.5, "1234"
	minutes := 15

	original := &aggregate.Parking{
		ID:             entity.ParkingID(uuid.New()),
		OwnerID:        entity.UserID(uuid.New()),
		Title:          "Garage",
		Description:    nil,
		Location:       &entity.Location{Address: "1 Main St", Latitude: 50.45, Longitude: 30.52},
		SpotType:       entity.SpotTypeGarage,
		MaxVehicleSize: entity.VehicleSizeSUV,
		Rate:           entity.ParkingRate{HourlyRate: &hourly, DailyRate: nil, MinimumBookingDurationHours: 2},
		Rules: &entity.AccessRules{
			EntryInstructions:         nil,
			NoOvernightParking:        false,
			OvernightRemovalTime:      nil,
			RequiresCallBeforeArrival: true,
			CallBeforeArrivalMinutes:  &minutes,
			RequiresEntryCode:         true,
			EntryCode:                 &code,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	row := dto.ParkingFromEntity(original)
	row.RatingAvg = sql.NullFloat64{Float64: 4.5, Valid: true}
	row.RatingCount = 2

	got := row.ToApplication()

	if got.Parking.ID != original.ID || got.Parking.OwnerID != original.OwnerID || got.Parking.Title != original.Title {
		t.Fatalf("identity mismatch: %+v", got.Parking)
	}

	if *got.Parking.Location != *original.Location {
		t.Errorf("location: want %+v, got %+v", original.Location, got.Parking.Location)
	}

	if got.Parking.Rate.DailyRate != nil || *got.Parking.Rate.HourlyRate != hourly {
		t.Errorf("rate mismatch: %+v", got.Parking.Rate)
	}

	if got.Parking.Rules.EntryCode == nil || *got.Parking.Rules.EntryCode != code {
		t.Errorf("entry code lost: %+v", got.Parking.Rules)
	}

	if got.Stats.RatingAvg == nil || *got.Stats.RatingAvg != 4.5 || got.Stats.RatingCount != 2 {
		t.Errorf("stats mismatch: %+v", got.Stats)
	}
}

func TestParkingDTO_NoReviewsHasNoAverage(t *testing.T) {
	t.Parallel()

	row := &dto.Parking{}

	if avg := row.ToApplication().Stats.RatingAvg; avg != nil {
		t.Fatalf("expected no average, got %v", *avg)
	}
}

func TestReviewDTO_RoundTrip(t *testing.T) {
	t.Parallel()

	now := time.Now().Truncate(time.Millisecond).UTC()
	desc := "Great spot!"

	original := &aggregate.Review{
		ID:          entity.ReviewID(uuid.New()),
		ParkingID:   entity.ParkingID(uuid.New()),
		UserID:      entity.UserID(uuid.New()),
		Rating:      4,
		Description: &desc,
		Perks:       entity.ParkingPerks{EasyAccess: true, Safe: false, AccurateListing: true, GreatHost: false, Clean: true},
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	got := dto.FromReviewEntity(original).ToEntity()

	if got.ID != original.ID || got.ParkingID != original.ParkingID || got.UserID != original.UserID {
		t.Fatalf("identity mismatch: %+v", got)
	}

	if got.Rating != original.Rating || got.Perks != original.Perks {
		t.Errorf("rating or perks mismatch: %+v", got)
	}

	if got.Description == nil || *got.Description != desc {
		t.Errorf("description: want %q, got %v", desc, got.Description)
	}
}

func TestReviewDTO_NilDescription(t *testing.T) {
	t.Parallel()

	original := &aggregate.Review{
		ID:          entity.ReviewID(uuid.New()),
		ParkingID:   entity.ParkingID(uuid.New()),
		UserID:      entity.UserID(uuid.New()),
		Rating:      3,
		Description: nil,
		Perks:       entity.ParkingPerks{EasyAccess: false, Safe: false, AccurateListing: false, GreatHost: false, Clean: false},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	row := dto.FromReviewEntity(original)
	if row.ReviewText != nil {
		t.Errorf("expected nil ReviewText, got %v", row.ReviewText)
	}

	if got := row.ToEntity(); got.Description != nil {
		t.Errorf("expected nil Description, got %v", got.Description)
	}
}
