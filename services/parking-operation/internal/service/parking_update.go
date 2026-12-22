package service

import (
	"errors"
	"time"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
)

// timeOfDayLayout is the HH:MM format of an overnight removal time.
const timeOfDayLayout = "15:04"

var errEmptyTitle = errors.New("title must not be empty")

// applyListingUpdate merges a partial change into p: the details, the
// location (replaced whole), the pricing and the rules (field by field). The
// result is validated as a whole, so a change that only makes sense with
// what is already stored, such as turning on requires_entry_code when the
// code is already set, is accepted.
func applyListingUpdate(p *aggregate.Parking, in dto.UpdateListingInput) error {
	if err := applyDetails(p, in); err != nil {
		return err
	}

	if in.Location != nil {
		location, err := newLocation(*in.Location)
		if err != nil {
			return err
		}

		p.Location = &location
	}

	if in.Pricing != nil {
		if err := applyPricing(p, *in.Pricing); err != nil {
			return err
		}
	}

	if in.Rules != nil {
		if err := applyRules(p, *in.Rules); err != nil {
			return err
		}
	}

	p.UpdatedAt = time.Now()

	return nil
}

func applyDetails(p *aggregate.Parking, in dto.UpdateListingInput) error {
	if in.Title != nil {
		if *in.Title == "" {
			return errs.ErrValidationFailed("title must not be empty", errEmptyTitle)
		}

		p.Title = *in.Title
	}

	if in.Description != nil {
		p.Description = nil

		if *in.Description != "" {
			description := *in.Description
			p.Description = &description
		}
	}

	if in.SpotType != nil {
		spotType, err := entity.NewSpotTypeFromString(*in.SpotType)
		if err != nil {
			return errs.ErrInvalidSpotType("invalid spot type: "+*in.SpotType, err)
		}

		p.SpotType = spotType
	}

	if in.MaxVehicleSize != nil {
		vehicleSize, err := entity.NewVehicleSizeFromString(*in.MaxVehicleSize)
		if err != nil {
			return errs.ErrInvalidVehicleSize("invalid vehicle size: "+*in.MaxVehicleSize, err)
		}

		p.MaxVehicleSize = vehicleSize
	}

	return nil
}

func applyPricing(p *aggregate.Parking, in dto.UpdatePricingInput) error {
	hourly, daily, minimumHours := p.Rate.HourlyRate, p.Rate.DailyRate, p.Rate.MinimumBookingDurationHours

	if in.HourlyRate != nil {
		value := *in.HourlyRate
		hourly = &value
	}

	if in.DailyRate != nil {
		value := *in.DailyRate
		daily = &value
	}

	if in.MinimumBookingDurationHours != nil {
		minimumHours = *in.MinimumBookingDurationHours
	}

	rate, err := entity.NewParkingRates(minimumHours, hourly, daily)
	if err != nil {
		return errs.ErrInvalidParkingPricing("invalid pricing: "+innermost(err), err)
	}

	p.Rate = *rate

	return nil
}

func applyRules(p *aggregate.Parking, in dto.UpdateRulesInput) error {
	current := entity.AccessRules{} //nolint:exhaustruct // a listing without rules starts from all-off
	if p.Rules != nil {
		current = *p.Rules
	}

	removalTime, err := parseRemovalTime(in.OvernightRemovalTime)
	if err != nil {
		return err
	}

	if removalTime != nil {
		current.OvernightRemovalTime = removalTime
	}

	setIfSent(&current.NoOvernightParking, in.NoOvernightParking)
	setIfSent(&current.RequiresCallBeforeArrival, in.RequiresCallBeforeArrival)
	setIfSent(&current.RequiresEntryCode, in.RequiresEntryCode)

	if in.CallBeforeArrivalMinutes != nil {
		minutes := *in.CallBeforeArrivalMinutes
		current.CallBeforeArrivalMinutes = &minutes
	}

	if in.EntryCode != nil {
		code := *in.EntryCode
		current.EntryCode = &code
	}

	if in.EntryInstructions != nil {
		current.EntryInstructions = nil

		if *in.EntryInstructions != "" {
			instructions := *in.EntryInstructions
			current.EntryInstructions = &instructions
		}
	}

	rules, err := entity.NewAccessRules(
		current.NoOvernightParking,
		current.RequiresCallBeforeArrival,
		current.RequiresEntryCode,
		current.EntryInstructions,
		current.CallBeforeArrivalMinutes,
		current.EntryCode,
		current.OvernightRemovalTime,
	)
	if err != nil {
		return errs.ErrValidationFailed("invalid access rules: "+innermost(err), err)
	}

	p.Rules = rules

	return nil
}

func setIfSent[T any](field, sent *T) {
	if sent != nil {
		*field = *sent
	}
}

// parseRemovalTime parses an optional HH:MM time of day.
func parseRemovalTime(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil //nolint:nilnil // no time sent is not an error
	}

	parsed, err := time.Parse(timeOfDayLayout, *value)
	if err != nil {
		return nil, errs.ErrInvalidOvernightRemovalTime("overnight removal time must be HH:MM", err)
	}

	return &parsed, nil
}
