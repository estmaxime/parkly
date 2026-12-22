package handler

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/kafka"

	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"

	"github.com/estmaxime/parkly/services/find-parking/internal/domain/entity"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
)

const centsPerUnit = 100

// errUnknownValue is an enum value this service doesn't know, because the sender is newer.
// The index can't hold it, so the event waits on the dead-letter topic until this service is updated.
var errUnknownValue = errors.New("unknown value")

// toListing reads a listing out of its event. Its errors are permanent.
func toListing(event *parkingoperationv1.ListingChanged) (dto.Listing, error) {
	id, err := kafka.ParseID("parking_id", event.GetParkingId())
	if err != nil {
		return dto.Listing{}, err
	}

	coverPhotoID, err := toCoverPhotoID(event)
	if err != nil {
		return dto.Listing{}, err
	}

	spotType, err := toSpotType(event.GetSpotType())
	if err != nil {
		return dto.Listing{}, err
	}

	vehicleSize, err := toVehicleSize(event.GetMaxVehicleSize())
	if err != nil {
		return dto.Listing{}, err
	}

	return dto.Listing{
		ID:          id,
		Title:       event.GetTitle(),
		Description: event.Description,
		Location: entity.Location{
			Address:   event.GetLocation().GetAddress(),
			Latitude:  event.GetLocation().GetLatitude(),
			Longitude: event.GetLocation().GetLongitude(),
		},
		SpotType:       spotType,
		MaxVehicleSize: vehicleSize,
		Rate:           toRate(event.GetRate()),
		CoverPhotoID:   coverPhotoID,
		CreatedAt:      event.GetCreatedAt().AsTime(),
		UpdatedAt:      event.GetUpdatedAt().AsTime(),
	}, nil
}

// toCoverPhotoID returns nil for a listing without photos.
func toCoverPhotoID(event *parkingoperationv1.ListingChanged) (*uuid.UUID, error) {
	if event.CoverPhotoId == nil {
		return nil, nil //nolint:nilnil // no photo isn't an error
	}

	id, err := kafka.ParseID("cover_photo_id", event.GetCoverPhotoId())
	if err != nil {
		return nil, err
	}

	return &id, nil
}

func toRate(rate *parkingoperationv1.ParkingRate) entity.ParkingRate {
	if rate == nil {
		return entity.ParkingRate{} // the index refuses it
	}

	return entity.ParkingRate{
		HourlyRate:                  toUnits(rate.HourlyRateCents),
		DailyRate:                   toUnits(rate.DailyRateCents),
		MinimumBookingDurationHours: int(rate.GetMinimumBookingDurationHours()),
	}
}

func toSpotType(s parkingoperationv1.SpotType) (entity.SpotType, error) {
	switch s {
	case parkingoperationv1.SpotType_SPOT_TYPE_DRIVEWAY:
		return entity.SpotTypeDriveway, nil
	case parkingoperationv1.SpotType_SPOT_TYPE_GARAGE:
		return entity.SpotTypeGarage, nil
	case parkingoperationv1.SpotType_SPOT_TYPE_STREET:
		return entity.SpotTypeStreet, nil
	case parkingoperationv1.SpotType_SPOT_TYPE_ELECTRIC_VEHICLE:
		return entity.SpotTypeElectricVehicle, nil
	default:
		return "", kafka.Permanent(fmt.Errorf("spot_type %d: %w", s, errUnknownValue))
	}
}

func toVehicleSize(v parkingoperationv1.VehicleSize) (entity.VehicleSize, error) {
	switch v {
	case parkingoperationv1.VehicleSize_VEHICLE_SIZE_COMPACT:
		return entity.VehicleSizeCompact, nil
	case parkingoperationv1.VehicleSize_VEHICLE_SIZE_SUV:
		return entity.VehicleSizeSUV, nil
	case parkingoperationv1.VehicleSize_VEHICLE_SIZE_VAN:
		return entity.VehicleSizeVan, nil
	default:
		return "", kafka.Permanent(fmt.Errorf("max_vehicle_size %d: %w", v, errUnknownValue))
	}
}

// toUnits returns an amount in cents as the decimal rate the index holds, or nil for none.
func toUnits(cents *int64) *float64 {
	if cents == nil {
		return nil
	}

	units := float64(*cents) / centsPerUnit

	return &units
}
