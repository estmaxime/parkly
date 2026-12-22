package entity_test

import (
	"errors"
	"testing"

	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/estmaxime/parkly/internal/domain/errs"
	"github.com/google/uuid"
)

func TestValueObjectIDs_ParseAndString(t *testing.T) {
	t.Parallel()
	raw := uuid.New()
	rawString := raw.String()
	testCases := []struct {
		name      string
		parse     func(string) (string, uuid.UUID, error)
		generated func() uuid.UUID
	}{
		{
			name: "user",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := entity.NewUserIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return entity.NewUserID().UUID() },
		},
		{
			name: "parking",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := entity.NewParkingIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return entity.NewParkingID().UUID() },
		},
		{
			name: "review",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := entity.NewReviewIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return entity.NewReviewID().UUID() },
		},
		{
			name: "booking",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := entity.NewBookingIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return entity.NewBookingID().UUID() },
		},
		{
			name: "conversation",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := entity.NewConversationIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return entity.NewConversationID().UUID() },
		},
		{
			name: "message",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := entity.NewMessageIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return entity.NewMessageID().UUID() },
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			stringID, parsedUUID, err := testCase.parse(rawString)
			if err != nil {
				t.Fatalf("parse valid id: %v", err)
			}
			if stringID != rawString || parsedUUID != raw {
				t.Fatalf("unexpected parsed id: string=%s uuid=%s", stringID, parsedUUID)
			}

			if generated := testCase.generated(); generated.Version() != 7 {
				t.Fatalf("generated id %s is not a UUIDv7", generated)
			}
			if _, _, err = testCase.parse("bad"); err == nil {
				t.Fatal("expected parse error for invalid uuid")
			}
		})
	}
}

func TestEnums_FromString(t *testing.T) {
	t.Parallel()
	t.Run("user roles", func(t *testing.T) {
		t.Parallel()
		testCases := []struct {
			value   string
			want    entity.UserRole
			wantErr error
		}{
			{value: "admin", want: entity.AdminRole},
			{value: "normal_user", want: entity.UserRoleRegular},
			{value: "parking_owner", want: entity.OwnerRole},
			{value: "bad", wantErr: errs.ErrInvalidUserRole},
		}
		for _, testCase := range testCases {
			got, err := entity.NewUserRoleFromString(testCase.value)
			if !errors.Is(err, testCase.wantErr) || got != testCase.want {
				t.Fatalf("value %q: expected (%s, %v), got (%s, %v)", testCase.value, testCase.want, testCase.wantErr, got, err)
			}
			if testCase.wantErr == nil && got.String() != testCase.value {
				t.Fatalf("unexpected String result: %s", got.String())
			}
		}
	})

	t.Run("booking statuses", func(t *testing.T) {
		t.Parallel()
		testCases := []struct {
			value   string
			want    entity.BookingStatus
			wantErr error
		}{
			{value: "pending", want: entity.BookingStatusPending},
			{value: "active", want: entity.BookingStatusActive},
			{value: "completed", want: entity.BookingStatusCompleted},
			{value: "cancelled", want: entity.BookingStatusCancelled},
			{value: "rejected", want: entity.BookingStatusRejected},
			{value: "bad", wantErr: errs.ErrInvalidBookingStatus},
		}
		for _, testCase := range testCases {
			got, err := entity.NewBookingStatusFromString(testCase.value)
			if !errors.Is(err, testCase.wantErr) || got != testCase.want {
				t.Fatalf("value %q: expected (%s, %v), got (%s, %v)", testCase.value, testCase.want, testCase.wantErr, got, err)
			}
		}
	})

	t.Run("spot types and vehicle sizes", func(t *testing.T) {
		t.Parallel()
		for _, value := range []string{"driveway", "garage", "street", "electric_vehicle"} {
			got, err := entity.NewSpotTypeFromString(value)
			if err != nil || got.String() != value {
				t.Fatalf("spot type %q: got %s err=%v", value, got, err)
			}
		}
		if _, err := entity.NewSpotTypeFromString("bad"); !errors.Is(err, errs.ErrInvalidParkingSpotType) {
			t.Fatalf("expected invalid spot type error, got %v", err)
		}
		for _, value := range []string{"compact", "suv", "van"} {
			got, err := entity.NewVehicleSizeFromString(value)
			if err != nil || got.String() != value {
				t.Fatalf("vehicle size %q: got %s err=%v", value, got, err)
			}
		}
		if _, err := entity.NewVehicleSizeFromString("bad"); !errors.Is(err, errs.ErrInvalidParkingMaxVehicleSize) {
			t.Fatalf("expected invalid vehicle size error, got %v", err)
		}
	})
}

func TestBookingStatus_CanTransitionTo(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		from entity.BookingStatus
		to   entity.BookingStatus
		want bool
	}{
		{name: "pending to active", from: entity.BookingStatusPending, to: entity.BookingStatusActive, want: true},
		{name: "pending to cancelled", from: entity.BookingStatusPending, to: entity.BookingStatusCancelled, want: true},
		{name: "pending to rejected", from: entity.BookingStatusPending, to: entity.BookingStatusRejected, want: true},
		{name: "active to completed", from: entity.BookingStatusActive, to: entity.BookingStatusCompleted, want: true},
		{name: "active to cancelled", from: entity.BookingStatusActive, to: entity.BookingStatusCancelled, want: true},
		{name: "completed terminal", from: entity.BookingStatusCompleted, to: entity.BookingStatusActive},
		{name: "cancelled terminal", from: entity.BookingStatusCancelled, to: entity.BookingStatusActive},
		{name: "rejected terminal", from: entity.BookingStatusRejected, to: entity.BookingStatusActive},
		{name: "unknown", from: entity.BookingStatus("unknown"), to: entity.BookingStatusActive},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.from.CanTransitionTo(testCase.to); got != testCase.want {
				t.Fatalf("expected %v, got %v", testCase.want, got)
			}
		})
	}
}
