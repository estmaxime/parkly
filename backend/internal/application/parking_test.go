package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repomocks "github.com/PureTeamLead/parkly/mocks/repository"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

// ── ExploreList ───────────────────────────────────────────────────────────────

func TestParking_ExploreListExcludesBookedParkingIDs(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	bookingRepo := repomocks.NewMockParkingAvailabilityRepository(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	service := application.NewParkingService(repo, cache, bookingRepo, photos)
	bookedID := uuid.New()
	availableID := uuid.New()
	start := time.Now().Add(time.Hour)
	end := start.Add(time.Hour)
	filter := &dto.ExploreParkingFilter{AvailableFrom: &start, AvailableTo: &end}
	expected := []*dto.ExploreParking{testExploreParking(availableID)}

	bookingRepo.EXPECT().GetBookedParkingIDsInRange(ctx, start, end).Return([]uuid.UUID{bookedID}, nil)
	repo.EXPECT().
		ListExploreParking(ctx, filter, uint64(20), uint64(0)).
		DoAndReturn(func(_ context.Context, actual *dto.ExploreParkingFilter, _ uint64, _ uint64) ([]*dto.ExploreParking, error) {
			if len(actual.ExcludedParkingIDs) != 1 || actual.ExcludedParkingIDs[0] != bookedID {
				t.Fatalf("expected booked parking id to be excluded, got %+v", actual.ExcludedParkingIDs)
			}
			return expected, nil
		})

	result, err := service.ExploreList(ctx, filter, 20, 0)
	if err != nil {
		t.Fatalf("ExploreList returned error: %v", err)
	}
	if len(result) != 1 || result[0].ID != availableID.String() {
		t.Fatalf("unexpected explore result: %+v", result)
	}
}

func TestParking_ExploreListBookingRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	bookingRepo := repomocks.NewMockParkingAvailabilityRepository(ctrl)
	service := application.NewParkingService(nil, nil, bookingRepo, nil)
	start := time.Now().Add(time.Hour)
	end := start.Add(time.Hour)
	filter := &dto.ExploreParkingFilter{AvailableFrom: &start, AvailableTo: &end}

	bookingRepo.EXPECT().GetBookedParkingIDsInRange(ctx, start, end).Return(nil, errors.New("db error"))

	_, err := service.ExploreList(ctx, filter, 20, 0)
	if err == nil {
		t.Fatal("expected error from booking repo")
	}
}

func TestParking_ExploreListRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	bookingRepo := repomocks.NewMockParkingAvailabilityRepository(ctrl)
	service := application.NewParkingService(repo, nil, bookingRepo, nil)
	start := time.Now().Add(time.Hour)
	end := start.Add(time.Hour)
	filter := &dto.ExploreParkingFilter{AvailableFrom: &start, AvailableTo: &end}

	bookingRepo.EXPECT().GetBookedParkingIDsInRange(ctx, start, end).Return(nil, nil)
	repo.EXPECT().ListExploreParking(ctx, gomock.Any(), uint64(20), uint64(0)).Return(nil, errors.New("db error"))

	_, err := service.ExploreList(ctx, filter, 20, 0)
	if err == nil {
		t.Fatal("expected error from parking repo")
	}
}

// ── CreateListing ─────────────────────────────────────────────────────────────

func TestParking_CreateListingPersistsAggregateAndInvalidatesLists(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	hourly := 6.5
	daily := 40.0
	overnight := "22:30"
	input := dto.CreateListingInput{
		Title:          "Driveway",
		SpotType:       string(entity.SpotTypeDriveway),
		MaxVehicleSize: string(entity.VehicleSizeSUV),
		Location: dto.LocationInput{
			Address:   "1 Main St",
			Latitude:  48.1486,
			Longitude: 17.1077,
		},
		Pricing: dto.PricingInput{
			HourlyRate:                  &hourly,
			DailyRate:                   &daily,
			MinimumBookingDurationHours: 1,
		},
		Rules: dto.RulesInput{
			NoOvernightParking:   true,
			OvernightRemovalTime: &overnight,
		},
	}

	repo.EXPECT().
		CreateParking(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, parking *aggregate.Parking) error {
			if parking.OwnerID.UUID() != ownerID || parking.Title != input.Title {
				t.Fatalf("unexpected parking aggregate: %+v", parking)
			}
			return nil
		})
	cache.EXPECT().DeleteParkingList(ctx, ownerID).Return(nil)
	cache.EXPECT().DeleteExploreList(ctx).Return(nil)

	result, err := service.CreateListing(ctx, ownerID, input)
	if err != nil {
		t.Fatalf("CreateListing returned error: %v", err)
	}
	if result.OwnerID.UUID() != ownerID {
		t.Fatalf("expected owner %s, got %s", ownerID, result.OwnerID.UUID())
	}
}

func TestParking_CreateListingRejectsInvalidPayloadBranches(t *testing.T) {
	t.Parallel()
	hourly := 6.5
	base := dto.CreateListingInput{
		Title:          "Driveway",
		SpotType:       string(entity.SpotTypeDriveway),
		MaxVehicleSize: string(entity.VehicleSizeSUV),
		Location:       dto.LocationInput{Address: "1 Main St", Latitude: 48.1486, Longitude: 17.1077},
		Pricing:        dto.PricingInput{HourlyRate: &hourly, MinimumBookingDurationHours: 1},
	}
	testCases := []struct {
		name   string
		mutate func(*dto.CreateListingInput)
	}{
		{name: "bad spot type", mutate: func(input *dto.CreateListingInput) { input.SpotType = "bad" }},
		{name: "bad vehicle size", mutate: func(input *dto.CreateListingInput) { input.MaxVehicleSize = "bad" }},
		{name: "bad location", mutate: func(input *dto.CreateListingInput) { input.Location.Address = "" }},
		{name: "bad overnight time", mutate: func(input *dto.CreateListingInput) { input.Rules.OvernightRemovalTime = stringPtr("25:99") }},
		{name: "bad pricing", mutate: func(input *dto.CreateListingInput) { input.Pricing.HourlyRate = float64Ptr(-1) }},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := base
			testCase.mutate(&input)
			service := application.NewParkingService(nil, nil, nil, nil)
			if _, err := service.CreateListing(context.Background(), uuid.New(), input); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestParking_CreateListingRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	service := application.NewParkingService(repo, nil, nil, nil)
	hourly := 8.0
	input := dto.CreateListingInput{
		Title:          "Garage",
		SpotType:       string(entity.SpotTypeGarage),
		MaxVehicleSize: string(entity.VehicleSizeSUV),
		Location:       dto.LocationInput{Address: "1 Main St", Latitude: 48.1486, Longitude: 17.1077},
		Pricing:        dto.PricingInput{HourlyRate: &hourly, MinimumBookingDurationHours: 1},
	}

	repo.EXPECT().CreateParking(ctx, gomock.Any()).Return(errors.New("db error"))

	_, err := service.CreateListing(ctx, uuid.New(), input)
	if err == nil {
		t.Fatal("expected error from repo.CreateParking")
	}
}

// ── GetSpot ───────────────────────────────────────────────────────────────────

func TestParking_GetSpotCacheHit(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	service := application.NewParkingService(nil, cache, nil, photos)
	parkingID := uuid.New()
	parking := testParkingDTO(parkingID, uuid.New())

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(parking, nil)
	photos.EXPECT().GetByParkingID(ctx, parkingID).Return(nil, nil)

	result, err := service.GetSpot(ctx, parkingID)
	if err != nil {
		t.Fatalf("GetSpot returned error: %v", err)
	}
	if result.Parking.ID.UUID() != parkingID {
		t.Fatalf("unexpected spot: %+v", result.Parking.ID)
	}
}

func TestParking_GetSpotLoadsPhotosAfterCacheMiss(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	service := application.NewParkingService(repo, cache, nil, photos)
	parkingID := uuid.New()
	parking := testParkingDTO(parkingID, uuid.New())
	photo := testParkingPhoto(uuid.New(), parkingID, true, 1)

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetParkingByID(ctx, parkingID).Return(parking, nil)
	cache.EXPECT().SetParking(ctx, parking).Return(nil)
	photos.EXPECT().GetByParkingID(ctx, parkingID).Return([]*aggregate.ParkingPhoto{photo}, nil)

	result, err := service.GetSpot(ctx, parkingID)
	if err != nil {
		t.Fatalf("GetSpot returned error: %v", err)
	}
	if len(result.PhotoIDs) != 1 || result.PhotoIDs[0] != photo.ID {
		t.Fatalf("expected attached photo id, got %+v", result.PhotoIDs)
	}
}

func TestParking_GetSpotPhotosError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	service := application.NewParkingService(nil, cache, nil, photos)
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	photos.EXPECT().GetByParkingID(ctx, parkingID).Return(nil, errors.New("db error"))

	_, err := service.GetSpot(ctx, parkingID)
	if err == nil {
		t.Fatal("expected error from photos repo")
	}
}

func TestParking_GetSpotRepoCacheMissRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetParkingByID(ctx, parkingID).Return(nil, errors.New("not found"))

	_, err := service.GetSpot(ctx, parkingID)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── ListSpots ─────────────────────────────────────────────────────────────────

func TestParking_ListSpotsFirstPageCacheHit(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(nil, cache, nil, nil)
	ownerID := uuid.New()
	parkings := []*dto.ExploreParking{testExploreParking(uuid.New())}

	cache.EXPECT().GetParkingList(ctx, ownerID).Return(parkings, nil)

	result, err := service.ListSpots(ctx, ownerID, 20, 0)
	if err != nil {
		t.Fatalf("ListSpots returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected one parking, got %+v", result)
	}
}

func TestParking_ListSpotsLaterPageSkipsCache(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	service := application.NewParkingService(repo, nil, nil, nil)
	ownerID := uuid.New()
	parkings := []*dto.ExploreParking{testExploreParking(uuid.New())}

	repo.EXPECT().ListExploreParking(ctx, gomock.Any(), uint64(20), uint64(20)).Return(parkings, nil)

	result, err := service.ListSpots(ctx, ownerID, 20, 20)
	if err != nil {
		t.Fatalf("ListSpots returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected one parking, got %+v", result)
	}
}

func TestParking_ListSpotsFirstPageCacheMissFallsToRepo(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkings := []*dto.ExploreParking{testExploreParking(uuid.New())}

	cache.EXPECT().GetParkingList(ctx, ownerID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().ListExploreParking(ctx, gomock.Any(), uint64(20), uint64(0)).Return(parkings, nil)
	cache.EXPECT().SetParkingList(ctx, ownerID, parkings).Return(nil)

	result, err := service.ListSpots(ctx, ownerID, 20, 0)
	if err != nil {
		t.Fatalf("ListSpots returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected one parking, got %+v", result)
	}
}

func TestParking_ListSpotsRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()

	cache.EXPECT().GetParkingList(ctx, ownerID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().ListExploreParking(ctx, gomock.Any(), uint64(20), uint64(0)).Return(nil, errors.New("db error"))

	_, err := service.ListSpots(ctx, ownerID, 20, 0)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── ListSpotsDetails ──────────────────────────────────────────────────────────

func TestParking_ListSpotsDetailsAttachesPhotoIDs(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	service := application.NewParkingService(repo, nil, nil, photos)
	ownerID := uuid.New()
	parkingID := uuid.New()
	parking := testParkingDTO(parkingID, ownerID)
	photo := testParkingPhoto(uuid.New(), parkingID, true, 1)

	repo.EXPECT().ListParking(ctx, ownerID, uint64(20), uint64(0)).Return([]*dto.Parking{parking}, nil)
	photos.EXPECT().GetByParkingID(ctx, parkingID).Return([]*aggregate.ParkingPhoto{photo}, nil)

	result, err := service.ListSpotsDetails(ctx, ownerID, 20, 0)
	if err != nil {
		t.Fatalf("ListSpotsDetails returned error: %v", err)
	}
	if len(result) != 1 || len(result[0].PhotoIDs) != 1 || result[0].PhotoIDs[0] != photo.ID {
		t.Fatalf("unexpected parking details: %+v", result)
	}
}

func TestParking_ListSpotsDetailsRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	service := application.NewParkingService(repo, nil, nil, nil)
	ownerID := uuid.New()

	repo.EXPECT().ListParking(ctx, ownerID, uint64(20), uint64(0)).Return(nil, errors.New("db error"))

	_, err := service.ListSpotsDetails(ctx, ownerID, 20, 0)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

func TestParking_ListSpotsDetailsPhotosError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	service := application.NewParkingService(repo, nil, nil, photos)
	ownerID := uuid.New()
	parkingID := uuid.New()
	parking := testParkingDTO(parkingID, ownerID)

	repo.EXPECT().ListParking(ctx, ownerID, uint64(20), uint64(0)).Return([]*dto.Parking{parking}, nil)
	photos.EXPECT().GetByParkingID(ctx, parkingID).Return(nil, errors.New("photos error"))

	_, err := service.ListSpotsDetails(ctx, ownerID, 20, 0)
	if err == nil {
		t.Fatal("expected error from photos repo")
	}
}

// ── CountParkings ─────────────────────────────────────────────────────────────

func TestParking_CountParkings(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	service := application.NewParkingService(repo, nil, nil, nil)

	repo.EXPECT().CountParkings(ctx).Return(int64(12), nil)

	count, err := service.CountParkings(ctx)
	if err != nil {
		t.Fatalf("CountParkings returned error: %v", err)
	}
	if count != 12 {
		t.Fatalf("expected 12, got %d", count)
	}
}

func TestParking_CountParkingsRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	service := application.NewParkingService(repo, nil, nil, nil)

	repo.EXPECT().CountParkings(ctx).Return(int64(0), errors.New("db error"))

	_, err := service.CountParkings(ctx)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── UpdateSpotDetails ─────────────────────────────────────────────────────────

func TestParking_UpdateSpotDetailsRequiresOwnershipAndPersists(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()
	title := "Updated"
	description := "Fresh details"
	spotType := string(entity.SpotTypeStreet)
	size := string(entity.VehicleSizeCompact)

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)
	repo.EXPECT().
		UpdateParking(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, parking *aggregate.Parking) error {
			if parking.Title != title || parking.Description == nil || *parking.Description != description {
				t.Fatalf("unexpected details update: %+v", parking)
			}
			return nil
		})
	cache.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)

	err := service.UpdateSpotDetails(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.UpdateDetailsInput{
		Title:          &title,
		Description:    &description,
		SpotType:       &spotType,
		MaxVehicleSize: &size,
	})
	if err != nil {
		t.Fatalf("UpdateSpotDetails returned error: %v", err)
	}
}

func TestParking_UpdateSpotDetailsRejectsNonOwner(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(nil, cache, nil, nil)
	ownerID := uuid.New()
	callerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

	err := service.UpdateSpotDetails(ctx, callerID, parkingID, string(entity.OwnerRole), dto.UpdateDetailsInput{})
	if !errors.Is(err, errs.ErrorNotOwner) {
		t.Fatalf("expected not-owner error, got %v", err)
	}
}

func TestParking_UpdateSpotDetailsCacheMiss(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)
	cache.EXPECT().SetParking(ctx, gomock.Any()).Return(nil)
	repo.EXPECT().UpdateParking(ctx, gomock.Any()).Return(nil)
	cache.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)

	if err := service.UpdateSpotDetails(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.UpdateDetailsInput{}); err != nil {
		t.Fatalf("UpdateSpotDetails returned error: %v", err)
	}
}

func TestParking_UpdateSpotDetailsRepoUpdateError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)
	repo.EXPECT().UpdateParking(ctx, gomock.Any()).Return(errors.New("db error"))

	err := service.UpdateSpotDetails(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.UpdateDetailsInput{})
	if err == nil {
		t.Fatal("expected error from repo.UpdateParking")
	}
}

func TestParking_UpdateSpotDetailsInvalidSpotType(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(nil, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()
	badType := "bad_type"

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

	err := service.UpdateSpotDetails(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.UpdateDetailsInput{SpotType: &badType})
	if err == nil {
		t.Fatal("expected validation error for bad spot type")
	}
}

func TestParking_UpdateSpotDetailsInvalidVehicleSize(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(nil, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()
	badSize := "bad_size"

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

	err := service.UpdateSpotDetails(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.UpdateDetailsInput{MaxVehicleSize: &badSize})
	if err == nil {
		t.Fatal("expected validation error for bad vehicle size")
	}
}

// ── UpdateLocation ────────────────────────────────────────────────────────────

func TestParking_UpdateLocationPersistsNewLocation(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()
	input := dto.LocationInput{Address: "2 Main St", Latitude: 37.7749, Longitude: -122.4194}

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)
	repo.EXPECT().
		UpdateParking(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, parking *aggregate.Parking) error {
			if parking.Location == nil || parking.Location.Address != input.Address {
				t.Fatalf("unexpected location update: %+v", parking.Location)
			}
			return nil
		})
	cache.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)

	if err := service.UpdateLocation(ctx, ownerID, parkingID, string(entity.OwnerRole), input); err != nil {
		t.Fatalf("UpdateLocation returned error: %v", err)
	}
}

func TestParking_UpdateLocationRejectsNonOwner(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(nil, cache, nil, nil)
	ownerID := uuid.New()
	callerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

	err := service.UpdateLocation(ctx, callerID, parkingID, string(entity.OwnerRole), dto.LocationInput{Address: "1 Main St"})
	if !errors.Is(err, errs.ErrorNotOwner) {
		t.Fatalf("expected not-owner error, got %v", err)
	}
}

func TestParking_UpdateLocationInvalidLocation(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(nil, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

	err := service.UpdateLocation(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.LocationInput{Address: ""})
	if err == nil {
		t.Fatal("expected validation error for empty address")
	}
}

func TestParking_UpdateLocationRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)
	repo.EXPECT().UpdateParking(ctx, gomock.Any()).Return(errors.New("db error"))

	err := service.UpdateLocation(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.LocationInput{Address: "1 Main St", Latitude: 48.0, Longitude: 17.0})
	if err == nil {
		t.Fatal("expected error from repo.UpdateParking")
	}
}

// ── UpdatePricing ─────────────────────────────────────────────────────────────

func TestParking_UpdatePricingRequiresOwnershipAndInvalidatesParking(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()
	hourly := 9.5
	parking := testParkingDTO(parkingID, ownerID)

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(parking, nil)
	repo.EXPECT().
		UpdateParking(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, updated *aggregate.Parking) error {
			if updated.Rate.HourlyRate == nil || *updated.Rate.HourlyRate != hourly {
				t.Fatalf("expected hourly rate %v, got %+v", hourly, updated.Rate.HourlyRate)
			}
			return nil
		})
	cache.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)

	err := service.UpdatePricing(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.UpdatePricingInput{HourlyRate: &hourly})
	if err != nil {
		t.Fatalf("UpdatePricing returned error: %v", err)
	}
}

func TestParking_UpdatePricingRejectsNonPositiveRates(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name  string
		input dto.UpdatePricingInput
	}{
		{name: "hourly", input: dto.UpdatePricingInput{HourlyRate: float64Ptr(0)}},
		{name: "daily", input: dto.UpdatePricingInput{DailyRate: float64Ptr(-1)}},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			cache := repomocks.NewMockParkingCache(ctrl)
			service := application.NewParkingService(nil, cache, nil, nil)
			ownerID := uuid.New()
			parkingID := uuid.New()

			cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

			err := service.UpdatePricing(ctx, ownerID, parkingID, string(entity.OwnerRole), testCase.input)
			if err == nil {
				t.Fatal("expected price validation error")
			}
		})
	}
}

func TestParking_UpdatePricingRejectsNonOwner(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(nil, cache, nil, nil)
	ownerID := uuid.New()
	callerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

	err := service.UpdatePricing(ctx, callerID, parkingID, string(entity.OwnerRole), dto.UpdatePricingInput{HourlyRate: float64Ptr(10)})
	if err == nil {
		t.Fatal("expected not-owner error")
	}
}

func TestParking_UpdatePricingRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()
	hourly := 10.0

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)
	repo.EXPECT().UpdateParking(ctx, gomock.Any()).Return(errors.New("db error"))

	err := service.UpdatePricing(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.UpdatePricingInput{HourlyRate: &hourly})
	if err == nil {
		t.Fatal("expected error from repo.UpdateParking")
	}
}

// ── UpdateRules ───────────────────────────────────────────────────────────────

func TestParking_UpdateRulesPersistsAccessRules(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()
	entryCode := "1234"
	instructions := "Use side gate"
	overnight := "22:30"

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)
	repo.EXPECT().
		UpdateParking(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, parking *aggregate.Parking) error {
			if parking.Rules == nil || parking.Rules.EntryCode == nil || *parking.Rules.EntryCode != entryCode {
				t.Fatalf("unexpected rules update: %+v", parking.Rules)
			}
			return nil
		})
	cache.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)

	err := service.UpdateRules(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.UpdateRulesInput{
		NoOvernightParking:        boolPtr(true),
		OvernightRemovalTime:      &overnight,
		RequiresCallBeforeArrival: boolPtr(true),
		CallBeforeArrivalMinutes:  intPtr(15),
		RequiresEntryCode:         boolPtr(true),
		EntryCode:                 &entryCode,
		EntryInstructions:         &instructions,
	})
	if err != nil {
		t.Fatalf("UpdateRules returned error: %v", err)
	}
}

func TestParking_UpdateRulesRejectsNonOwner(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(nil, cache, nil, nil)
	ownerID := uuid.New()
	callerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

	err := service.UpdateRules(ctx, callerID, parkingID, string(entity.OwnerRole), dto.UpdateRulesInput{})
	if !errors.Is(err, errs.ErrorNotOwner) {
		t.Fatalf("expected not-owner error, got %v", err)
	}
}

func TestParking_UpdateRulesInvalidOvernightTime(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(nil, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

	err := service.UpdateRules(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.UpdateRulesInput{
		OvernightRemovalTime: stringPtr("25:99"),
	})
	if err == nil {
		t.Fatal("expected validation error for invalid overnight time")
	}
}

func TestParking_UpdateRulesRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)
	repo.EXPECT().UpdateParking(ctx, gomock.Any()).Return(errors.New("db error"))

	err := service.UpdateRules(ctx, ownerID, parkingID, string(entity.OwnerRole), dto.UpdateRulesInput{})
	if err == nil {
		t.Fatal("expected error from repo.UpdateParking")
	}
}

// ── DeleteParking ─────────────────────────────────────────────────────────────

func TestParking_DeleteParkingInvalidatesOwnerParking(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)
	repo.EXPECT().DeleteParking(ctx, parkingID).Return(nil)
	cache.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)

	if err := service.DeleteParking(ctx, ownerID, parkingID, string(entity.OwnerRole)); err != nil {
		t.Fatalf("DeleteParking returned error: %v", err)
	}
}

func TestParking_DeleteParkingRejectsNonOwner(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(nil, cache, nil, nil)
	ownerID := uuid.New()
	callerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

	err := service.DeleteParking(ctx, callerID, parkingID, string(entity.OwnerRole))
	if !errors.Is(err, errs.ErrorNotOwner) {
		t.Fatalf("expected not-owner error, got %v", err)
	}
}

func TestParking_DeleteParkingRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockParkingRepository(ctrl)
	cache := repomocks.NewMockParkingCache(ctrl)
	service := application.NewParkingService(repo, cache, nil, nil)
	ownerID := uuid.New()
	parkingID := uuid.New()

	cache.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)
	repo.EXPECT().DeleteParking(ctx, parkingID).Return(errors.New("db error"))

	err := service.DeleteParking(ctx, ownerID, parkingID, string(entity.OwnerRole))
	if err == nil {
		t.Fatal("expected error from repo.DeleteParking")
	}
}
