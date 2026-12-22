package handler

import (
	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/oapi"
)

// timeOfDayLayout is the spec's TimeOfDay format, HH:MM.
const timeOfDayLayout = "15:04"

// defaultLimit is the shared Limit parameter's default, for a request that
// didn't go through the validator, which fills it in.
const defaultLimit = 20

func toParking(p *dto.Parking) oapi.Parking {
	listing := p.Parking

	out := oapi.Parking{
		Id:             listing.ID.UUID(),
		OwnerId:        listing.OwnerID.UUID(),
		Title:          listing.Title,
		Description:    listing.Description,
		Location:       toLocation(listing.Location),
		SpotType:       oapi.SpotType(listing.SpotType),
		MaxVehicleSize: oapi.VehicleSize(listing.MaxVehicleSize),
		Pricing: oapi.Pricing{
			HourlyRate:                  listing.Rate.HourlyRate,
			DailyRate:                   listing.Rate.DailyRate,
			MinimumBookingDurationHours: listing.Rate.MinimumBookingDurationHours,
		},
		Rules:         toAccessRules(listing.Rules),
		Rating:        oapi.Rating{Average: nil, Count: 0},
		TotalBookings: 0,
		PhotoIds:      nonNil(p.PhotoIDs),
		CreatedAt:     listing.CreatedAt,
		UpdatedAt:     listing.UpdatedAt,
	}

	if p.Stats != nil {
		out.Rating = oapi.Rating{Average: p.Stats.RatingAvg, Count: p.Stats.RatingCount}
		out.TotalBookings = p.Stats.TotalBookings
	}

	return out
}

func toLocation(l *entity.Location) oapi.Location {
	if l == nil {
		return oapi.Location{Address: "", Latitude: 0, Longitude: 0}
	}

	return oapi.Location{Address: l.Address, Latitude: l.Latitude, Longitude: l.Longitude}
}

func toAccessRules(r *entity.AccessRules) oapi.AccessRules {
	if r == nil {
		return oapi.AccessRules{}
	}

	var removalTime *string

	if r.OvernightRemovalTime != nil {
		formatted := r.OvernightRemovalTime.Format(timeOfDayLayout)
		removalTime = &formatted
	}

	return oapi.AccessRules{
		NoOvernightParking:        r.NoOvernightParking,
		OvernightRemovalTime:      removalTime,
		RequiresCallBeforeArrival: r.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:  r.CallBeforeArrivalMinutes,
		RequiresEntryCode:         r.RequiresEntryCode,
		EntryCode:                 r.EntryCode,
		EntryInstructions:         r.EntryInstructions,
	}
}

func toParkingPhoto(p *aggregate.ParkingPhoto) oapi.ParkingPhoto {
	return oapi.ParkingPhoto{Id: p.ID, ParkingId: p.ParkingID.UUID(), IsCover: p.IsCover, SortOrder: p.SortOrder}
}

func toReview(r *aggregate.Review) oapi.Review {
	perks := r.Perks

	return oapi.Review{
		Id:         r.ID.UUID(),
		ParkingId:  r.ParkingID.UUID(),
		UserId:     r.UserID.UUID(),
		Rating:     r.Rating,
		ReviewText: r.Description,
		Tags: oapi.ReviewTags{
			EasyAccess:      &perks.EasyAccess,
			Safe:            &perks.Safe,
			AccurateListing: &perks.AccurateListing,
			GreatHost:       &perks.GreatHost,
			Clean:           &perks.Clean,
		},
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

func toCreateListingInput(body *oapi.CreateParkingRequest) dto.CreateListingInput {
	return dto.CreateListingInput{
		Title:          body.Title,
		Description:    body.Description,
		SpotType:       string(body.SpotType),
		MaxVehicleSize: string(body.MaxVehicleSize),
		Location: dto.LocationInput{
			Address:   body.Location.Address,
			Latitude:  body.Location.Latitude,
			Longitude: body.Location.Longitude,
		},
		Pricing: dto.PricingInput{
			HourlyRate:                  body.Pricing.HourlyRate,
			DailyRate:                   body.Pricing.DailyRate,
			MinimumBookingDurationHours: body.Pricing.MinimumBookingDurationHours,
		},
		Rules: dto.RulesInput{
			NoOvernightParking:        body.Rules.NoOvernightParking,
			OvernightRemovalTime:      body.Rules.OvernightRemovalTime,
			RequiresCallBeforeArrival: body.Rules.RequiresCallBeforeArrival,
			CallBeforeArrivalMinutes:  body.Rules.CallBeforeArrivalMinutes,
			RequiresEntryCode:         body.Rules.RequiresEntryCode,
			EntryCode:                 body.Rules.EntryCode,
			EntryInstructions:         body.Rules.EntryInstructions,
		},
	}
}

// toUpdateListingInput keeps only what the body sends. The generated type
// can't tell a null description from a missing one, so both mean "unchanged";
// an empty string clears it.
func toUpdateListingInput(body *oapi.UpdateParkingRequest) dto.UpdateListingInput {
	in := dto.UpdateListingInput{
		Title:          body.Title,
		Description:    body.Description,
		SpotType:       (*string)(body.SpotType),
		MaxVehicleSize: (*string)(body.MaxVehicleSize),
		Location:       nil,
		Pricing:        nil,
		Rules:          nil,
	}

	if body.Location != nil {
		in.Location = &dto.LocationInput{
			Address:   body.Location.Address,
			Latitude:  body.Location.Latitude,
			Longitude: body.Location.Longitude,
		}
	}

	if body.Pricing != nil {
		in.Pricing = &dto.UpdatePricingInput{
			HourlyRate:                  body.Pricing.HourlyRate,
			DailyRate:                   body.Pricing.DailyRate,
			MinimumBookingDurationHours: body.Pricing.MinimumBookingDurationHours,
		}
	}

	if body.Rules != nil {
		in.Rules = &dto.UpdateRulesInput{
			NoOvernightParking:        body.Rules.NoOvernightParking,
			OvernightRemovalTime:      body.Rules.OvernightRemovalTime,
			RequiresCallBeforeArrival: body.Rules.RequiresCallBeforeArrival,
			CallBeforeArrivalMinutes:  body.Rules.CallBeforeArrivalMinutes,
			RequiresEntryCode:         body.Rules.RequiresEntryCode,
			EntryCode:                 body.Rules.EntryCode,
			EntryInstructions:         body.Rules.EntryInstructions,
		}
	}

	return in
}

func toCreateReviewInput(body *oapi.CreateReviewRequest) dto.CreateReviewInput {
	var perks entity.ParkingPerks

	if tags := body.Tags; tags != nil {
		perks = *entity.NewParkingPerks(isTrue(tags.EasyAccess), isTrue(tags.Safe), isTrue(tags.AccurateListing),
			isTrue(tags.GreatHost), isTrue(tags.Clean))
	}

	return dto.CreateReviewInput{Rating: body.Rating, Text: body.ReviewText, Perks: perks}
}

// pageLimit returns a paged request's limit, defaulting to the spec's 20.
func pageLimit(limit *int) uint64 {
	if limit == nil || *limit < 1 {
		return defaultLimit
	}

	return uint64(*limit)
}

// pageOffset returns a paged request's offset, defaulting to 0.
func pageOffset(offset *int) uint64 {
	if offset == nil || *offset < 0 {
		return 0
	}

	return uint64(*offset)
}

func isTrue(b *bool) bool {
	return b != nil && *b
}

func nonNil(ids []uuid.UUID) []uuid.UUID {
	if ids == nil {
		return []uuid.UUID{}
	}

	return ids
}
