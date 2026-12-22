package entity_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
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
