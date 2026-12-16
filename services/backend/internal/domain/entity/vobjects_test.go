package entity_test

import (
	"errors"
	"testing"

	"github.com/PureTeamLead/parkly/internal/domain/errs"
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
				id, err := NewUserIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return NewUserID().UUID() },
		},
		{
			name: "parking",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := NewParkingIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return NewParkingID().UUID() },
		},
		{
			name: "review",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := NewReviewIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return NewReviewID().UUID() },
		},
		{
			name: "booking",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := NewBookingIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return NewBookingID().UUID() },
		},
		{
			name: "conversation",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := NewConversationIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return NewConversationID().UUID() },
		},
		{
			name: "message",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := NewMessageIDFromString(value)
				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return NewMessageID().UUID() },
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
			if generated := testCase.generated(); generated == uuid.Nil {
				t.Fatal("expected generated id")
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
			want    UserRole
			wantErr error
		}{
			{value: "admin", want: AdminRole},
			{value: "normal_user", want: UserRoleRegular},
			{value: "parking_owner", want: OwnerRole},
			{value: "bad", wantErr: errs.ErrInvalidUserRole},
		}
		for _, testCase := range testCases {
			got, err := NewUserRoleFromString(testCase.value)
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
			want    BookingStatus
			wantErr error
		}{
			{value: "pending", want: BookingStatusPending},
			{value: "active", want: BookingStatusActive},
			{value: "completed", want: BookingStatusCompleted},
			{value: "cancelled", want: BookingStatusCancelled},
			{value: "rejected", want: BookingStatusRejected},
			{value: "bad", wantErr: errs.ErrInvalidBookingStatus},
		}
		for _, testCase := range testCases {
			got, err := NewBookingStatusFromString(testCase.value)
			if !errors.Is(err, testCase.wantErr) || got != testCase.want {
				t.Fatalf("value %q: expected (%s, %v), got (%s, %v)", testCase.value, testCase.want, testCase.wantErr, got, err)
			}
		}
	})

	t.Run("spot types and vehicle sizes", func(t *testing.T) {
		t.Parallel()
		for _, value := range []string{"driveway", "garage", "street", "electric_vehicle"} {
			got, err := NewSpotTypeFromString(value)
			if err != nil || got.String() != value {
				t.Fatalf("spot type %q: got %s err=%v", value, got, err)
			}
		}
		if _, err := NewSpotTypeFromString("bad"); !errors.Is(err, errs.ErrInvalidParkingSpotType) {
			t.Fatalf("expected invalid spot type error, got %v", err)
		}
		for _, value := range []string{"compact", "suv", "van"} {
			got, err := NewVehicleSizeFromString(value)
			if err != nil || got.String() != value {
				t.Fatalf("vehicle size %q: got %s err=%v", value, got, err)
			}
		}
		if _, err := NewVehicleSizeFromString("bad"); !errors.Is(err, errs.ErrInvalidParkingMaxVehicleSize) {
			t.Fatalf("expected invalid vehicle size error, got %v", err)
		}
	})
}

func TestBookingStatus_CanTransitionTo(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		from BookingStatus
		to   BookingStatus
		want bool
	}{
		{name: "pending to active", from: BookingStatusPending, to: BookingStatusActive, want: true},
		{name: "pending to cancelled", from: BookingStatusPending, to: BookingStatusCancelled, want: true},
		{name: "pending to rejected", from: BookingStatusPending, to: BookingStatusRejected, want: true},
		{name: "active to completed", from: BookingStatusActive, to: BookingStatusCompleted, want: true},
		{name: "active to cancelled", from: BookingStatusActive, to: BookingStatusCancelled, want: true},
		{name: "completed terminal", from: BookingStatusCompleted, to: BookingStatusActive},
		{name: "cancelled terminal", from: BookingStatusCancelled, to: BookingStatusActive},
		{name: "rejected terminal", from: BookingStatusRejected, to: BookingStatusActive},
		{name: "unknown", from: BookingStatus("unknown"), to: BookingStatusActive},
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
