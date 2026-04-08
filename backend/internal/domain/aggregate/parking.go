package aggregate

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"time"
)

// TODO: implement rating + total bookings in application layer

// Parking represents a rentable parking spot listed by an owner.
type Parking struct {
	ID             entity.ParkingID
	OwnerID        entity.UserID
	Title          string
	Description    *string
	Location       *entity.Location
	SpotType       entity.SpotType
	MaxVehicleSize entity.VehicleSize
	Rate           entity.ParkingRate
	Rules          *entity.AccessRules
	PublishedAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewParking(
	ownerID entity.UserID,
	title string,
	description *string,
	spotType entity.SpotType,
	maxVehicleSize entity.VehicleSize,
	location *entity.Location,
	rules *entity.AccessRules,
	rate *entity.ParkingRate,
) (*Parking, error) {
	const op = "aggregates.NewParking"
	p := &Parking{
		ID:             entity.NewParkingID(),
		OwnerID:        ownerID,
		Title:          title,
		Description:    description,
		SpotType:       spotType,
		MaxVehicleSize: maxVehicleSize,
		Location:       location,
		Rules:          rules,
		Rate:           *rate,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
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

func (p *Parking) UpdateLocation(location *entity.Location) {
	p.Location = location
	p.UpdatedAt = time.Now()
}

func (p *Parking) UpdateSpotType(spotType entity.SpotType) error {
	p.SpotType = spotType
	p.UpdatedAt = time.Now()
	return p.validate()
}

func (p *Parking) UpdateMaxVehicleSize(maxVehicleSize entity.VehicleSize) error {
	p.MaxVehicleSize = maxVehicleSize
	p.UpdatedAt = time.Now()
	return p.validate()
}

func (p *Parking) UpdateRate(rate *entity.ParkingRate) {
	p.Rate = *rate
	p.UpdatedAt = time.Now()
}

func (p *Parking) UpdateAccessRules(rules *entity.AccessRules) {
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
