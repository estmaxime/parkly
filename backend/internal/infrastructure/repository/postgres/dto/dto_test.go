package dto_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
)

// ---- UserDTO tests ----

func TestUserDTO_RoundTrip(t *testing.T) {
	t.Parallel()

	photoID := uuid.New()
	stripeID := "cus_test123"
	now := time.Now().Truncate(time.Millisecond).UTC()

	original := &entity.User{
		ID:               entity.UserID(uuid.New()),
		Email:            "test@example.com",
		Password:         "hashed-password",
		Firstname:        "John",
		Lastname:         "Doe",
		Role:             entity.UserRoleRegular,
		PhotoID:          &photoID,
		StripeCustomerID: &stripeID,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	d := dto.FromUserEntity(original)

	got, err := d.ToEntity()
	if err != nil {
		t.Fatalf("ToEntity: %v", err)
	}

	if got.ID != original.ID {
		t.Errorf("ID mismatch: want %v got %v", original.ID, got.ID)
	}
	if got.Email != original.Email {
		t.Errorf("Email mismatch: want %v got %v", original.Email, got.Email)
	}
	if got.Firstname != original.Firstname {
		t.Errorf("Firstname mismatch: want %v got %v", original.Firstname, got.Firstname)
	}
	if got.Lastname != original.Lastname {
		t.Errorf("Lastname mismatch: want %v got %v", original.Lastname, got.Lastname)
	}
	if got.Role != original.Role {
		t.Errorf("Role mismatch: want %v got %v", original.Role, got.Role)
	}
	if got.PhotoID == nil || *got.PhotoID != photoID {
		t.Errorf("PhotoID mismatch: want %v got %v", photoID, got.PhotoID)
	}
	if got.StripeCustomerID == nil || *got.StripeCustomerID != stripeID {
		t.Errorf("StripeCustomerID mismatch")
	}
}

func TestUserDTO_NilPhotoID(t *testing.T) {
	t.Parallel()

	now := time.Now().Truncate(time.Millisecond).UTC()
	original := &entity.User{
		ID:        entity.UserID(uuid.New()),
		Email:     "noavatar@example.com",
		Password:  "hashed",
		Firstname: "Jane",
		Lastname:  "Smith",
		Role:      entity.OwnerRole,
		PhotoID:   nil,
		CreatedAt: now,
		UpdatedAt: now,
	}

	d := dto.FromUserEntity(original)
	if d.PhotoID.Valid {
		t.Error("expected PhotoID.Valid=false for nil PhotoID")
	}

	got, err := d.ToEntity()
	if err != nil {
		t.Fatalf("ToEntity: %v", err)
	}
	if got.PhotoID != nil {
		t.Errorf("expected nil PhotoID, got %v", got.PhotoID)
	}
}

func TestUserDTO_ToEntity_InvalidRole(t *testing.T) {
	t.Parallel()

	d := &dto.UserDTO{
		ID:        uuid.New(),
		Email:     "bad@example.com",
		Password:  "hashed",
		FirstName: "Bad",
		LastName:  "Role",
		Role:      "invalid_role",
		PhotoID:   sql.Null[uuid.UUID]{Valid: false},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err := d.ToEntity()
	if err == nil {
		t.Fatal("expected error for invalid role")
	}
}

// ---- BookingDTO tests ----

func TestBookingDTO_RoundTrip(t *testing.T) {
	t.Parallel()

	now := time.Now().Truncate(time.Millisecond).UTC()
	start := now.Add(time.Hour)
	end := now.Add(3 * time.Hour)

	original := &aggregate.Booking{
		ID:         entity.BookingID(uuid.New()),
		ParkingID:  entity.ParkingID(uuid.New()),
		UserID:     entity.UserID(uuid.New()),
		Status:     entity.BookingStatusPending,
		StartTime:  start,
		EndTime:    end,
		TotalPrice: 42.50,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	d := dto.FromBookingEntity(original)

	got, err := d.ToEntity()
	if err != nil {
		t.Fatalf("ToEntity: %v", err)
	}

	if got.ID != original.ID {
		t.Errorf("ID mismatch: want %v got %v", original.ID, got.ID)
	}
	if got.ParkingID != original.ParkingID {
		t.Errorf("ParkingID mismatch")
	}
	if got.UserID != original.UserID {
		t.Errorf("UserID mismatch")
	}
	if got.Status != original.Status {
		t.Errorf("Status mismatch: want %v got %v", original.Status, got.Status)
	}
	if got.TotalPrice != original.TotalPrice {
		t.Errorf("TotalPrice mismatch: want %v got %v", original.TotalPrice, got.TotalPrice)
	}
}

// ---- ReviewDTO tests ----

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
		Perks: entity.ParkingPerks{
			EasyAccess:      true,
			Safe:            false,
			AccurateListing: true,
			GreatHost:       false,
			Clean:           true,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	d := dto.FromReviewEntity(original)

	got, err := d.ToEntity()
	if err != nil {
		t.Fatalf("ToEntity: %v", err)
	}

	if got.ID != original.ID {
		t.Errorf("ID mismatch: want %v got %v", original.ID, got.ID)
	}
	if got.ParkingID != original.ParkingID {
		t.Errorf("ParkingID mismatch")
	}
	if got.UserID != original.UserID {
		t.Errorf("UserID mismatch")
	}
	if got.Rating != original.Rating {
		t.Errorf("Rating mismatch: want %v got %v", original.Rating, got.Rating)
	}
	if got.Description == nil || *got.Description != desc {
		t.Errorf("Description mismatch: want %v got %v", desc, got.Description)
	}
	if got.Perks.EasyAccess != original.Perks.EasyAccess {
		t.Errorf("Perks.EasyAccess mismatch")
	}
	if got.Perks.Clean != original.Perks.Clean {
		t.Errorf("Perks.Clean mismatch")
	}
}

func TestReviewDTO_NilDescription(t *testing.T) {
	t.Parallel()

	now := time.Now().Truncate(time.Millisecond).UTC()

	original := &aggregate.Review{
		ID:          entity.ReviewID(uuid.New()),
		ParkingID:   entity.ParkingID(uuid.New()),
		UserID:      entity.UserID(uuid.New()),
		Rating:      3,
		Description: nil,
		Perks:       entity.ParkingPerks{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	d := dto.FromReviewEntity(original)
	if d.ReviewText != nil {
		t.Errorf("expected nil ReviewText, got %v", d.ReviewText)
	}

	got, err := d.ToEntity()
	if err != nil {
		t.Fatalf("ToEntity: %v", err)
	}
	if got.Description != nil {
		t.Errorf("expected nil Description, got %v", got.Description)
	}
}
