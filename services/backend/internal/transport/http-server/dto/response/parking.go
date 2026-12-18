package response

import (
	"time"

	"github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
)

type ParkingResponse struct {
	ID                          string                `json:"id"`
	OwnerID                     string                `json:"owner_id"`
	Owner                       *ParkingOwnerResponse `json:"owner,omitempty"`
	Title                       string                `json:"title"`
	Description                 *string               `json:"description,omitempty"`
	Address                     *string               `json:"address,omitempty"`
	Latitude                    *float64              `json:"latitude,omitempty"`
	Longitude                   *float64              `json:"longitude,omitempty"`
	SpotType                    string                `json:"spot_type"`
	MaxVehicleSize              string                `json:"max_vehicle_size"`
	HourlyRate                  *float64              `json:"hourly_rate,omitempty"`
	DailyRate                   *float64              `json:"daily_rate,omitempty"`
	MinimumBookingDurationHours int                   `json:"minimum_booking_duration_hours"`
	Rating                      *float64              `json:"rating,omitempty"`
	RatingCount                 *int                  `json:"rating_count,omitempty"`
	TotalBookings               int                   `json:"total_bookings"`
	EntryInstructions           *string               `json:"entry_instructions,omitempty"`
	NoOvernightParking          bool                  `json:"no_overnight_parking"`
	OvernightRemovalTime        *string               `json:"overnight_removal_time,omitempty"`
	RequiresCallBeforeArrival   bool                  `json:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes    *int64                `json:"call_before_arrival_minutes,omitempty"`
	RequiresEntryCode           bool                  `json:"requires_entry_code"`
	EntryCode                   *string               `json:"entry_code,omitempty"`
	PhotoIDs                    []string              `json:"photo_ids"`
	CreatedAt                   string                `json:"created_at"`
	UpdatedAt                   string                `json:"updated_at"`
}

type ParkingOwnerResponse struct {
	ID        string  `json:"id"`
	Firstname string  `json:"firstname"`
	Lastname  string  `json:"lastname"`
	PhotoID   *string `json:"photo_id,omitempty"`
}

func ParkingFromEntity(p *aggregate.Parking) ParkingResponse {
	pr := ParkingResponse{
		ID:                          p.ID.String(),
		OwnerID:                     p.OwnerID.String(),
		Title:                       p.Title,
		Description:                 p.Description,
		SpotType:                    string(p.SpotType),
		MaxVehicleSize:              string(p.MaxVehicleSize),
		HourlyRate:                  p.Rate.HourlyRate,
		DailyRate:                   p.Rate.DailyRate,
		MinimumBookingDurationHours: p.Rate.MinimumBookingDurationHours,
		PhotoIDs:                    []string{},
		CreatedAt:                   p.CreatedAt.Format(time.RFC3339),
		UpdatedAt:                   p.UpdatedAt.Format(time.RFC3339),
	}

	if p.Location != nil {
		addr := p.Location.Address
		lat := p.Location.Latitude
		lng := p.Location.Longitude
		pr.Address = &addr
		pr.Latitude = &lat
		pr.Longitude = &lng
	}

	if p.Rules != nil {
		pr.EntryInstructions = p.Rules.EntryInstructions
		pr.NoOvernightParking = p.Rules.NoOvernightParking
		if p.Rules.OvernightRemovalTime != nil {
			t := p.Rules.OvernightRemovalTime.Format(time.TimeOnly)
			pr.OvernightRemovalTime = &t
		}
		pr.RequiresCallBeforeArrival = p.Rules.RequiresCallBeforeArrival
		if p.Rules.CallBeforeArrivalMinutes != nil {
			v := int64(*p.Rules.CallBeforeArrivalMinutes)
			pr.CallBeforeArrivalMinutes = &v
		}
		pr.RequiresEntryCode = p.Rules.RequiresEntryCode
		pr.EntryCode = p.Rules.EntryCode
	}

	return pr
}

func ParkingFromApplication(p *dto.Parking) ParkingResponse {
	pr := ParkingFromEntity(p.Parking)

	if p.Owner != nil {
		pr.Owner = ParkingOwnerFromApplication(p.Owner)
	}

	if p.Stats != nil {
		pr.Rating = &p.Stats.RatingAvg
		pr.RatingCount = &p.Stats.RatingCount
		pr.TotalBookings = p.Stats.TotalBookings
	}

	pr.PhotoIDs = make([]string, 0, len(p.PhotoIDs))
	for _, id := range p.PhotoIDs {
		pr.PhotoIDs = append(pr.PhotoIDs, id.String())
	}

	return pr
}

// PublicParkingFromApplication builds the response for the public, unauthenticated
// parking detail endpoint. It leaves out the entry code, which only the owner may see
// (drivers get it from their booking).
func PublicParkingFromApplication(p *dto.Parking) ParkingResponse {
	pr := ParkingFromApplication(p)
	pr.EntryCode = nil

	return pr
}

func ParkingOwnerFromApplication(owner *dto.ParkingOwner) *ParkingOwnerResponse {
	if owner == nil {
		return nil
	}

	var photoID *string
	if owner.PhotoID != nil {
		value := owner.PhotoID.String()
		photoID = &value
	}

	return &ParkingOwnerResponse{
		ID:        owner.ID.String(),
		Firstname: owner.Firstname,
		Lastname:  owner.Lastname,
		PhotoID:   photoID,
	}
}

func BulkParkingFromApplication(parkings []*dto.Parking) []ParkingResponse {
	resp := make([]ParkingResponse, 0, len(parkings))
	for _, parking := range parkings {
		resp = append(resp, ParkingFromApplication(parking))
	}
	return resp
}
