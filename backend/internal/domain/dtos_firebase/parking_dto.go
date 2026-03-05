package dtos_firebase

import (
	"time"

	"parkly-backend/internal/domain/entities"

	"github.com/google/uuid"
)

// ParkingDTO is the DTO for the Parking entity.
type ParkingDTO struct {
	ID                          string    `firestore:"id"`
	OwnerID                     string    `firestore:"owner_id"`
	Title                       string    `firestore:"title"`
	Description                 *string   `firestore:"description"`
	Address                     *string   `firestore:"address"`
	Latitude                    *float64  `firestore:"latitude"`
	Longitude                   *float64  `firestore:"longitude"`
	SpotType                    string    `firestore:"spot_type"`
	MaxVehicleSize              string    `firestore:"max_vehicle_size"`
	HourlyRate                  *float64  `firestore:"hourly_rate"`
	DailyRate                   *float64  `firestore:"daily_rate"`
	MinimumBookingDurationHours int       `firestore:"minimum_booking_duration_hours"`
	Rating                      *float64  `firestore:"rating"`
	TotalBookings               int       `firestore:"total_bookings"`
	EntryInstructions           *string   `firestore:"entry_instructions"`
	NoOvernightParking          bool      `firestore:"no_overnight_parking"`
	OvernightRemovalTime        *string   `firestore:"overnight_removal_time"`
	RequiresCallBeforeArrival   bool      `firestore:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes    *int64    `firestore:"call_before_arrival_minutes"`
	RequiresEntryCode           bool      `firestore:"requires_entry_code"`
	EntryCode                   *string   `firestore:"entry_code"`
	CreatedAt                   time.Time `firestore:"created_at"`
	UpdatedAt                   time.Time `firestore:"updated_at"`
}

func ParkingDTOFromEntity(p *entities.Parking) *ParkingDTO {
	return &ParkingDTO{
		ID:                          p.ID.String(),
		OwnerID:                     p.OwnerID.String(),
		Title:                       p.Title,
		Description:                 nullStringToPtr(p.Description),
		Address:                     nullStringToPtr(p.Address),
		Latitude:                    nullFloat64ToPtr(p.Latitude),
		Longitude:                   nullFloat64ToPtr(p.Longitude),
		SpotType:                    string(p.SpotType),
		MaxVehicleSize:              string(p.MaxVehicleSize),
		HourlyRate:                  nullFloat64ToPtr(p.HourlyRate),
		DailyRate:                   nullFloat64ToPtr(p.DailyRate),
		MinimumBookingDurationHours: p.MinimumBookingDurationHours,
		Rating:                      nullFloat64ToPtr(p.Rating),
		TotalBookings:               p.TotalBookings,
		EntryInstructions:           nullStringToPtr(p.EntryInstructions),
		NoOvernightParking:          p.NoOvernightParking,
		OvernightRemovalTime:        nullStringToPtr(p.OvernightRemovalTime),
		RequiresCallBeforeArrival:   p.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:    nullInt64ToPtr(p.CallBeforeArrivalMinutes),
		RequiresEntryCode:           p.RequiresEntryCode,
		EntryCode:                   nullStringToPtr(p.EntryCode),
		CreatedAt:                   p.CreatedAt,
		UpdatedAt:                   p.UpdatedAt,
	}
}

func (d *ParkingDTO) ToEntity() (*entities.Parking, error) {
	id, err := uuid.Parse(d.ID)
	if err != nil {
		return nil, err
	}
	ownerID, err := uuid.Parse(d.OwnerID)
	if err != nil {
		return nil, err
	}
	return &entities.Parking{
		ID:                          id,
		OwnerID:                     ownerID,
		Title:                       d.Title,
		Description:                 ptrToNullString(d.Description),
		Address:                     ptrToNullString(d.Address),
		Latitude:                    ptrToNullFloat64(d.Latitude),
		Longitude:                   ptrToNullFloat64(d.Longitude),
		SpotType:                    entities.SpotType(d.SpotType),
		MaxVehicleSize:              entities.VehicleSize(d.MaxVehicleSize),
		HourlyRate:                  ptrToNullFloat64(d.HourlyRate),
		DailyRate:                   ptrToNullFloat64(d.DailyRate),
		MinimumBookingDurationHours: d.MinimumBookingDurationHours,
		Rating:                      ptrToNullFloat64(d.Rating),
		TotalBookings:               d.TotalBookings,
		EntryInstructions:           ptrToNullString(d.EntryInstructions),
		NoOvernightParking:          d.NoOvernightParking,
		OvernightRemovalTime:        ptrToNullString(d.OvernightRemovalTime),
		RequiresCallBeforeArrival:   d.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:    ptrToNullInt64(d.CallBeforeArrivalMinutes),
		RequiresEntryCode:           d.RequiresEntryCode,
		EntryCode:                   ptrToNullString(d.EntryCode),
		CreatedAt:                   d.CreatedAt,
		UpdatedAt:                   d.UpdatedAt,
	}, nil
}
