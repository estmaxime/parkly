package service

import (
	"context"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
)

// ParkingRepository stores listings.
type ParkingRepository interface {
	CreateParking(ctx context.Context, parking *aggregate.Parking) error
	GetParkingByID(ctx context.Context, id uuid.UUID) (*dto.Parking, error)
	ListParkingsByOwner(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.Parking, error)
	CountParkings(ctx context.Context) (int64, error)
	// UpdateParking locks the listing, passes it to apply and stores what apply
	// leaves, all in one transaction. An error from apply rolls it back and is
	// returned as it is.
	UpdateParking(ctx context.Context, id uuid.UUID, apply func(parking *aggregate.Parking) error) error
	DeleteParking(ctx context.Context, id uuid.UUID) (*dto.DeletedListing, error)
	// DeleteParkingsByOwner deletes every listing of the owner and returns them.
	DeleteParkingsByOwner(ctx context.Context, ownerID uuid.UUID) ([]dto.DeletedListing, error)
	// SetBookingCount stores how many bookings the listing has had. An unknown listing is ignored.
	SetBookingCount(ctx context.Context, id uuid.UUID, total int) error
}

// ParkingCache caches single listings by id.
type ParkingCache interface {
	SetParking(ctx context.Context, parking *dto.Parking) error
	GetParkingByID(ctx context.Context, id uuid.UUID) (*dto.Parking, error)
	InvalidateParking(ctx context.Context, id uuid.UUID) error
}

// ParkingPhotoLister lists a listing's photos, cover first, then in display order.
type ParkingPhotoLister interface {
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error)
}

// BookingPaymentService is the booking-payment service, which owns bookings.
// Its calls return an errs.ErrorDependencyUnavailable error while
// booking-payment can't be asked.
type BookingPaymentService interface {
	// HasActiveBooking reports whether the driver's booking at the listing is active.
	HasActiveBooking(ctx context.Context, userID, parkingID uuid.UUID) (bool, error)
}

// UserService is the user service, which owns users. Its calls return an
// errs.ErrorDependencyUnavailable error while the user service can't be asked.
type UserService interface {
	// UserExists reports whether the user exists.
	UserExists(ctx context.Context, userID uuid.UUID) (bool, error)
}

// ParkingService manages listings.
type ParkingService struct {
	tx             Transactor
	events         EventPublisher
	listing        listingPublisher
	repo           ParkingRepository
	cache          ParkingCache
	photos         ParkingPhotoLister
	bookingPayment BookingPaymentService
	users          UserService
	listings       observability.Counter
}

// NewParkingService returns a ParkingService. bookingPayment decides whether
// a driver sees a listing's entry code; users confirms that a new listing's
// owner exists.
func NewParkingService(
	tx Transactor,
	events EventPublisher,
	repo ParkingRepository,
	cache ParkingCache,
	photos ParkingPhotoLister,
	bookingPayment BookingPaymentService,
	users UserService,
) *ParkingService {
	return &ParkingService{
		tx:             tx,
		events:         events,
		listing:        listingPublisher{parkings: repo, photos: photos, events: events},
		repo:           repo,
		cache:          cache,
		photos:         photos,
		bookingPayment: bookingPayment,
		users:          users,
		listings:       observability.NewCounter("parkly.listings", "Number of listings created and deleted."),
	}
}

// CreateListing stores a new listing owned by ownerID. owner_id has no foreign
// key, so the user service is asked first whether the owner still exists: an
// access token outlives a deleted account by a few minutes.
func (s *ParkingService) CreateListing(ctx context.Context, ownerID uuid.UUID, in dto.CreateListingInput) (*dto.Parking, error) {
	p, err := buildListing(ownerID, in)
	if err != nil {
		return nil, err
	}

	exists, err := s.users.UserExists(ctx, ownerID)
	if err != nil {
		return nil, errs.EnsureAppError("could not check the listing's owner", err)
	}

	if !exists {
		return nil, errs.ErrOwnerNotFound("your account no longer exists")
	}

	if err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.CreateParking(ctx, p); err != nil {
			return err //nolint:wrapcheck // mapped below
		}

		return s.events.ListingChanged(ctx, p, nil) //nolint:wrapcheck // mapped below
	}); err != nil {
		return nil, errs.MapRepoError(err)
	}

	s.countListings(ctx, 1, "created")

	stats := &dto.ParkingStats{RatingAvg: nil, RatingCount: 0, TotalBookings: 0}

	return &dto.Parking{Parking: p, Stats: stats, PhotoIDs: []uuid.UUID{}}, nil
}

// GetParking returns a listing as caller sees it; caller is nil for anonymous
// requests. The entry code is only kept for the owner, an admin, or a driver
// whose booking at the listing is active.
func (s *ParkingService) GetParking(ctx context.Context, parkingID uuid.UUID, caller *Caller) (*dto.Parking, error) {
	p, err := s.cachedParking(ctx, parkingID)
	if err != nil {
		return nil, err
	}

	if err := s.attachPhotoIDs(ctx, p); err != nil {
		return nil, err
	}

	if !s.mayReadEntryCode(ctx, p, caller) {
		hideEntryCode(p)
	}

	return p, nil
}

// ListOwnerParkings returns one page of ownerID's listings, newest first.
func (s *ParkingService) ListOwnerParkings(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.Parking, error) {
	parkings, err := s.repo.ListParkingsByOwner(ctx, ownerID, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	for _, p := range parkings {
		if err := s.attachPhotoIDs(ctx, p); err != nil {
			return nil, err
		}
	}

	return parkings, nil
}

// CountParkings returns the number of listings that aren't deleted.
func (s *ParkingService) CountParkings(ctx context.Context) (int64, error) {
	count, err := s.repo.CountParkings(ctx)
	if err != nil {
		return 0, errs.MapRepoError(err)
	}

	return count, nil
}

// UpdateParking applies a partial change to a listing in one transaction and
// returns the updated listing. Only the owner or an admin may change it.
func (s *ParkingService) UpdateParking(
	ctx context.Context,
	caller Caller,
	parkingID uuid.UUID,
	in dto.UpdateListingInput,
) (*dto.Parking, error) {
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		err := s.repo.UpdateParking(ctx, parkingID, func(p *aggregate.Parking) error {
			if err := authorizeParkingOwner(p.OwnerID, caller); err != nil {
				return err
			}

			return applyListingUpdate(p, in)
		})
		if err != nil {
			return err //nolint:wrapcheck // mapped below
		}

		return s.listing.changed(ctx, parkingID)
	})
	if err != nil {
		return nil, asAppError(err)
	}

	bestEffort(ctx, "invalidate parking", s.cache.InvalidateParking(ctx, parkingID))

	return s.GetParking(ctx, parkingID, &caller)
}

// DeleteParking soft-deletes a listing. Only the owner or an admin may delete it.
func (s *ParkingService) DeleteParking(ctx context.Context, caller Caller, parkingID uuid.UUID) error {
	p, err := s.cachedParking(ctx, parkingID)
	if err != nil {
		return err
	}

	if err := authorizeParkingOwner(p.Parking.OwnerID, caller); err != nil {
		return err
	}

	reason := dto.DeletedByOwner
	if p.Parking.OwnerID.UUID() != caller.UserID {
		reason = dto.DeletedByAdmin
	}

	if err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		deleted, err := s.repo.DeleteParking(ctx, parkingID)
		if err != nil {
			return err //nolint:wrapcheck // mapped below
		}

		return s.events.ListingDeleted(ctx, *deleted, reason) //nolint:wrapcheck // mapped below
	}); err != nil {
		return errs.MapRepoError(err)
	}

	s.countListings(ctx, 1, "deleted")
	bestEffort(ctx, "invalidate parking", s.cache.InvalidateParking(ctx, parkingID))

	return nil
}

// DeleteOwnerListings soft-deletes every listing of an owner whose account was deleted.
// Doing it again finds none left and publishes nothing more.
func (s *ParkingService) DeleteOwnerListings(ctx context.Context, ownerID uuid.UUID) error {
	var deleted []dto.DeletedListing

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error

		deleted, err = s.repo.DeleteParkingsByOwner(ctx, ownerID)
		if err != nil {
			return err //nolint:wrapcheck // mapped below
		}

		for _, listing := range deleted {
			if err := s.events.ListingDeleted(ctx, listing, dto.DeletedWithAccount); err != nil {
				return err //nolint:wrapcheck // mapped below
			}
		}

		return nil
	})
	if err != nil {
		return errs.MapRepoError(err)
	}

	s.countListings(ctx, len(deleted), "deleted")

	for _, listing := range deleted {
		bestEffort(ctx, "invalidate parking", s.cache.InvalidateParking(ctx, listing.ID))
	}

	return nil
}

// SetBookingCount stores how many bookings a listing has had, as booking-payment counts them.
func (s *ParkingService) SetBookingCount(ctx context.Context, parkingID uuid.UUID, total int) error {
	if err := s.repo.SetBookingCount(ctx, parkingID, total); err != nil {
		return errs.MapRepoError(err)
	}

	bestEffort(ctx, "invalidate parking", s.cache.InvalidateParking(ctx, parkingID))

	return nil
}

func (s *ParkingService) countListings(ctx context.Context, n int, change string) {
	s.listings.AddN(ctx, n, attribute.String("change", change))
}

// mayReadEntryCode reports whether caller may see p's entry code. booking-payment
// is only asked for a signed-in driver of a listing that has a code; when it
// can't answer, the code stays hidden and the read still succeeds.
func (s *ParkingService) mayReadEntryCode(ctx context.Context, p *dto.Parking, caller *Caller) bool {
	switch {
	case caller == nil:
		return false
	case caller.IsAdmin(), p.Parking.OwnerID.UUID() == caller.UserID:
		return true
	case p.Parking.Rules == nil || p.Parking.Rules.EntryCode == nil:
		return false
	}

	active, err := s.bookingPayment.HasActiveBooking(ctx, caller.UserID, p.Parking.ID.UUID())
	if err != nil {
		if l, ok := logger.FromCtx(ctx); ok {
			l.Warn("entry code hidden: active booking check failed",
				zap.Error(err), zap.Stringer("parking_id", p.Parking.ID))
		}

		return false
	}

	return active
}

// cachedParking reads the cache first, falls back to the database and fills
// the cache on a miss.
func (s *ParkingService) cachedParking(ctx context.Context, id uuid.UUID) (*dto.Parking, error) {
	if cached, err := s.cache.GetParkingByID(ctx, id); err == nil {
		return cached, nil
	}

	p, err := s.repo.GetParkingByID(ctx, id)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	bestEffort(ctx, "set parking", s.cache.SetParking(ctx, p))

	return p, nil
}

// attachPhotoIDs fills p.PhotoIDs as the spec orders them: the cover first,
// then the other photos in display order. Making a photo the cover doesn't
// move it, so the cover isn't always the first by sort order.
func (s *ParkingService) attachPhotoIDs(ctx context.Context, p *dto.Parking) error {
	photos, err := s.photos.GetByParkingID(ctx, p.Parking.ID.UUID())
	if err != nil {
		return errs.MapRepoError(err)
	}

	p.PhotoIDs = make([]uuid.UUID, 0, len(photos))
	for _, photo := range photos {
		if photo.IsCover {
			p.PhotoIDs = append(p.PhotoIDs, photo.ID)
		}
	}

	for _, photo := range photos {
		if !photo.IsCover {
			p.PhotoIDs = append(p.PhotoIDs, photo.ID)
		}
	}

	return nil
}

// hideEntryCode clears p's entry code on copies of the listing and its
// rules, so a listing shared with a cache or the caller keeps it.
func hideEntryCode(p *dto.Parking) {
	if p.Parking.Rules == nil || p.Parking.Rules.EntryCode == nil {
		return
	}

	listing := *p.Parking
	rules := *listing.Rules
	rules.EntryCode = nil
	listing.Rules = &rules
	p.Parking = &listing
}

func buildListing(ownerID uuid.UUID, in dto.CreateListingInput) (*aggregate.Parking, error) {
	spotType, err := entity.NewSpotTypeFromString(in.SpotType)
	if err != nil {
		return nil, errs.ErrInvalidSpotType("invalid spot type: "+in.SpotType, err)
	}

	vehicleSize, err := entity.NewVehicleSizeFromString(in.MaxVehicleSize)
	if err != nil {
		return nil, errs.ErrInvalidVehicleSize("invalid vehicle size: "+in.MaxVehicleSize, err)
	}

	location, err := newLocation(in.Location)
	if err != nil {
		return nil, err
	}

	rules, err := newRules(in.Rules)
	if err != nil {
		return nil, err
	}

	rate, err := entity.NewParkingRates(in.Pricing.MinimumBookingDurationHours, in.Pricing.HourlyRate, in.Pricing.DailyRate)
	if err != nil {
		return nil, errs.ErrInvalidParkingPricing("invalid pricing: "+innermost(err), err)
	}

	p, err := aggregate.NewParking(
		entity.UserID(ownerID), in.Title, in.Description, spotType, vehicleSize, &location, rules, rate)
	if err != nil {
		return nil, errs.ErrValidationFailed("invalid parking: "+innermost(err), err)
	}

	return p, nil
}

func newRules(in dto.RulesInput) (*entity.AccessRules, error) {
	removalTime, err := parseRemovalTime(in.OvernightRemovalTime)
	if err != nil {
		return nil, err
	}

	rules, err := entity.NewAccessRules(
		in.NoOvernightParking,
		in.RequiresCallBeforeArrival,
		in.RequiresEntryCode,
		in.EntryInstructions,
		in.CallBeforeArrivalMinutes,
		in.EntryCode,
		removalTime,
	)
	if err != nil {
		return nil, errs.ErrValidationFailed("invalid access rules: "+innermost(err), err)
	}

	return rules, nil
}

func newLocation(in dto.LocationInput) (entity.Location, error) {
	location, err := entity.NewLocation(in.Address, in.Latitude, in.Longitude)
	if err != nil {
		return entity.Location{}, errs.ErrInvalidLocation("invalid location: "+innermost(err), err)
	}

	return location, nil
}
