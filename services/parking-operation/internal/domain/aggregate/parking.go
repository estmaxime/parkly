package aggregate

import (
	"fmt"
	"time"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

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
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// NewParking returns a validated listing of ownerID with a new id.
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

// UpdateTitle sets the title.
func (p *Parking) UpdateTitle(title string) error {
	p.Title = title
	p.UpdatedAt = time.Now()

	return p.validate()
}

// UpdateDescription sets the description.
func (p *Parking) UpdateDescription(description string) {
	p.Description = &description
	p.UpdatedAt = time.Now()
}

// UpdateLocation replaces the location.
func (p *Parking) UpdateLocation(location *entity.Location) {
	p.Location = location
	p.UpdatedAt = time.Now()
}

// UpdateSpotType sets the spot type.
func (p *Parking) UpdateSpotType(spotType entity.SpotType) error {
	p.SpotType = spotType
	p.UpdatedAt = time.Now()

	return p.validate()
}

// UpdateMaxVehicleSize sets the largest vehicle that fits.
func (p *Parking) UpdateMaxVehicleSize(maxVehicleSize entity.VehicleSize) error {
	p.MaxVehicleSize = maxVehicleSize
	p.UpdatedAt = time.Now()

	return p.validate()
}

// UpdateRate replaces the pricing.
func (p *Parking) UpdateRate(rate *entity.ParkingRate) {
	p.Rate = *rate
	p.UpdatedAt = time.Now()
}

// UpdateAccessRules replaces the access rules.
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
