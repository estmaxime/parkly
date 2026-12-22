package events_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/estmaxime/parkly/services/shared/outbox"
	"github.com/estmaxime/parkly/services/shared/outbox/outboxtest"

	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/events"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
)

func ptr[T any](v T) *T { return &v }

func listing() *aggregate.Parking {
	return &aggregate.Parking{
		ID:             entity.NewParkingID(),
		OwnerID:        entity.UserID(uuid.New()),
		Title:          "Garage",
		Description:    ptr("Near the metro"),
		Location:       &entity.Location{Address: "1 Main St", Latitude: 50.45, Longitude: 30.52},
		SpotType:       entity.SpotTypeElectricVehicle,
		MaxVehicleSize: entity.VehicleSizeSUV,
		Rate:           entity.ParkingRate{HourlyRate: ptr(1.15), DailyRate: nil, MinimumBookingDurationHours: 2},
		Rules: &entity.AccessRules{
			EntryInstructions: ptr("behind the secret gate"), RequiresEntryCode: true, EntryCode: ptr("secret-1234"),
		},
		CreatedAt: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC),
	}
}

// saved returns the key and the event that publish saved.
func saved(
	t *testing.T, publish func(ctx context.Context, p *events.Publisher) error,
) (string, *parkingoperationv1.ListingEvent) {
	t.Helper()

	return outboxtest.Saved[*parkingoperationv1.ListingEvent](t, func(ctx context.Context, store *outbox.Store) error {
		return publish(ctx, events.NewPublisher(store))
	})
}

func TestPublisher_ListingChanged(t *testing.T) {
	t.Parallel()

	t.Run("everything set", func(t *testing.T) {
		t.Parallel()

		p, cover := listing(), uuid.New()

		key, event := saved(t, func(ctx context.Context, pub *events.Publisher) error {
			return pub.ListingChanged(ctx, p, &cover)
		})

		want := &parkingoperationv1.ListingChanged{
			ParkingId: p.ID.String(), OwnerId: p.OwnerID.String(), Title: "Garage", Description: ptr("Near the metro"),
			Location:       &parkingoperationv1.Location{Address: "1 Main St", Latitude: 50.45, Longitude: 30.52},
			SpotType:       parkingoperationv1.SpotType_SPOT_TYPE_ELECTRIC_VEHICLE,
			MaxVehicleSize: parkingoperationv1.VehicleSize_VEHICLE_SIZE_SUV,
			Rate:           &parkingoperationv1.ParkingRate{HourlyRateCents: ptr(int64(115)), MinimumBookingDurationHours: 2},
			CoverPhotoId:   ptr(cover.String()),
			CreatedAt:      timestamppb.New(p.CreatedAt), UpdatedAt: timestamppb.New(p.UpdatedAt),
		}

		if key != p.ID.String() || !proto.Equal(event.GetListingChanged(), want) {
			t.Errorf("key %q, event %v, want %v", key, event, want)
		}

		if text := protojson.Format(event); strings.Contains(text, "secret") {
			t.Errorf("the event gives the access rules away: %s", text)
		}
	})

	t.Run("no photos, no coordinates", func(t *testing.T) {
		t.Parallel()

		p := listing()
		p.Location = nil

		_, event := saved(t, func(ctx context.Context, pub *events.Publisher) error {
			return pub.ListingChanged(ctx, p, nil)
		})

		if got := event.GetListingChanged(); got == nil || got.CoverPhotoId != nil || got.GetLocation() != nil {
			t.Errorf("event = %v, want no cover and no location", event)
		}
	})
}

// Every value the database can hold has its own value in the event.
func TestPublisher_ListingChanged_Enums(t *testing.T) {
	t.Parallel()

	spotTypes := map[entity.SpotType]parkingoperationv1.SpotType{
		entity.SpotTypeDriveway:        parkingoperationv1.SpotType_SPOT_TYPE_DRIVEWAY,
		entity.SpotTypeGarage:          parkingoperationv1.SpotType_SPOT_TYPE_GARAGE,
		entity.SpotTypeStreet:          parkingoperationv1.SpotType_SPOT_TYPE_STREET,
		entity.SpotTypeElectricVehicle: parkingoperationv1.SpotType_SPOT_TYPE_ELECTRIC_VEHICLE,
	}
	sizes := map[entity.VehicleSize]parkingoperationv1.VehicleSize{
		entity.VehicleSizeCompact: parkingoperationv1.VehicleSize_VEHICLE_SIZE_COMPACT,
		entity.VehicleSizeSUV:     parkingoperationv1.VehicleSize_VEHICLE_SIZE_SUV,
		entity.VehicleSizeVan:     parkingoperationv1.VehicleSize_VEHICLE_SIZE_VAN,
	}

	for spotType, wantType := range spotTypes {
		for size, wantSize := range sizes {
			p := listing()
			p.SpotType, p.MaxVehicleSize = spotType, size

			_, event := saved(t, func(ctx context.Context, pub *events.Publisher) error {
				return pub.ListingChanged(ctx, p, nil)
			})

			got := event.GetListingChanged()
			if got.GetSpotType() != wantType || got.GetMaxVehicleSize() != wantSize {
				t.Errorf("%s, %s became %v, %v", spotType, size, got.GetSpotType(), got.GetMaxVehicleSize())
			}
		}
	}
}

func TestPublisher_ListingDeleted(t *testing.T) {
	t.Parallel()

	for reason, want := range map[dto.DeletionReason]parkingoperationv1.ListingDeletionReason{
		dto.DeletedByOwner:     parkingoperationv1.ListingDeletionReason_LISTING_DELETION_REASON_OWNER,
		dto.DeletedByAdmin:     parkingoperationv1.ListingDeletionReason_LISTING_DELETION_REASON_ADMIN,
		dto.DeletedWithAccount: parkingoperationv1.ListingDeletionReason_LISTING_DELETION_REASON_ACCOUNT_DELETED,
	} {
		deleted := dto.DeletedListing{ID: uuid.New(), OwnerID: uuid.New(), Title: "Garage"}

		key, event := saved(t, func(ctx context.Context, pub *events.Publisher) error {
			return pub.ListingDeleted(ctx, deleted, reason)
		})

		got := event.GetListingDeleted()
		if key != deleted.ID.String() || got.GetParkingId() != key || got.GetOwnerId() != deleted.OwnerID.String() ||
			got.GetTitle() != "Garage" || got.GetReason() != want {
			t.Errorf("%s: key %q, event %v", reason, key, event)
		}
	}
}

func TestPublisher_ListingRatingChanged(t *testing.T) {
	t.Parallel()

	parkingID := uuid.New()
	rating := &dto.Rating{
		Average: 4.33, Count: 3, EasyAccess: true, Safe: false, AccurateListing: true, GreatHost: false, Clean: true,
	}

	key, got := outboxtest.Saved[*parkingoperationv1.ListingRatingChanged](t,
		func(ctx context.Context, store *outbox.Store) error {
			return events.NewPublisher(store).ListingRatingChanged(ctx, parkingID, rating)
		})

	want := &parkingoperationv1.ListingRatingChanged{
		ParkingId: parkingID.String(), Average: 4.33, Count: 3,
		EasyAccess: true, Safe: false, AccurateListing: true, GreatHost: false, Clean: true,
	}
	if key != parkingID.String() || !proto.Equal(got, want) {
		t.Errorf("key %q, event %v, want %v", key, got, want)
	}
}
