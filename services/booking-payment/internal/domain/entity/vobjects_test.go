package entity_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/errs"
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
			name: "booking",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := entity.NewBookingIDFromString(value)

				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return entity.NewBookingID().UUID() },
		},
	}

	for _, testCase := range testCases {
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
}
