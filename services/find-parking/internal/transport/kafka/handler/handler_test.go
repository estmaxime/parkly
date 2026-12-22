package handler_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/estmaxime/parkly/services/shared/kafka"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"
	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"

	"github.com/estmaxime/parkly/services/find-parking/internal/domain/entity"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/errs"
	"github.com/estmaxime/parkly/services/find-parking/internal/transport/kafka/handler"
)

func ptr[T any](v T) *T { return &v }

// fakeIndex records what was written to it.
type fakeIndex struct {
	saved   []dto.Listing
	deleted []uuid.UUID
	ratings map[uuid.UUID]dto.Rating
	counts  map[uuid.UUID]int
	err     error
}

func (f *fakeIndex) SaveListing(_ context.Context, listing dto.Listing) error {
	f.saved = append(f.saved, listing)

	return f.err
}

func (f *fakeIndex) DeleteListing(_ context.Context, id uuid.UUID) error {
	f.deleted = append(f.deleted, id)

	return f.err
}

func (f *fakeIndex) SaveRating(_ context.Context, id uuid.UUID, rating dto.Rating) error {
	f.ratings = map[uuid.UUID]dto.Rating{id: rating}

	return f.err
}

func (f *fakeIndex) SaveBookingCount(_ context.Context, id uuid.UUID, total int) error {
	f.counts = map[uuid.UUID]int{id: total}

	return f.err
}

func changed(edit func(e *parkingoperationv1.ListingChanged)) *parkingoperationv1.ListingEvent {
	e := &parkingoperationv1.ListingChanged{
		ParkingId: "8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0001", OwnerId: uuid.NewString(), Title: "Garage",
		Description:    ptr("Near the metro"),
		Location:       &parkingoperationv1.Location{Address: "1 Main St", Latitude: 50.45, Longitude: 30.52},
		SpotType:       parkingoperationv1.SpotType_SPOT_TYPE_ELECTRIC_VEHICLE,
		MaxVehicleSize: parkingoperationv1.VehicleSize_VEHICLE_SIZE_VAN,
		Rate:           &parkingoperationv1.ParkingRate{HourlyRateCents: ptr(int64(115)), MinimumBookingDurationHours: 2},
		CoverPhotoId:   ptr("c0ffee00-0000-4000-8000-000000000001"),
		CreatedAt:      timestamppb.New(time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)),
		UpdatedAt:      timestamppb.New(time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)),
	}
	edit(e)

	return &parkingoperationv1.ListingEvent{Event: &parkingoperationv1.ListingEvent_ListingChanged{ListingChanged: e}}
}

func TestHandler_ListingChanged(t *testing.T) {
	t.Parallel()

	index := &fakeIndex{}
	if err := handler.New(index).ListingEvent(t.Context(), kafka.Meta{},
		changed(func(*parkingoperationv1.ListingChanged) {})); err != nil {
		t.Fatalf("ListingEvent: %v", err)
	}

	want := dto.Listing{
		ID: uuid.MustParse("8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0001"), Title: "Garage", Description: ptr("Near the metro"),
		Location: entity.Location{Address: "1 Main St", Latitude: 50.45, Longitude: 30.52},
		SpotType: entity.SpotTypeElectricVehicle, MaxVehicleSize: entity.VehicleSizeVan,
		Rate:         entity.ParkingRate{HourlyRate: ptr(1.15), DailyRate: nil, MinimumBookingDurationHours: 2},
		CoverPhotoID: ptr(uuid.MustParse("c0ffee00-0000-4000-8000-000000000001")),
		CreatedAt:    time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC),
	}
	if len(index.saved) != 1 || !reflect.DeepEqual(index.saved[0], want) {
		t.Errorf("saved %+v, want %+v", index.saved, want)
	}
}

func TestHandler_ListingEvent_Outcomes(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	valid := changed(func(*parkingoperationv1.ListingChanged) {})
	deleted := func(id string) *parkingoperationv1.ListingEvent {
		return &parkingoperationv1.ListingEvent{Event: &parkingoperationv1.ListingEvent_ListingDeleted{
			ListingDeleted: &parkingoperationv1.ListingDeleted{ParkingId: id},
		}}
	}

	for name, tc := range map[string]struct {
		event          *parkingoperationv1.ListingEvent
		err            error
		saved, deleted int
		wantErr        bool
		permanent      bool
	}{
		"deleted listing":         {event: deleted(id.String()), deleted: 1},
		"deleted with a bad id":   {event: deleted("nowhere"), wantErr: true, permanent: true},
		"unknown event":           {event: &parkingoperationv1.ListingEvent{}},
		"a failure is retried":    {event: valid, err: errs.ErrInternal("down", nil), saved: 1, wantErr: true},
		"refused by the index":    {event: valid, err: errs.ErrInvalidInput("no rate", nil), saved: 1, wantErr: true, permanent: true},
		"nowhere to be found":     {event: changed(func(e *parkingoperationv1.ListingChanged) { e.Location = nil })},
		"bad id":                  {event: changed(func(e *parkingoperationv1.ListingChanged) { e.ParkingId = "x" }), wantErr: true, permanent: true},
		"bad cover id":            {event: changed(func(e *parkingoperationv1.ListingChanged) { e.CoverPhotoId = ptr("x") }), wantErr: true, permanent: true},
		"a newer spot type":       {event: changed(func(e *parkingoperationv1.ListingChanged) { e.SpotType = 99 }), wantErr: true, permanent: true},
		"a newer vehicle size":    {event: changed(func(e *parkingoperationv1.ListingChanged) { e.MaxVehicleSize = 99 }), wantErr: true, permanent: true},
		"no rate isn't a crash":   {event: changed(func(e *parkingoperationv1.ListingChanged) { e.Rate = nil }), saved: 1},
		"no cover while no photo": {event: changed(func(e *parkingoperationv1.ListingChanged) { e.CoverPhotoId = nil }), saved: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			index := &fakeIndex{err: tc.err}

			err := handler.New(index).ListingEvent(t.Context(), kafka.Meta{}, tc.event)
			if (err != nil) != tc.wantErr || kafka.IsPermanent(err) != tc.permanent {
				t.Errorf("ListingEvent() = %v, want an error: %t, a permanent one: %t", err, tc.wantErr, tc.permanent)
			}

			if len(index.saved) != tc.saved || len(index.deleted) != tc.deleted {
				t.Errorf("saved %d and deleted %d listings, want %d and %d",
					len(index.saved), len(index.deleted), tc.saved, tc.deleted)
			}
		})
	}
}

func TestHandler_Stats(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	index := &fakeIndex{}
	h := handler.New(index)

	if err := h.ListingRatingChanged(t.Context(), kafka.Meta{}, &parkingoperationv1.ListingRatingChanged{
		ParkingId: id.String(), Average: 4.33, Count: 3, EasyAccess: true, Safe: false, AccurateListing: true, GreatHost: false, Clean: true,
	}); err != nil {
		t.Fatalf("ListingRatingChanged: %v", err)
	}

	want := dto.Rating{Average: 4.33, Count: 3, Perks: entity.ParkingPerks{
		EasyAccess: true, Safe: false, AccurateListing: true, GreatHost: false, Clean: true,
	}}
	if index.ratings[id] != want {
		t.Errorf("saved the ratings %+v", index.ratings)
	}

	if err := h.BookingCountChanged(t.Context(), kafka.Meta{},
		&bookingpaymentv1.BookingCountChanged{ParkingId: id.String(), TotalBookings: 12}); err != nil {
		t.Fatalf("BookingCountChanged: %v", err)
	}

	if index.counts[id] != 12 {
		t.Errorf("saved the counts %v", index.counts)
	}

	if err := h.ListingRatingChanged(t.Context(), kafka.Meta{}, &parkingoperationv1.ListingRatingChanged{}); !kafka.IsPermanent(err) {
		t.Errorf("ListingRatingChanged() without an id = %v, want a permanent error", err)
	}

	index.err = errors.New("database is down")

	err := h.BookingCountChanged(t.Context(), kafka.Meta{}, &bookingpaymentv1.BookingCountChanged{ParkingId: id.String()})
	if err == nil || kafka.IsPermanent(err) {
		t.Errorf("BookingCountChanged() = %v, want an error that is tried again", err)
	}
}
