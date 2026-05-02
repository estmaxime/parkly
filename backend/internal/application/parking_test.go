package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/application/mocks"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// --- helpers -----------------------------------------------------------------

func validCreateInput() dto.CreateListingInput {
	hourly := 10.0
	return dto.CreateListingInput{
		Title:          "Test Parking",
		SpotType:       "driveway",
		MaxVehicleSize: "compact",
		Location: dto.LocationInput{
			Address:   "123 Main St",
			Latitude:  40.7,
			Longitude: -74.0,
		},
		Pricing: dto.PricingInput{
			HourlyRate:                  &hourly,
			MinimumBookingDurationHours: 1,
		},
		Rules: dto.RulesInput{},
	}
}

func validParkingDTO(ownerID uuid.UUID) *dto.Parking {
	hr := 10.0
	rate := entity.ParkingRate{HourlyRate: &hr, MinimumBookingDurationHours: 1}
	p := &aggregate.Parking{
		ID:             entity.NewParkingID(),
		OwnerID:        entity.UserID(ownerID),
		Title:          "Test Parking",
		SpotType:       entity.SpotTypeDriveway,
		MaxVehicleSize: entity.VehicleSizeCompact,
		Rate:           rate,
	}
	return &dto.Parking{Parking: p}
}

type parkingDeps struct {
	repo  *mocks.MockParkingRepository
	cache *mocks.MockParkingCache
	avail *mocks.MockParkingAvailabilityRepository
	svc   *application.ParkingService
}

func newParkingDeps(t *testing.T) *parkingDeps {
	t.Helper()
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockParkingRepository(ctrl)
	cache := mocks.NewMockParkingCache(ctrl)
	avail := mocks.NewMockParkingAvailabilityRepository(ctrl)
	return &parkingDeps{
		repo:  repo,
		cache: cache,
		avail: avail,
		svc:   application.NewParkingService(repo, cache, avail),
	}
}

// errCacheMiss is used to simulate a cache miss returned by the cache layer.
var errCacheMiss = errors.New("cache miss")

// --- CreateListing -----------------------------------------------------------

func TestParkingService_CreateListing(t *testing.T) {
	t.Parallel()

	t.Run("success creates parking and invalidates cache", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()

		gomock.InOrder(
			d.repo.EXPECT().CreateParking(gomock.Any(), gomock.Any()).Return(nil),
			d.cache.EXPECT().DeleteParkingList(gomock.Any(), ownerID).Return(nil),
			d.cache.EXPECT().DeleteExploreList(gomock.Any()).Return(nil),
		)

		p, err := d.svc.CreateListing(context.Background(), ownerID, validCreateInput())
		require.NoError(t, err)
		require.NotNil(t, p)
		assert.Equal(t, entity.UserID(ownerID), p.OwnerID)
	})

	t.Run("invalid spot type returns 400-class error and does not touch repo", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		in := validCreateInput()
		in.SpotType = "rooftop"

		_, err := d.svc.CreateListing(context.Background(), uuid.New(), in)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInvalidSpotType)
	})

	t.Run("invalid vehicle size returns 400-class error", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		in := validCreateInput()
		in.MaxVehicleSize = "truck"

		_, err := d.svc.CreateListing(context.Background(), uuid.New(), in)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInvalidVehicleSize)
	})

	t.Run("invalid location returns 400-class error", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		in := validCreateInput()
		in.Location.Latitude = 200.0 // out of range

		_, err := d.svc.CreateListing(context.Background(), uuid.New(), in)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInvalidLocation)
	})

	t.Run("invalid pricing returns 400-class error", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		in := validCreateInput()
		in.Pricing.HourlyRate = nil
		in.Pricing.DailyRate = nil

		_, err := d.svc.CreateListing(context.Background(), uuid.New(), in)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInvalidParkingPricing)
	})

	t.Run("invalid overnight removal time returns 400-class error", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		in := validCreateInput()
		bad := "25:99"
		in.Rules.OvernightRemovalTime = &bad

		_, err := d.svc.CreateListing(context.Background(), uuid.New(), in)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInvalidParkingOvernightRemovalTime)
	})

	t.Run("repo error is mapped to AppError and cache is not invalidated", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		d.repo.EXPECT().
			CreateParking(gomock.Any(), gomock.Any()).
			Return(errors.New("db down"))

		_, err := d.svc.CreateListing(context.Background(), uuid.New(), validCreateInput())
		require.Error(t, err)
		var appErr *apperrs.AppError
		assert.ErrorAs(t, err, &appErr)
	})
}

// --- GetSpot -----------------------------------------------------------------

func TestParkingService_GetSpot(t *testing.T) {
	t.Parallel()

	t.Run("cache hit returns from cache without calling repo", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		expected := validParkingDTO(ownerID)
		id := expected.Parking.ID.UUID()

		d.cache.EXPECT().GetParkingByID(gomock.Any(), id).Return(expected, nil)

		result, err := d.svc.GetSpot(context.Background(), id)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("cache miss falls back to repo and populates cache", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		expected := validParkingDTO(ownerID)
		id := expected.Parking.ID.UUID()

		gomock.InOrder(
			d.cache.EXPECT().GetParkingByID(gomock.Any(), id).Return(nil, errCacheMiss),
			d.repo.EXPECT().GetParkingByID(gomock.Any(), id).Return(expected, nil),
			d.cache.EXPECT().SetParking(gomock.Any(), expected).Return(nil),
		)

		result, err := d.svc.GetSpot(context.Background(), id)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("not found in repo returns mapped AppError", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		id := uuid.New()

		d.cache.EXPECT().GetParkingByID(gomock.Any(), id).Return(nil, errCacheMiss)
		d.repo.EXPECT().GetParkingByID(gomock.Any(), id).Return(nil, repoerrs.ErrParkingNotFound)

		_, err := d.svc.GetSpot(context.Background(), id)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorParkingNotFound)
	})
}

// --- ListSpots ---------------------------------------------------------------

func TestParkingService_ListSpots(t *testing.T) {
	t.Parallel()

	t.Run("cache hit at offset=0 returns cached list", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		cached := []*dto.ExploreParking{{Title: "cached"}}

		d.cache.EXPECT().GetParkingList(gomock.Any(), ownerID).Return(cached, nil)

		result, err := d.svc.ListSpots(context.Background(), ownerID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, cached, result)
	})

	t.Run("cache miss at offset=0 queries repo and caches result", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		fromRepo := []*dto.ExploreParking{{Title: "from-repo"}}

		gomock.InOrder(
			d.cache.EXPECT().GetParkingList(gomock.Any(), ownerID).Return(nil, errCacheMiss),
			d.repo.EXPECT().
				ListExploreParking(gomock.Any(), gomock.Any(), uint64(10), uint64(0)).
				Return(fromRepo, nil),
			d.cache.EXPECT().SetParkingList(gomock.Any(), ownerID, fromRepo).Return(nil),
		)

		result, err := d.svc.ListSpots(context.Background(), ownerID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, fromRepo, result)
	})

	t.Run("non-zero offset bypasses cache entirely", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		fromRepo := []*dto.ExploreParking{{Title: "page2"}}

		// No cache expectations -> any call to cache fails the test.
		d.repo.EXPECT().
			ListExploreParking(gomock.Any(), gomock.Any(), uint64(10), uint64(10)).
			Return(fromRepo, nil)

		result, err := d.svc.ListSpots(context.Background(), ownerID, 10, 10)
		require.NoError(t, err)
		assert.Equal(t, fromRepo, result)
	})

	t.Run("repo error at non-zero offset returns mapped AppError", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()

		d.repo.EXPECT().
			ListExploreParking(gomock.Any(), gomock.Any(), uint64(10), uint64(10)).
			Return(nil, errors.New("db down"))

		_, err := d.svc.ListSpots(context.Background(), ownerID, 10, 10)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
	})
}

// --- ExploreList -------------------------------------------------------------

func TestParkingService_ExploreList(t *testing.T) {
	t.Parallel()

	t.Run("nil filter is treated as empty filter", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)

		// Booked-IDs lookup is invoked first; filter is then passed to repo.
		d.avail.EXPECT().
			GetBookedParkingIDsInRange(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]uuid.UUID{}, nil)
		d.repo.EXPECT().
			ListExploreParking(gomock.Any(), gomock.Any(), uint64(20), uint64(0)).
			Return([]*dto.ExploreParking{}, nil)

		result, err := d.svc.ExploreList(context.Background(), nil, 20, 0)
		require.NoError(t, err)
		require.NotNil(t, result)
	})

	t.Run("booked IDs are excluded via filter", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		booked := []uuid.UUID{uuid.New(), uuid.New()}

		d.avail.EXPECT().
			GetBookedParkingIDsInRange(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(booked, nil)
		d.repo.EXPECT().
			ListExploreParking(gomock.Any(), gomock.Cond(func(f *dto.ExploreParkingFilter) bool {
				return len(f.ExcludedParkingIDs) == len(booked)
			}), uint64(20), uint64(0)).
			Return([]*dto.ExploreParking{}, nil)

		_, err := d.svc.ExploreList(context.Background(), &dto.ExploreParkingFilter{}, 20, 0)
		require.NoError(t, err)
	})

	t.Run("availability lookup error is mapped", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)

		d.avail.EXPECT().
			GetBookedParkingIDsInRange(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))

		_, err := d.svc.ExploreList(context.Background(), &dto.ExploreParkingFilter{}, 20, 0)
		require.Error(t, err)
		var appErr *apperrs.AppError
		assert.ErrorAs(t, err, &appErr)
	})
}

// --- UpdateSpotDetails -------------------------------------------------------

func TestParkingService_UpdateSpotDetails(t *testing.T) {
	t.Parallel()

	t.Run("owner can update own parking", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		parking := validParkingDTO(ownerID)
		parkingID := parking.Parking.ID.UUID()

		d.cache.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(parking, nil)
		d.repo.EXPECT().UpdateParking(gomock.Any(), parking.Parking).Return(nil)
		d.cache.EXPECT().InvalidateParking(gomock.Any(), parkingID, ownerID).Return(nil)

		newTitle := "Updated Title"
		err := d.svc.UpdateSpotDetails(
			context.Background(), ownerID, parkingID, string(entity.OwnerRole),
			dto.UpdateDetailsInput{Title: &newTitle},
		)
		require.NoError(t, err)
		assert.Equal(t, "Updated Title", parking.Parking.Title)
	})

	t.Run("non-owner non-admin gets forbidden error", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		otherUserID := uuid.New()
		parking := validParkingDTO(ownerID)
		parkingID := parking.Parking.ID.UUID()

		d.cache.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(parking, nil)
		// repo.UpdateParking and cache.InvalidateParking must NOT be called.

		err := d.svc.UpdateSpotDetails(
			context.Background(), otherUserID, parkingID, string(entity.UserRoleRegular),
			dto.UpdateDetailsInput{},
		)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorNotOwner)
	})

	t.Run("admin can update any parking", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		adminID := uuid.New()
		parking := validParkingDTO(ownerID)
		parkingID := parking.Parking.ID.UUID()

		d.cache.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(parking, nil)
		d.repo.EXPECT().UpdateParking(gomock.Any(), parking.Parking).Return(nil)
		d.cache.EXPECT().InvalidateParking(gomock.Any(), parkingID, adminID).Return(nil)

		err := d.svc.UpdateSpotDetails(
			context.Background(), adminID, parkingID, string(entity.AdminRole),
			dto.UpdateDetailsInput{},
		)
		require.NoError(t, err)
	})

	t.Run("parking not found returns 404-class error", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		parkingID := uuid.New()

		d.cache.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(nil, errCacheMiss)
		d.repo.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(nil, repoerrs.ErrParkingNotFound)

		err := d.svc.UpdateSpotDetails(
			context.Background(), uuid.New(), parkingID, string(entity.OwnerRole),
			dto.UpdateDetailsInput{},
		)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorParkingNotFound)
	})

	t.Run("invalid spot type during update returns error", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		parking := validParkingDTO(ownerID)
		parkingID := parking.Parking.ID.UUID()

		d.cache.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(parking, nil)

		bad := "skyport"
		err := d.svc.UpdateSpotDetails(
			context.Background(), ownerID, parkingID, string(entity.OwnerRole),
			dto.UpdateDetailsInput{SpotType: &bad},
		)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInvalidSpotType)
	})
}

// --- UpdatePricing -----------------------------------------------------------

func TestParkingService_UpdatePricing(t *testing.T) {
	t.Parallel()

	t.Run("negative hourly rate returns error", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		parking := validParkingDTO(ownerID)
		parkingID := parking.Parking.ID.UUID()

		d.cache.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(parking, nil)

		neg := -5.0
		err := d.svc.UpdatePricing(
			context.Background(), ownerID, parkingID, string(entity.OwnerRole),
			dto.UpdatePricingInput{HourlyRate: &neg},
		)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorPriceNotPositive)
	})

	t.Run("valid pricing update succeeds and invalidates cache", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		parking := validParkingDTO(ownerID)
		parkingID := parking.Parking.ID.UUID()

		d.cache.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(parking, nil)
		d.repo.EXPECT().UpdateParking(gomock.Any(), parking.Parking).Return(nil)
		d.cache.EXPECT().InvalidateParking(gomock.Any(), parkingID, ownerID).Return(nil)

		hourly := 25.0
		err := d.svc.UpdatePricing(
			context.Background(), ownerID, parkingID, string(entity.OwnerRole),
			dto.UpdatePricingInput{HourlyRate: &hourly},
		)
		require.NoError(t, err)
		require.NotNil(t, parking.Parking.Rate.HourlyRate)
		assert.Equal(t, 25.0, *parking.Parking.Rate.HourlyRate)
	})
}

// --- DeleteParking -----------------------------------------------------------

func TestParkingService_DeleteParking(t *testing.T) {
	t.Parallel()

	t.Run("owner deletes own parking and invalidates cache", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		parking := validParkingDTO(ownerID)
		parkingID := parking.Parking.ID.UUID()

		gomock.InOrder(
			d.cache.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(parking, nil),
			d.repo.EXPECT().DeleteParking(gomock.Any(), parkingID).Return(nil),
			d.cache.EXPECT().InvalidateParking(gomock.Any(), parkingID, ownerID).Return(nil),
		)

		err := d.svc.DeleteParking(
			context.Background(), ownerID, parkingID, string(entity.OwnerRole),
		)
		require.NoError(t, err)
	})

	t.Run("non-owner delete is forbidden and repo is not called", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		parking := validParkingDTO(ownerID)
		parkingID := parking.Parking.ID.UUID()
		otherID := uuid.New()

		d.cache.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(parking, nil)
		// no DeleteParking expectation -> ensures non-owner cannot trigger delete

		err := d.svc.DeleteParking(
			context.Background(), otherID, parkingID, string(entity.UserRoleRegular),
		)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorNotOwner)
	})

	t.Run("repo delete error is mapped to AppError", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		ownerID := uuid.New()
		parking := validParkingDTO(ownerID)
		parkingID := parking.Parking.ID.UUID()

		d.cache.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(parking, nil)
		d.repo.EXPECT().DeleteParking(gomock.Any(), parkingID).Return(errors.New("db down"))

		err := d.svc.DeleteParking(
			context.Background(), ownerID, parkingID, string(entity.OwnerRole),
		)
		require.Error(t, err)
		var appErr *apperrs.AppError
		assert.ErrorAs(t, err, &appErr)
	})
}

// --- CountParkings -----------------------------------------------------------

func TestParkingService_CountParkings(t *testing.T) {
	t.Parallel()

	t.Run("returns count from repo", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		d.repo.EXPECT().CountParkings(gomock.Any()).Return(int64(42), nil)

		got, err := d.svc.CountParkings(context.Background())
		require.NoError(t, err)
		assert.Equal(t, int64(42), got)
	})

	t.Run("repo error is mapped", func(t *testing.T) {
		t.Parallel()
		d := newParkingDeps(t)
		d.repo.EXPECT().CountParkings(gomock.Any()).Return(int64(0), errors.New("db down"))

		_, err := d.svc.CountParkings(context.Background())
		require.Error(t, err)
		var appErr *apperrs.AppError
		assert.ErrorAs(t, err, &appErr)
	})
}
