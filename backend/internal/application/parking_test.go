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
	rate := entity.ParkingRate{HourlyRate: func() *float64 { v := 10.0; return &v }(), MinimumBookingDurationHours: 1}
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

func newService(repo *mocks.FakeParkingRepo, cache *mocks.FakeParkingCache) *application.ParkingService {
	return application.NewParkingService(repo, cache, repo)
}

// --- CreateListing -----------------------------------------------------------

func TestParkingService_CreateListing(t *testing.T) {
	t.Parallel()

	t.Run("success creates parking and invalidates cache", func(t *testing.T) {
		t.Parallel()
		repo := &mocks.FakeParkingRepo{}
		cache := &mocks.FakeParkingCache{}

		deleteListCalled := false
		deleteExploreCalled := false
		cache.DeleteParkingListFn = func(_ context.Context, _ uuid.UUID) error {
			deleteListCalled = true
			return nil
		}
		cache.DeleteExploreListFn = func(_ context.Context) error {
			deleteExploreCalled = true
			return nil
		}

		svc := newService(repo, cache)
		ownerID := uuid.New()

		p, err := svc.CreateListing(context.Background(), ownerID, validCreateInput())
		require.NoError(t, err)
		require.NotNil(t, p)
		assert.Equal(t, entity.UserID(ownerID), p.OwnerID)
		assert.True(t, deleteListCalled, "owner list cache should be invalidated")
		assert.True(t, deleteExploreCalled, "explore list cache should be invalidated")
	})

	t.Run("invalid spot type returns 400-class error", func(t *testing.T) {
		t.Parallel()
		svc := newService(&mocks.FakeParkingRepo{}, &mocks.FakeParkingCache{})
		in := validCreateInput()
		in.SpotType = "rooftop"

		_, err := svc.CreateListing(context.Background(), uuid.New(), in)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInvalidSpotType)
	})

	t.Run("invalid vehicle size returns 400-class error", func(t *testing.T) {
		t.Parallel()
		svc := newService(&mocks.FakeParkingRepo{}, &mocks.FakeParkingCache{})
		in := validCreateInput()
		in.MaxVehicleSize = "truck"

		_, err := svc.CreateListing(context.Background(), uuid.New(), in)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInvalidVehicleSize)
	})

	t.Run("invalid location returns 400-class error", func(t *testing.T) {
		t.Parallel()
		svc := newService(&mocks.FakeParkingRepo{}, &mocks.FakeParkingCache{})
		in := validCreateInput()
		in.Location.Latitude = 200.0 // out of range

		_, err := svc.CreateListing(context.Background(), uuid.New(), in)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInvalidLocation)
	})

	t.Run("invalid pricing returns 400-class error", func(t *testing.T) {
		t.Parallel()
		svc := newService(&mocks.FakeParkingRepo{}, &mocks.FakeParkingCache{})
		in := validCreateInput()
		in.Pricing.HourlyRate = nil // both nil => invalid
		in.Pricing.DailyRate = nil

		_, err := svc.CreateListing(context.Background(), uuid.New(), in)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInvalidParkingPricing)
	})

	t.Run("repo error is mapped to AppError", func(t *testing.T) {
		t.Parallel()
		repo := &mocks.FakeParkingRepo{
			CreateParkingFn: func(_ context.Context, _ *aggregate.Parking) error {
				return errors.New("db down")
			},
		}
		svc := newService(repo, &mocks.FakeParkingCache{})

		_, err := svc.CreateListing(context.Background(), uuid.New(), validCreateInput())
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
		ownerID := uuid.New()
		expected := validParkingDTO(ownerID)
		cache := &mocks.FakeParkingCache{
			GetParkingByIDFn: func(_ context.Context, _ uuid.UUID) (*dto.Parking, error) {
				return expected, nil
			},
		}
		repoCalled := false
		repo := &mocks.FakeParkingRepo{
			GetParkingByIDFn: func(_ context.Context, _ uuid.UUID) (*dto.Parking, error) {
				repoCalled = true
				return nil, nil
			},
		}

		svc := newService(repo, cache)
		result, err := svc.GetSpot(context.Background(), uuid.New())
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.False(t, repoCalled, "repo should not be called on cache hit")
	})

	t.Run("cache miss falls back to repo and populates cache", func(t *testing.T) {
		t.Parallel()
		ownerID := uuid.New()
		expected := validParkingDTO(ownerID)

		setCalled := false
		cache := &mocks.FakeParkingCache{
			// default GetParkingByIDFn returns cache miss
			SetParkingFn: func(_ context.Context, _ *dto.Parking) error {
				setCalled = true
				return nil
			},
		}
		repo := &mocks.FakeParkingRepo{
			GetParkingByIDFn: func(_ context.Context, _ uuid.UUID) (*dto.Parking, error) {
				return expected, nil
			},
		}

		svc := newService(repo, cache)
		result, err := svc.GetSpot(context.Background(), expected.Parking.ID.UUID())
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.True(t, setCalled, "result should be cached after repo fetch")
	})

	t.Run("not found in repo returns mapped AppError", func(t *testing.T) {
		t.Parallel()
		repo := &mocks.FakeParkingRepo{
			GetParkingByIDFn: func(_ context.Context, _ uuid.UUID) (*dto.Parking, error) {
				return nil, repoerrs.ErrParkingNotFound
			},
		}

		svc := newService(repo, &mocks.FakeParkingCache{})
		_, err := svc.GetSpot(context.Background(), uuid.New())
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
		ownerID := uuid.New()
		cached := []*dto.ExploreParking{{Title: "cached"}}
		cache := &mocks.FakeParkingCache{
			GetParkingListFn: func(_ context.Context, _ uuid.UUID) ([]*dto.ExploreParking, error) {
				return cached, nil
			},
		}
		repoCalled := false
		repo := &mocks.FakeParkingRepo{
			ListExploreParkingFn: func(_ context.Context, _ *dto.ExploreParkingFilter, _, _ uint64) ([]*dto.ExploreParking, error) {
				repoCalled = true
				return nil, nil
			},
		}

		svc := newService(repo, cache)
		result, err := svc.ListSpots(context.Background(), ownerID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, cached, result)
		assert.False(t, repoCalled)
	})

	t.Run("cache miss at offset=0 queries repo and caches result", func(t *testing.T) {
		t.Parallel()
		ownerID := uuid.New()
		fromRepo := []*dto.ExploreParking{{Title: "from-repo"}}

		setCalled := false
		cache := &mocks.FakeParkingCache{
			SetParkingListFn: func(_ context.Context, _ uuid.UUID, _ []*dto.ExploreParking) error {
				setCalled = true
				return nil
			},
		}
		repo := &mocks.FakeParkingRepo{
			ListExploreParkingFn: func(_ context.Context, _ *dto.ExploreParkingFilter, _, _ uint64) ([]*dto.ExploreParking, error) {
				return fromRepo, nil
			},
		}

		svc := newService(repo, cache)
		result, err := svc.ListSpots(context.Background(), ownerID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, fromRepo, result)
		assert.True(t, setCalled)
	})

	t.Run("non-zero offset bypasses cache", func(t *testing.T) {
		t.Parallel()
		ownerID := uuid.New()
		fromRepo := []*dto.ExploreParking{{Title: "page2"}}

		cacheChecked := false
		cache := &mocks.FakeParkingCache{
			GetParkingListFn: func(_ context.Context, _ uuid.UUID) ([]*dto.ExploreParking, error) {
				cacheChecked = true
				return nil, errors.New("should not be called")
			},
		}
		repo := &mocks.FakeParkingRepo{
			ListExploreParkingFn: func(_ context.Context, _ *dto.ExploreParkingFilter, _, _ uint64) ([]*dto.ExploreParking, error) {
				return fromRepo, nil
			},
		}

		svc := newService(repo, cache)
		result, err := svc.ListSpots(context.Background(), ownerID, 10, 10)
		require.NoError(t, err)
		assert.Equal(t, fromRepo, result)
		assert.False(t, cacheChecked)
	})
}

// --- UpdateSpotDetails -------------------------------------------------------

func TestParkingService_UpdateSpotDetails(t *testing.T) {
	t.Parallel()

	t.Run("owner can update own parking", func(t *testing.T) {
		t.Parallel()
		ownerID := uuid.New()
		parking := validParkingDTO(ownerID)
		parkingID := parking.Parking.ID.UUID()

		updateCalled := false
		repo := &mocks.FakeParkingRepo{
			GetParkingByIDFn: func(_ context.Context, _ uuid.UUID) (*dto.Parking, error) {
				return parking, nil
			},
			UpdateParkingFn: func(_ context.Context, _ *aggregate.Parking) error {
				updateCalled = true
				return nil
			},
		}
		invalidateCalled := false
		cache := &mocks.FakeParkingCache{
			InvalidateParkingFn: func(_ context.Context, _, _ uuid.UUID) error {
				invalidateCalled = true
				return nil
			},
		}

		newTitle := "Updated Title"
		err := newService(repo, cache).UpdateSpotDetails(
			context.Background(), ownerID, parkingID, string(entity.OwnerRole),
			dto.UpdateDetailsInput{Title: &newTitle},
		)
		require.NoError(t, err)
		assert.True(t, updateCalled)
		assert.True(t, invalidateCalled)
	})

	t.Run("non-owner non-admin gets forbidden error", func(t *testing.T) {
		t.Parallel()
		ownerID := uuid.New()
		otherUserID := uuid.New()
		parking := validParkingDTO(ownerID)

		repo := &mocks.FakeParkingRepo{
			GetParkingByIDFn: func(_ context.Context, _ uuid.UUID) (*dto.Parking, error) {
				return parking, nil
			},
		}

		err := newService(repo, &mocks.FakeParkingCache{}).UpdateSpotDetails(
			context.Background(), otherUserID, parking.Parking.ID.UUID(), string(entity.UserRoleRegular),
			dto.UpdateDetailsInput{},
		)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorNotOwner)
	})

	t.Run("admin can update any parking", func(t *testing.T) {
		t.Parallel()
		ownerID := uuid.New()
		adminID := uuid.New()
		parking := validParkingDTO(ownerID)

		repo := &mocks.FakeParkingRepo{
			GetParkingByIDFn: func(_ context.Context, _ uuid.UUID) (*dto.Parking, error) {
				return parking, nil
			},
		}

		err := newService(repo, &mocks.FakeParkingCache{}).UpdateSpotDetails(
			context.Background(), adminID, parking.Parking.ID.UUID(), string(entity.AdminRole),
			dto.UpdateDetailsInput{},
		)
		require.NoError(t, err)
	})

	t.Run("parking not found returns 404-class error", func(t *testing.T) {
		t.Parallel()
		repo := &mocks.FakeParkingRepo{
			GetParkingByIDFn: func(_ context.Context, _ uuid.UUID) (*dto.Parking, error) {
				return nil, repoerrs.ErrParkingNotFound
			},
		}

		err := newService(repo, &mocks.FakeParkingCache{}).UpdateSpotDetails(
			context.Background(), uuid.New(), uuid.New(), string(entity.OwnerRole),
			dto.UpdateDetailsInput{},
		)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorParkingNotFound)
	})
}

// --- UpdatePricing -----------------------------------------------------------

func TestParkingService_UpdatePricing(t *testing.T) {
	t.Parallel()

	t.Run("negative hourly rate returns error", func(t *testing.T) {
		t.Parallel()
		ownerID := uuid.New()
		parking := validParkingDTO(ownerID)

		repo := &mocks.FakeParkingRepo{
			GetParkingByIDFn: func(_ context.Context, _ uuid.UUID) (*dto.Parking, error) {
				return parking, nil
			},
		}

		neg := -5.0
		err := newService(repo, &mocks.FakeParkingCache{}).UpdatePricing(
			context.Background(), ownerID, parking.Parking.ID.UUID(), string(entity.OwnerRole),
			dto.UpdatePricingInput{HourlyRate: &neg},
		)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorPriceNotPositive)
	})
}

// --- DeleteParking -----------------------------------------------------------

func TestParkingService_DeleteParking(t *testing.T) {
	t.Parallel()

	t.Run("owner deletes own parking and invalidates cache", func(t *testing.T) {
		t.Parallel()
		ownerID := uuid.New()
		parking := validParkingDTO(ownerID)

		deleteCalled := false
		repo := &mocks.FakeParkingRepo{
			GetParkingByIDFn: func(_ context.Context, _ uuid.UUID) (*dto.Parking, error) {
				return parking, nil
			},
			DeleteParkingFn: func(_ context.Context, _ uuid.UUID) error {
				deleteCalled = true
				return nil
			},
		}
		invalidateCalled := false
		cache := &mocks.FakeParkingCache{
			InvalidateParkingFn: func(_ context.Context, _, _ uuid.UUID) error {
				invalidateCalled = true
				return nil
			},
		}

		err := newService(repo, cache).DeleteParking(
			context.Background(), ownerID, parking.Parking.ID.UUID(), string(entity.OwnerRole),
		)
		require.NoError(t, err)
		assert.True(t, deleteCalled)
		assert.True(t, invalidateCalled)
	})

	t.Run("non-owner delete is forbidden", func(t *testing.T) {
		t.Parallel()
		ownerID := uuid.New()
		parking := validParkingDTO(ownerID)
		otherID := uuid.New()

		repo := &mocks.FakeParkingRepo{
			GetParkingByIDFn: func(_ context.Context, _ uuid.UUID) (*dto.Parking, error) {
				return parking, nil
			},
		}

		err := newService(repo, &mocks.FakeParkingCache{}).DeleteParking(
			context.Background(), otherID, parking.Parking.ID.UUID(), string(entity.UserRoleRegular),
		)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorNotOwner)
	})
}
