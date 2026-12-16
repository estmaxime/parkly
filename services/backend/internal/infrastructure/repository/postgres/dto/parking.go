package dto

import (
	"database/sql"
	"fmt"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type Parking struct {
	ID                          uuid.UUID           `db:"id"`
	OwnerID                     uuid.UUID           `db:"owner_id"`
	OwnerFirstName              sql.NullString      `db:"owner_first_name"`
	OwnerLastName               sql.NullString      `db:"owner_last_name"`
	OwnerPhotoID                sql.Null[uuid.UUID] `db:"owner_photo_id"`
	Title                       string              `db:"title"`
	Description                 sql.NullString      `db:"description"`
	Address                     sql.NullString      `db:"address"`
	Latitude                    sql.NullFloat64     `db:"latitude"`
	Longitude                   sql.NullFloat64     `db:"longitude"`
	SpotType                    string              `db:"spot_type"`
	MaxVehicleSize              string              `db:"max_vehicle_size"`
	HourlyRate                  sql.NullFloat64     `db:"hourly_rate"`
	DailyRate                   sql.NullFloat64     `db:"daily_rate"`
	MinimumBookingDurationHours int                 `db:"minimum_booking_duration_hours"`
	TotalBookings               int                 `db:"total_bookings"`
	RatingAvg                   float64             `db:"rating_avg"`
	RatingCount                 int                 `db:"rating_count"`
	EntryInstructions           sql.NullString      `db:"entry_instructions"`
	NoOvernightParking          bool                `db:"no_overnight_parking"`
	OvernightRemovalTime        *time.Time          `db:"overnight_removal_time"`
	RequiresCallBeforeArrival   bool                `db:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes    sql.NullInt64       `db:"call_before_arrival_minutes"`
	RequiresEntryCode           bool                `db:"requires_entry_code"`
	EntryCode                   sql.NullString      `db:"entry_code"`
	CreatedAt                   time.Time           `db:"created_at"`
	UpdatedAt                   time.Time           `db:"updated_at"`
}

func (p *Parking) Values() []any {
	return []any{
		p.ID, p.OwnerID, p.Title, p.Description, p.Address, p.Latitude, p.Longitude,
		p.SpotType, p.MaxVehicleSize, p.HourlyRate, p.DailyRate, p.MinimumBookingDurationHours,
		p.EntryInstructions, p.NoOvernightParking, p.OvernightRemovalTime,
		p.RequiresCallBeforeArrival, p.CallBeforeArrivalMinutes, p.RequiresEntryCode, p.EntryCode,
		p.CreatedAt, p.UpdatedAt,
	}
}

func ParkingFromApplication(p *appdto.Parking) (*Parking, error) {
	if p.Parking == nil {
		return nil, fmt.Errorf("parking is nil")
	}

	if p.Parking.Location == nil {
		return nil, fmt.Errorf("parking location is nil")
	}

	return &Parking{
		ID:                          p.Parking.ID.UUID(),
		OwnerID:                     p.Parking.OwnerID.UUID(),
		Title:                       p.Parking.Title,
		Description:                 stringPtrToNullString(p.Parking.Description),
		SpotType:                    string(p.Parking.SpotType),
		MaxVehicleSize:              string(p.Parking.MaxVehicleSize),
		HourlyRate:                  float64PtrToNullFloat64(p.Parking.Rate.HourlyRate),
		DailyRate:                   float64PtrToNullFloat64(p.Parking.Rate.DailyRate),
		MinimumBookingDurationHours: p.Parking.Rate.MinimumBookingDurationHours,
		TotalBookings:               p.Stats.TotalBookings,
		RatingAvg:                   p.Stats.RatingAvg,
		RatingCount:                 p.Stats.RatingCount,
		EntryInstructions:           stringPtrToNullString(p.Parking.Rules.EntryInstructions),
		NoOvernightParking:          p.Parking.Rules.NoOvernightParking,
		OvernightRemovalTime:        p.Parking.Rules.OvernightRemovalTime,
		RequiresCallBeforeArrival:   p.Parking.Rules.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:    intPtrToNullInt64(p.Parking.Rules.CallBeforeArrivalMinutes),
		RequiresEntryCode:           p.Parking.Rules.RequiresEntryCode,
		EntryCode:                   stringPtrToNullString(p.Parking.Rules.EntryCode),
		Latitude:                    float64PtrToNullFloat64(&p.Parking.Location.Latitude),
		Longitude:                   float64PtrToNullFloat64(&p.Parking.Location.Longitude),
		Address:                     stringPtrToNullString(&p.Parking.Location.Address),
		CreatedAt:                   p.Parking.CreatedAt,
		UpdatedAt:                   p.Parking.UpdatedAt,
	}, nil
}

func ParkingFromEntity(p *aggregate.Parking) *Parking {
	d := &Parking{
		ID:                          p.ID.UUID(),
		OwnerID:                     p.OwnerID.UUID(),
		Title:                       p.Title,
		Description:                 stringPtrToNullString(p.Description),
		SpotType:                    string(p.SpotType),
		MaxVehicleSize:              string(p.MaxVehicleSize),
		HourlyRate:                  float64PtrToNullFloat64(p.Rate.HourlyRate),
		DailyRate:                   float64PtrToNullFloat64(p.Rate.DailyRate),
		MinimumBookingDurationHours: p.Rate.MinimumBookingDurationHours,
		CreatedAt:                   p.CreatedAt,
		UpdatedAt:                   p.UpdatedAt,
	}

	if p.Location != nil {
		d.Address = sql.NullString{String: p.Location.Address, Valid: p.Location.Address != ""}
		d.Latitude = sql.NullFloat64{Float64: p.Location.Latitude, Valid: true}
		d.Longitude = sql.NullFloat64{Float64: p.Location.Longitude, Valid: true}
	}

	if p.Rules != nil {
		d.EntryInstructions = stringPtrToNullString(p.Rules.EntryInstructions)
		d.NoOvernightParking = p.Rules.NoOvernightParking
		d.OvernightRemovalTime = p.Rules.OvernightRemovalTime
		d.RequiresCallBeforeArrival = p.Rules.RequiresCallBeforeArrival
		d.CallBeforeArrivalMinutes = intPtrToNullInt64(p.Rules.CallBeforeArrivalMinutes)
		d.RequiresEntryCode = p.Rules.RequiresEntryCode
		d.EntryCode = stringPtrToNullString(p.Rules.EntryCode)
	}

	return d
}

func (p *Parking) ToApplication() *appdto.Parking {
	parking := &appdto.Parking{
		Parking: p.ToEntity(),
		Stats: &appdto.ParkingStats{
			TotalBookings: p.TotalBookings,
			RatingAvg:     p.RatingAvg,
			RatingCount:   p.RatingCount,
		},
	}

	if p.OwnerFirstName.Valid || p.OwnerLastName.Valid || p.OwnerPhotoID.Valid {
		parking.Owner = &appdto.ParkingOwner{
			ID:        p.OwnerID,
			Firstname: p.OwnerFirstName.String,
			Lastname:  p.OwnerLastName.String,
			PhotoID:   nullUUIDToPtr(p.OwnerPhotoID),
		}
	}

	return parking
}

func (p *Parking) ToEntity() *aggregate.Parking {
	var loc *entity.Location
	if p.Address.Valid || p.Latitude.Valid || p.Longitude.Valid {
		l := entity.Location{
			Address:   p.Address.String,
			Latitude:  p.Latitude.Float64,
			Longitude: p.Longitude.Float64,
		}
		loc = &l
	}

	rules := &entity.AccessRules{
		EntryInstructions:         nullStringToPtr(p.EntryInstructions),
		NoOvernightParking:        p.NoOvernightParking,
		OvernightRemovalTime:      p.OvernightRemovalTime,
		RequiresCallBeforeArrival: p.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:  nullInt64ToIntPtr(p.CallBeforeArrivalMinutes),
		RequiresEntryCode:         p.RequiresEntryCode,
		EntryCode:                 nullStringToPtr(p.EntryCode),
	}

	return &aggregate.Parking{
		ID:             entity.ParkingID(p.ID),
		OwnerID:        entity.UserID(p.OwnerID),
		Title:          p.Title,
		Description:    nullStringToPtr(p.Description),
		Location:       loc,
		SpotType:       entity.SpotType(p.SpotType),
		MaxVehicleSize: entity.VehicleSize(p.MaxVehicleSize),
		Rate: entity.ParkingRate{
			HourlyRate:                  nullFloat64ToPtr(p.HourlyRate),
			DailyRate:                   nullFloat64ToPtr(p.DailyRate),
			MinimumBookingDurationHours: p.MinimumBookingDurationHours,
		},
		Rules:     rules,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}
