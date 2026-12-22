package service_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/shared/auth"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/parking-operation/internal/repository/errs"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/parking-operation/mocks/repository"
)

var (
	errCacheMiss = errors.New("cache miss")
	errOutbox    = errors.New("outbox is gone")
)

type parkingDeps struct {
	events         *repomocks.MockEventPublisher
	repo           *repomocks.MockParkingRepository
	cache          *repomocks.MockParkingCache
	photos         *repomocks.MockParkingPhotoLister
	bookingPayment *repomocks.MockBookingPaymentService
	users          *repomocks.MockUserService
}

func newParkingService(t *testing.T) (*service.ParkingService, parkingDeps) {
	t.Helper()

	ctrl := gomock.NewController(t)
	d := parkingDeps{
		events:         repomocks.NewMockEventPublisher(ctrl),
		repo:           repomocks.NewMockParkingRepository(ctrl),
		cache:          repomocks.NewMockParkingCache(ctrl),
		photos:         repomocks.NewMockParkingPhotoLister(ctrl),
		bookingPayment: repomocks.NewMockBookingPaymentService(ctrl),
		users:          repomocks.NewMockUserService(ctrl),
	}

	return service.NewParkingService(fakeTx{}, d.events, d.repo, d.cache, d.photos, d.bookingPayment, d.users), d
}

func ptr[T any](v T) *T { return &v }

// storedParking is a listing as the repository returns it: hourly pricing,
// an entry code, a description.
func storedParking(ownerID uuid.UUID) *aggregate.Parking {
	return &aggregate.Parking{
		ID:             entity.ParkingID(uuid.New()),
		OwnerID:        entity.UserID(ownerID),
		Title:          "Garage",
		Description:    ptr("Near the metro"),
		Location:       &entity.Location{Address: "1 Main St", Latitude: 50.45, Longitude: 30.52},
		SpotType:       entity.SpotTypeGarage,
		MaxVehicleSize: entity.VehicleSizeSUV,
		Rate:           entity.ParkingRate{HourlyRate: ptr(3.5), DailyRate: nil, MinimumBookingDurationHours: 2},
		Rules: &entity.AccessRules{
			EntryInstructions:         ptr("Ring twice"),
			NoOvernightParking:        false,
			OvernightRemovalTime:      nil,
			RequiresCallBeforeArrival: false,
			CallBeforeArrivalMinutes:  nil,
			RequiresEntryCode:         true,
			EntryCode:                 ptr("1234"),
		},
		CreatedAt: time.Now().Add(-time.Hour),
		UpdatedAt: time.Now().Add(-time.Hour),
	}
}

// expectRead sets up GetParking's reads: a cache miss, the database, the
// cache refill and the photo list.
func (d parkingDeps) expectRead(p *aggregate.Parking) {
	d.cache.EXPECT().GetParkingByID(gomock.Any(), p.ID.UUID()).Return(nil, errCacheMiss)
	d.repo.EXPECT().GetParkingByID(gomock.Any(), p.ID.UUID()).
		Return(&dto.Parking{Parking: p, Stats: &dto.ParkingStats{RatingAvg: nil, RatingCount: 0, TotalBookings: 0}}, nil)
	d.cache.EXPECT().SetParking(gomock.Any(), gomock.Any()).Return(nil)
	d.photos.EXPECT().GetByParkingID(gomock.Any(), p.ID.UUID()).Return(nil, nil)
}

// expectUpdate runs the service's apply func against stored, as the
// repository does inside its transaction.
func (d parkingDeps) expectUpdate(stored *aggregate.Parking) {
	d.repo.EXPECT().UpdateParking(inTx(), stored.ID.UUID(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ uuid.UUID, apply func(*aggregate.Parking) error) error {
			return apply(stored)
		})
}

// expectPublished sets up what follows a successful update: the listing and its photos are read
// back in the same transaction and published.
func (d parkingDeps) expectPublished(t *testing.T, stored *aggregate.Parking) {
	t.Helper()

	d.repo.EXPECT().GetParkingByID(inTx(), stored.ID.UUID()).Return(withListing(stored), nil)
	d.photos.EXPECT().GetByParkingID(inTx(), stored.ID.UUID()).Return(nil, nil)
	expectListingChanged(t, d.events, stored, nil)
}

func expectAppError(t *testing.T, err, sentinel error) {
	t.Helper()

	var appErr *errs.AppError
	if !errors.As(err, &appErr) || !errors.Is(err, sentinel) {
		t.Fatalf("expected an AppError wrapping %v, got %v", sentinel, err)
	}
}

func TestUpdateParking_MergesOnlySentFields(t *testing.T) {
	t.Parallel()

	svc, d := newParkingService(t)
	ownerID := uuid.New()
	stored := storedParking(ownerID)
	before := stored.UpdatedAt

	d.expectUpdate(stored)
	d.expectPublished(t, stored)
	d.cache.EXPECT().InvalidateParking(gomock.Any(), stored.ID.UUID()).Return(nil)
	d.expectRead(stored)

	got, err := svc.UpdateParking(t.Context(), service.Caller{UserID: ownerID, Role: auth.RoleOwner}, stored.ID.UUID(),
		dto.UpdateListingInput{
			Title:          nil,
			Description:    ptr(""),
			SpotType:       nil,
			MaxVehicleSize: ptr("van"),
			Location:       nil,
			Pricing:        &dto.UpdatePricingInput{HourlyRate: nil, DailyRate: ptr(20.0), MinimumBookingDurationHours: nil},
			Rules: &dto.UpdateRulesInput{
				NoOvernightParking: ptr(true), OvernightRemovalTime: ptr("07:30"),
				RequiresCallBeforeArrival: nil, CallBeforeArrivalMinutes: nil,
				RequiresEntryCode: nil, EntryCode: ptr("9999"), EntryInstructions: nil,
			},
		})
	if err != nil {
		t.Fatalf("UpdateParking: %v", err)
	}

	p := got.Parking

	if p.Title != "Garage" || p.SpotType != entity.SpotTypeGarage || p.Location.Address != "1 Main St" {
		t.Errorf("unsent details changed: %+v", p)
	}

	if p.Description != nil || p.MaxVehicleSize != entity.VehicleSizeVan {
		t.Errorf("sent details not applied: description %v, size %v", p.Description, p.MaxVehicleSize)
	}

	if *p.Rate.HourlyRate != 3.5 || *p.Rate.DailyRate != 20 || p.Rate.MinimumBookingDurationHours != 2 {
		t.Errorf("pricing not merged: %+v", p.Rate)
	}

	r := p.Rules
	if !r.RequiresEntryCode || *r.EntryCode != "9999" || *r.EntryInstructions != "Ring twice" ||
		!r.NoOvernightParking || r.OvernightRemovalTime.Format("15:04") != "07:30" || r.RequiresCallBeforeArrival {
		t.Errorf("rules not merged: %+v", r)
	}

	if !p.UpdatedAt.After(before) {
		t.Errorf("updated_at not bumped")
	}
}

func TestUpdateParking_LocationIsReplacedWhole(t *testing.T) {
	t.Parallel()

	svc, d := newParkingService(t)
	stored := storedParking(uuid.New())

	d.expectUpdate(stored)
	d.expectPublished(t, stored)
	d.cache.EXPECT().InvalidateParking(gomock.Any(), gomock.Any()).Return(nil)
	d.expectRead(stored)

	_, err := svc.UpdateParking(t.Context(), service.Caller{UserID: stored.OwnerID.UUID(), Role: auth.RoleOwner}, stored.ID.UUID(),
		dto.UpdateListingInput{Location: &dto.LocationInput{Address: "2 Side St", Latitude: 10, Longitude: 20}})
	if err != nil {
		t.Fatalf("UpdateParking: %v", err)
	}

	if *stored.Location != (entity.Location{Address: "2 Side St", Latitude: 10, Longitude: 20}) {
		t.Fatalf("location not replaced: %+v", stored.Location)
	}
}

func TestUpdateParking_AdminMayUpdateAnyListing(t *testing.T) {
	t.Parallel()

	svc, d := newParkingService(t)
	stored := storedParking(uuid.New())

	d.expectUpdate(stored)
	d.expectPublished(t, stored)
	d.cache.EXPECT().InvalidateParking(gomock.Any(), gomock.Any()).Return(nil)
	d.expectRead(stored)

	_, err := svc.UpdateParking(t.Context(), service.Caller{UserID: uuid.New(), Role: auth.RoleAdmin}, stored.ID.UUID(),
		dto.UpdateListingInput{Title: ptr("Renamed")})
	if err != nil || stored.Title != "Renamed" {
		t.Fatalf("admin update failed: %v, title %q", err, stored.Title)
	}
}

func TestUpdateParking_Rejections(t *testing.T) {
	t.Parallel()

	ownerCaller := func(p *aggregate.Parking) service.Caller {
		return service.Caller{UserID: p.OwnerID.UUID(), Role: auth.RoleOwner}
	}

	for name, tc := range map[string]struct {
		caller   func(p *aggregate.Parking) service.Caller
		in       dto.UpdateListingInput
		sentinel error
	}{
		"someone else's listing": {
			caller: func(*aggregate.Parking) service.Caller {
				return service.Caller{UserID: uuid.New(), Role: auth.RoleOwner}
			},
			in:       dto.UpdateListingInput{Title: ptr("Mine now")},
			sentinel: errs.ErrorNotOwner,
		},
		"empty title": {
			caller: ownerCaller, in: dto.UpdateListingInput{Title: ptr("")},
			sentinel: errs.ErrorValidationFailed,
		},
		"negative rate": {
			caller: ownerCaller,
			in: dto.UpdateListingInput{Pricing: &dto.UpdatePricingInput{
				HourlyRate: ptr(-1.0), DailyRate: nil, MinimumBookingDurationHours: nil,
			}},
			sentinel: errs.ErrorInvalidParkingPricing,
		},
		"call required without minutes, stored or sent": {
			caller: ownerCaller,
			in: dto.UpdateListingInput{Rules: &dto.UpdateRulesInput{
				RequiresCallBeforeArrival: ptr(true),
			}},
			sentinel: errs.ErrorValidationFailed,
		},
		"removal time not HH:MM": {
			caller: ownerCaller,
			in: dto.UpdateListingInput{Rules: &dto.UpdateRulesInput{
				NoOvernightParking: ptr(true), OvernightRemovalTime: ptr("7am"),
			}},
			sentinel: errs.ErrorInvalidParkingOvernightRemovalTime,
		},
		"unknown spot type": {
			caller: ownerCaller, in: dto.UpdateListingInput{SpotType: ptr("roof")},
			sentinel: errs.ErrorInvalidSpotType,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			svc, d := newParkingService(t)
			stored := storedParking(uuid.New())
			want := *stored

			d.expectUpdate(stored)

			_, err := svc.UpdateParking(t.Context(), tc.caller(stored), stored.ID.UUID(), tc.in)
			expectAppError(t, err, tc.sentinel)

			if stored.Title != want.Title || stored.UpdatedAt != want.UpdatedAt {
				t.Fatalf("rejected update changed the listing: %+v", stored)
			}
		})
	}
}

func TestUpdateParking_MissingListingIsNotFound(t *testing.T) {
	t.Parallel()

	svc, d := newParkingService(t)
	d.repo.EXPECT().UpdateParking(gomock.Any(), gomock.Any(), gomock.Any()).Return(repoerrs.ErrParkingNotFound)

	_, err := svc.UpdateParking(t.Context(), service.Caller{UserID: uuid.New(), Role: auth.RoleOwner}, uuid.New(),
		dto.UpdateListingInput{Title: ptr("x")})
	expectAppError(t, err, errs.ErrorParkingNotFound)
}

func TestUpdateParking_DeadlockIsConcurrentUpdate(t *testing.T) {
	t.Parallel()

	svc, d := newParkingService(t)
	d.repo.EXPECT().UpdateParking(gomock.Any(), gomock.Any(), gomock.Any()).Return(repoerrs.ErrDeadlockDetected)

	_, err := svc.UpdateParking(t.Context(), service.Caller{UserID: uuid.New(), Role: auth.RoleOwner}, uuid.New(),
		dto.UpdateListingInput{Title: ptr("x")})
	expectAppError(t, err, errs.ErrorConcurrentUpdate)
}

func TestGetParking_EntryCode(t *testing.T) {
	t.Parallel()

	ownerID, driverID := uuid.New(), uuid.New()

	for name, tc := range map[string]struct {
		caller   *service.Caller
		checker  func(d parkingDeps, p *aggregate.Parking)
		wantCode bool
	}{
		"owner sees it without asking booking-payment": {
			caller: &service.Caller{UserID: ownerID, Role: auth.RoleOwner}, checker: nil, wantCode: true,
		},
		"admin sees it without asking booking-payment": {
			caller: &service.Caller{UserID: uuid.New(), Role: auth.RoleAdmin}, checker: nil, wantCode: true,
		},
		"driver with an active booking sees it": {
			caller: &service.Caller{UserID: driverID, Role: auth.RoleUser},
			checker: func(d parkingDeps, p *aggregate.Parking) {
				d.bookingPayment.EXPECT().HasActiveBooking(gomock.Any(), driverID, p.ID.UUID()).Return(true, nil)
			},
			wantCode: true,
		},
		"driver without an active booking doesn't": {
			caller: &service.Caller{UserID: driverID, Role: auth.RoleUser},
			checker: func(d parkingDeps, p *aggregate.Parking) {
				d.bookingPayment.EXPECT().HasActiveBooking(gomock.Any(), driverID, p.ID.UUID()).Return(false, nil)
			},
			wantCode: false,
		},
		"driver when booking-payment fails doesn't, and the read succeeds": {
			caller: &service.Caller{UserID: driverID, Role: auth.RoleUser},
			checker: func(d parkingDeps, _ *aggregate.Parking) {
				d.bookingPayment.EXPECT().HasActiveBooking(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(false, errs.ErrDependencyUnavailable("try again later", errCacheMiss))
			},
			wantCode: false,
		},
		"anonymous caller doesn't, without asking booking-payment": {
			caller: nil, checker: nil, wantCode: false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			svc, d := newParkingService(t)
			stored := storedParking(ownerID)
			d.expectRead(stored)

			if tc.checker != nil {
				tc.checker(d, stored)
			}

			got, err := svc.GetParking(t.Context(), stored.ID.UUID(), tc.caller)
			if err != nil {
				t.Fatalf("GetParking: %v", err)
			}

			if hasCode := got.Parking.Rules.EntryCode != nil; hasCode != tc.wantCode {
				t.Fatalf("entry code shown = %v, want %v", hasCode, tc.wantCode)
			}

			if !got.Parking.Rules.RequiresEntryCode || got.Parking.Rules.EntryInstructions == nil {
				t.Fatalf("hiding the code must keep the other rules: %+v", got.Parking.Rules)
			}

			if stored.Rules.EntryCode == nil {
				t.Fatalf("hiding the code changed the stored (cached) rules")
			}
		})
	}
}

func TestGetParking_ListingWithoutCodeDoesntAskBookingPayment(t *testing.T) {
	t.Parallel()

	svc, d := newParkingService(t)
	stored := storedParking(uuid.New())
	stored.Rules.RequiresEntryCode, stored.Rules.EntryCode = false, nil
	d.expectRead(stored)

	if _, err := svc.GetParking(t.Context(), stored.ID.UUID(), &service.Caller{UserID: uuid.New(), Role: auth.RoleUser}); err != nil {
		t.Fatalf("GetParking: %v", err)
	}
}

func TestGetParking_CacheHitAndPhotoIDs(t *testing.T) {
	t.Parallel()

	svc, d := newParkingService(t)
	stored := storedParking(uuid.New())
	first, cover, third := uuid.New(), uuid.New(), uuid.New()

	d.cache.EXPECT().GetParkingByID(gomock.Any(), stored.ID.UUID()).Return(&dto.Parking{Parking: stored, Stats: nil, PhotoIDs: nil}, nil)
	// In display order; the cover was set without moving it.
	d.photos.EXPECT().GetByParkingID(gomock.Any(), stored.ID.UUID()).
		Return([]*aggregate.ParkingPhoto{
			{ID: first, ParkingID: stored.ID, Photo: nil, IsCover: false, SortOrder: 1},
			{ID: cover, ParkingID: stored.ID, Photo: nil, IsCover: true, SortOrder: 2},
			{ID: third, ParkingID: stored.ID, Photo: nil, IsCover: false, SortOrder: 3},
		}, nil)

	got, err := svc.GetParking(t.Context(), stored.ID.UUID(), nil)
	if err != nil {
		t.Fatalf("GetParking: %v", err)
	}

	if want := []uuid.UUID{cover, first, third}; !slices.Equal(got.PhotoIDs, want) {
		t.Fatalf("photo ids %v, want the cover first then display order %v", got.PhotoIDs, want)
	}
}

func TestGetParking_NotFound(t *testing.T) {
	t.Parallel()

	svc, d := newParkingService(t)
	d.cache.EXPECT().GetParkingByID(gomock.Any(), gomock.Any()).Return(nil, errCacheMiss)
	d.repo.EXPECT().GetParkingByID(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrParkingNotFound)

	_, err := svc.GetParking(t.Context(), uuid.New(), nil)
	expectAppError(t, err, errs.ErrorParkingNotFound)
}

func TestCreateListing(t *testing.T) {
	t.Parallel()

	in := dto.CreateListingInput{
		Title: "Garage", Description: nil, SpotType: "garage", MaxVehicleSize: "suv",
		Location: dto.LocationInput{Address: "1 Main St", Latitude: 50.45, Longitude: 30.52},
		Pricing:  dto.PricingInput{HourlyRate: ptr(3.5), DailyRate: nil, MinimumBookingDurationHours: 1},
		Rules: dto.RulesInput{
			NoOvernightParking: true, OvernightRemovalTime: ptr("07:00"),
			RequiresCallBeforeArrival: false, CallBeforeArrivalMinutes: nil,
			RequiresEntryCode: true, EntryCode: ptr("1234"), EntryInstructions: nil,
		},
	}

	t.Run("stores the caller's listing", func(t *testing.T) {
		t.Parallel()

		svc, d := newParkingService(t)
		ownerID := uuid.New()

		var stored *aggregate.Parking

		d.users.EXPECT().UserExists(gomock.Any(), ownerID).Return(true, nil)
		d.repo.EXPECT().CreateParking(inTx(), gomock.Any()).DoAndReturn(func(_ context.Context, p *aggregate.Parking) error {
			stored = p

			if p.OwnerID.UUID() != ownerID || p.Rules.OvernightRemovalTime.Format("15:04") != "07:00" {
				t.Errorf("unexpected listing %+v", p)
			}

			return nil
		})
		d.events.EXPECT().ListingChanged(inTx(), gomock.Any(), nil).
			DoAndReturn(func(_ context.Context, p *aggregate.Parking, _ *uuid.UUID) error {
				if p != stored {
					t.Errorf("published %+v, not the stored listing", p)
				}

				return nil
			})

		got, err := svc.CreateListing(t.Context(), ownerID, in)
		if err != nil {
			t.Fatalf("CreateListing: %v", err)
		}

		if got.Stats == nil || got.Stats.RatingAvg != nil || got.PhotoIDs == nil {
			t.Fatalf("a new listing has empty stats and photos: %+v", got)
		}
	})

	t.Run("nothing is stored unless the owner exists", func(t *testing.T) {
		t.Parallel()

		unavailable := errs.ErrDependencyUnavailable("try again later", errCacheMiss)

		for name, tt := range map[string]struct {
			exists bool
			err    error
			want   error
		}{
			"deleted account":          {exists: false, err: nil, want: errs.ErrorOwnerNotFound},
			"user service unavailable": {exists: false, err: unavailable, want: errs.ErrorDependencyUnavailable},
		} {
			svc, d := newParkingService(t) // the repository is never called
			d.users.EXPECT().UserExists(gomock.Any(), gomock.Any()).Return(tt.exists, tt.err)

			if _, err := svc.CreateListing(t.Context(), uuid.New(), in); !errors.Is(err, tt.want) {
				t.Errorf("%s: got %v, want %v", name, err, tt.want)
			}
		}
	})

	t.Run("entry code required but missing is a 400", func(t *testing.T) {
		t.Parallel()

		svc, _ := newParkingService(t)
		bad := in
		bad.Rules.EntryCode = nil

		_, err := svc.CreateListing(t.Context(), uuid.New(), bad)

		var appErr *errs.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected an AppError, got %v", err)
		}
	})
}

func TestDeleteParking(t *testing.T) {
	t.Parallel()

	t.Run("owner deletes", func(t *testing.T) {
		t.Parallel()

		svc, d := newParkingService(t)
		stored := storedParking(uuid.New())

		d.cache.EXPECT().GetParkingByID(gomock.Any(), stored.ID.UUID()).Return(&dto.Parking{Parking: stored, Stats: nil, PhotoIDs: nil}, nil)
		deleted := dto.DeletedListing{ID: stored.ID.UUID(), OwnerID: stored.OwnerID.UUID(), Title: stored.Title}
		d.repo.EXPECT().DeleteParking(inTx(), stored.ID.UUID()).Return(&deleted, nil)
		d.events.EXPECT().ListingDeleted(inTx(), deleted, dto.DeletedByOwner).Return(nil)
		d.cache.EXPECT().InvalidateParking(gomock.Any(), stored.ID.UUID()).Return(nil)

		if err := svc.DeleteParking(t.Context(), service.Caller{UserID: stored.OwnerID.UUID(), Role: auth.RoleOwner},
			stored.ID.UUID()); err != nil {
			t.Fatalf("DeleteParking: %v", err)
		}
	})

	t.Run("an admin's deletion says so", func(t *testing.T) {
		t.Parallel()

		svc, d := newParkingService(t)
		stored := storedParking(uuid.New())

		d.cache.EXPECT().GetParkingByID(gomock.Any(), stored.ID.UUID()).Return(withListing(stored), nil)
		d.repo.EXPECT().DeleteParking(inTx(), stored.ID.UUID()).Return(&dto.DeletedListing{}, nil)
		d.events.EXPECT().ListingDeleted(inTx(), gomock.Any(), dto.DeletedByAdmin).Return(nil)
		d.cache.EXPECT().InvalidateParking(gomock.Any(), stored.ID.UUID()).Return(nil)

		if err := svc.DeleteParking(t.Context(), service.Caller{UserID: uuid.New(), Role: auth.RoleAdmin},
			stored.ID.UUID()); err != nil {
			t.Fatalf("DeleteParking: %v", err)
		}
	})

	t.Run("an event that can't be saved fails the deletion", func(t *testing.T) {
		t.Parallel()

		svc, d := newParkingService(t)
		stored := storedParking(uuid.New())

		d.cache.EXPECT().GetParkingByID(gomock.Any(), stored.ID.UUID()).Return(withListing(stored), nil)
		d.repo.EXPECT().DeleteParking(gomock.Any(), gomock.Any()).Return(&dto.DeletedListing{}, nil)
		d.events.EXPECT().ListingDeleted(gomock.Any(), gomock.Any(), gomock.Any()).Return(errOutbox)

		err := svc.DeleteParking(t.Context(), service.Caller{UserID: stored.OwnerID.UUID(), Role: auth.RoleOwner}, stored.ID.UUID())
		expectAppError(t, err, errs.ErrorInternal)
	})

	t.Run("someone else is forbidden", func(t *testing.T) {
		t.Parallel()

		svc, d := newParkingService(t)
		stored := storedParking(uuid.New())

		d.cache.EXPECT().GetParkingByID(gomock.Any(), stored.ID.UUID()).Return(&dto.Parking{Parking: stored, Stats: nil, PhotoIDs: nil}, nil)

		err := svc.DeleteParking(t.Context(), service.Caller{UserID: uuid.New(), Role: auth.RoleUser}, stored.ID.UUID())
		expectAppError(t, err, errs.ErrorNotOwner)
	})
}

func TestDeleteOwnerListings(t *testing.T) {
	t.Parallel()

	ownerID := uuid.New()
	listings := []dto.DeletedListing{
		{ID: uuid.New(), OwnerID: ownerID, Title: "Garage"},
		{ID: uuid.New(), OwnerID: ownerID, Title: "Driveway"},
	}

	t.Run("publishes and uncaches each listing", func(t *testing.T) {
		t.Parallel()

		svc, d := newParkingService(t)
		d.repo.EXPECT().DeleteParkingsByOwner(inTx(), ownerID).Return(listings, nil)

		for _, listing := range listings {
			d.events.EXPECT().ListingDeleted(inTx(), listing, dto.DeletedWithAccount).Return(nil)
			d.cache.EXPECT().InvalidateParking(gomock.Any(), listing.ID).Return(nil)
		}

		if err := svc.DeleteOwnerListings(t.Context(), ownerID); err != nil {
			t.Fatalf("DeleteOwnerListings: %v", err)
		}
	})

	t.Run("a second time there is nothing to do", func(t *testing.T) {
		t.Parallel()

		svc, d := newParkingService(t)
		d.repo.EXPECT().DeleteParkingsByOwner(inTx(), ownerID).Return(nil, nil)

		if err := svc.DeleteOwnerListings(t.Context(), ownerID); err != nil {
			t.Fatalf("DeleteOwnerListings: %v", err)
		}
	})

	t.Run("an event that can't be saved fails them all", func(t *testing.T) {
		t.Parallel()

		svc, d := newParkingService(t)
		d.repo.EXPECT().DeleteParkingsByOwner(inTx(), ownerID).Return(listings, nil)
		d.events.EXPECT().ListingDeleted(gomock.Any(), gomock.Any(), gomock.Any()).Return(errOutbox)

		expectAppError(t, svc.DeleteOwnerListings(t.Context(), ownerID), errs.ErrorInternal)
	})
}

func TestSetBookingCount(t *testing.T) {
	t.Parallel()

	svc, d := newParkingService(t)
	parkingID := uuid.New()
	d.repo.EXPECT().SetBookingCount(gomock.Any(), parkingID, 7).Return(nil)
	d.cache.EXPECT().InvalidateParking(gomock.Any(), parkingID).Return(nil)

	if err := svc.SetBookingCount(t.Context(), parkingID, 7); err != nil {
		t.Fatalf("SetBookingCount: %v", err)
	}
}
