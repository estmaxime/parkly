package aggregates

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"time"
)

// TODO: implement rating + total bookings in application layer

type ParkingOpt func(*Parking)

func WithDescription(description string) ParkingOpt {
	return func(p *Parking) {
		p.Description = &description
	}
}

// Parking represents a rentable parking spot listed by an owner.
type Parking struct {
	ID             entities.ParkingID
	OwnerID        entities.UserID
	Title          string
	Description    *string
	Location       *entities.Location
	SpotType       entities.SpotType
	MaxVehicleSize entities.VehicleSize
	Rate           entities.ParkingRate
	//Rating                    *float64
	//TotalBookings int
	Rules     *entities.AccessRules
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewParking(
	ownerID entities.UserID,
	title string,
	spotType entities.SpotType,
	maxVehicleSize entities.VehicleSize,
	location *entities.Location,
	rules *entities.AccessRules,
	rate *entities.ParkingRate,
	opts ...ParkingOpt,
) (*Parking, error) {
	const op = "aggregates.NewParking"
	p := &Parking{
		ID:             entities.NewParkingID(),
		OwnerID:        ownerID,
		Title:          title,
		SpotType:       spotType,
		MaxVehicleSize: maxVehicleSize,
		Location:       location,
		Rules:          rules,
		Rate:           *rate,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	for _, opt := range opts {
		opt(p)
	}

	if err := p.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return p, nil
}

func (p *Parking) UpdateTitle(title string) error {
	p.Title = title
	p.UpdatedAt = time.Now()
	return p.validate()
}

func (p *Parking) UpdateDescription(description string) {
	p.Description = &description
	p.UpdatedAt = time.Now()
}

func (p *Parking) UpdateLocation(location *entities.Location) {
	p.Location = location
	p.UpdatedAt = time.Now()
}

func (p *Parking) UpdateSpotType(spotType entities.SpotType) error {
	p.SpotType = spotType
	p.UpdatedAt = time.Now()
	return p.validate()
}

func (p *Parking) UpdateMaxVehicleSize(maxVehicleSize entities.VehicleSize) error {
	p.MaxVehicleSize = maxVehicleSize
	p.UpdatedAt = time.Now()
	return p.validate()
}

func (p *Parking) UpdateRate(rate *entities.ParkingRate) {
	p.Rate = *rate
	p.UpdatedAt = time.Now()
}

func (p *Parking) UpdateAccessRules(rules *entities.AccessRules) {
	p.Rules = rules
	p.UpdatedAt = time.Now()
}

func (p *Parking) validate() error {
	if p.Title == "" {
		return errs.ErrInvalidParkingTitle
	}
	if p.SpotType == "" {
		return errs.ErrInvalidParkingSpotType
	}
	if p.MaxVehicleSize == "" {
		return errs.ErrInvalidParkingMaxVehicleSize
	}
	return nil
}
