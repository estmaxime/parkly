package application

import (
	"context"
	"errors"
	"testing"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type bookingRepoStub struct {
	booking       *aggregate.Booking
	statusChanges []bookingStatusChange
}

type bookingStatusChange struct {
	id     entity.BookingID
	status entity.BookingStatus
}

func (r *bookingRepoStub) Create(_ context.Context, booking *aggregate.Booking) (uuid.UUID, error) {
	r.booking = booking
	return booking.ID.UUID(), nil
}

func (r *bookingRepoStub) GetByID(_ context.Context, bookingID entity.BookingID) (*aggregate.Booking, error) {
	if r.booking != nil && r.booking.ID == bookingID {
		return r.booking, nil
	}
	return nil, errors.New("booking not found")
}

func (r *bookingRepoStub) GetByUserID(_ context.Context, _ entity.UserID, _, _ uint64) ([]*aggregate.Booking, error) {
	return nil, nil
}

func (r *bookingRepoStub) GetByParkingID(_ context.Context, _ entity.ParkingID, _, _ uint64) ([]*aggregate.Booking, error) {
	return nil, nil
}

func (r *bookingRepoStub) GetAll(_ context.Context, _ *appdto.BookingFilter, _, _ uint64) ([]*aggregate.Booking, error) {
	return nil, nil
}

func (r *bookingRepoStub) Delete(_ context.Context, _ entity.BookingID) error {
	return nil
}

func (r *bookingRepoStub) ChangeStatus(_ context.Context, bookingID entity.BookingID, status entity.BookingStatus) error {
	r.statusChanges = append(r.statusChanges, bookingStatusChange{id: bookingID, status: status})
	return nil
}

func (r *bookingRepoStub) GetPendingOverlappingBookings(_ context.Context, _ entity.ParkingID, _, _ time.Time, _ entity.BookingID) ([]*aggregate.Booking, error) {
	return nil, nil
}

type bookingCacheStub struct{}

func (c *bookingCacheStub) GetBookingByID(_ context.Context, _ uuid.UUID) (*aggregate.Booking, error) {
	return nil, errors.New("cache miss")
}

func (c *bookingCacheStub) SetBooking(_ context.Context, _ *aggregate.Booking) error {
	return nil
}

func (c *bookingCacheStub) DeleteBooking(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (c *bookingCacheStub) GetBookingsByUserID(_ context.Context, _ uuid.UUID) ([]*aggregate.Booking, error) {
	return nil, errors.New("cache miss")
}

func (c *bookingCacheStub) SetBookingsByUserID(_ context.Context, _ uuid.UUID, _ []*aggregate.Booking) error {
	return nil
}

func (c *bookingCacheStub) DeleteBookingsByUserID(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (c *bookingCacheStub) InvalidateBooking(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
	return nil
}

type parkingReaderStub struct {
	parking *appdto.Parking
}

func (p *parkingReaderStub) GetParkingByID(_ context.Context, _ uuid.UUID) (*appdto.Parking, error) {
	if p.parking != nil {
		return p.parking, nil
	}
	return nil, errors.New("parking not loaded")
}

type bookingRefunderStub struct {
	err                      error
	called                   bool
	calledBeforeStatusChange bool
	repo                     *bookingRepoStub
}

func (r *bookingRefunderStub) RefundBookingPayment(_ context.Context, _ *aggregate.Booking) error {
	r.called = true
	r.calledBeforeStatusChange = len(r.repo.statusChanges) == 0
	return r.err
}

func TestChangeBookingStatusCancellingRefundsBeforeStatusChange(t *testing.T) {
	userID := uuid.New()
	bookingID := uuid.New()
	repo := &bookingRepoStub{booking: &aggregate.Booking{
		ID:         entity.BookingID(bookingID),
		ParkingID:  entity.ParkingID(uuid.New()),
		UserID:     entity.UserID(userID),
		Status:     entity.BookingStatusPending,
		StartTime:  time.Now().Add(3 * time.Hour),
		EndTime:    time.Now().Add(4 * time.Hour),
		TotalPrice: 10,
	}}
	refunder := &bookingRefunderStub{repo: repo}
	service := NewBookingService(repo, &bookingCacheStub{}, nil, &parkingReaderStub{}, nil, refunder)

	err := service.ChangeBookingStatus(context.Background(), bookingID, string(entity.BookingStatusCancelled), userID, string(entity.UserRoleRegular))
	if err != nil {
		t.Fatalf("ChangeBookingStatus returned error: %v", err)
	}

	if !refunder.called {
		t.Fatal("expected refund to be attempted")
	}
	if !refunder.calledBeforeStatusChange {
		t.Fatal("expected refund to be attempted before booking status change")
	}
	if len(repo.statusChanges) != 1 || repo.statusChanges[0].status != entity.BookingStatusCancelled {
		t.Fatalf("unexpected status changes: %+v", repo.statusChanges)
	}
}

func TestChangeBookingStatusCancellingStopsWhenRefundFails(t *testing.T) {
	userID := uuid.New()
	bookingID := uuid.New()
	refundErr := errors.New("refund failed")
	repo := &bookingRepoStub{booking: &aggregate.Booking{
		ID:         entity.BookingID(bookingID),
		ParkingID:  entity.ParkingID(uuid.New()),
		UserID:     entity.UserID(userID),
		Status:     entity.BookingStatusPending,
		StartTime:  time.Now().Add(3 * time.Hour),
		EndTime:    time.Now().Add(4 * time.Hour),
		TotalPrice: 10,
	}}
	refunder := &bookingRefunderStub{repo: repo, err: refundErr}
	service := NewBookingService(repo, &bookingCacheStub{}, nil, &parkingReaderStub{}, nil, refunder)

	err := service.ChangeBookingStatus(context.Background(), bookingID, string(entity.BookingStatusCancelled), userID, string(entity.UserRoleRegular))
	if !errors.Is(err, refundErr) {
		t.Fatalf("expected refund error, got %v", err)
	}
	if len(repo.statusChanges) != 0 {
		t.Fatalf("expected no booking status change when refund fails, got %+v", repo.statusChanges)
	}
}

func TestChangeBookingStatusRejectingRefundsBeforeStatusChange(t *testing.T) {
	userID := uuid.New()
	ownerID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	repo := &bookingRepoStub{booking: &aggregate.Booking{
		ID:         entity.BookingID(bookingID),
		ParkingID:  entity.ParkingID(parkingID),
		UserID:     entity.UserID(userID),
		Status:     entity.BookingStatusPending,
		StartTime:  time.Now().Add(3 * time.Hour),
		EndTime:    time.Now().Add(4 * time.Hour),
		TotalPrice: 10,
	}}
	refunder := &bookingRefunderStub{repo: repo}
	parkingReader := &parkingReaderStub{
		parking: &appdto.Parking{
			Parking: &aggregate.Parking{
				ID:      entity.ParkingID(parkingID),
				OwnerID: entity.UserID(ownerID),
			},
		},
	}
	service := NewBookingService(repo, &bookingCacheStub{}, nil, parkingReader, nil, refunder)

	err := service.ChangeBookingStatus(context.Background(), bookingID, string(entity.BookingStatusRejected), ownerID, string(entity.OwnerRole))
	if err != nil {
		t.Fatalf("ChangeBookingStatus returned error: %v", err)
	}

	if !refunder.called {
		t.Fatal("expected refund to be attempted")
	}
	if !refunder.calledBeforeStatusChange {
		t.Fatal("expected refund to be attempted before booking status change")
	}
	if len(repo.statusChanges) != 1 || repo.statusChanges[0].status != entity.BookingStatusRejected {
		t.Fatalf("unexpected status changes: %+v", repo.statusChanges)
	}
}

func TestChangeBookingStatusRejectingStopsWhenRefundFails(t *testing.T) {
	userID := uuid.New()
	ownerID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	refundErr := errors.New("refund failed")
	repo := &bookingRepoStub{booking: &aggregate.Booking{
		ID:         entity.BookingID(bookingID),
		ParkingID:  entity.ParkingID(parkingID),
		UserID:     entity.UserID(userID),
		Status:     entity.BookingStatusPending,
		StartTime:  time.Now().Add(3 * time.Hour),
		EndTime:    time.Now().Add(4 * time.Hour),
		TotalPrice: 10,
	}}
	refunder := &bookingRefunderStub{repo: repo, err: refundErr}
	parkingReader := &parkingReaderStub{
		parking: &appdto.Parking{
			Parking: &aggregate.Parking{
				ID:      entity.ParkingID(parkingID),
				OwnerID: entity.UserID(ownerID),
			},
		},
	}
	service := NewBookingService(repo, &bookingCacheStub{}, nil, parkingReader, nil, refunder)

	err := service.ChangeBookingStatus(context.Background(), bookingID, string(entity.BookingStatusRejected), ownerID, string(entity.OwnerRole))
	if !errors.Is(err, refundErr) {
		t.Fatalf("expected refund error, got %v", err)
	}
	if len(repo.statusChanges) != 0 {
		t.Fatalf("expected no booking status change when refund fails, got %+v", repo.statusChanges)
	}
}

func TestChangeBookingStatusCancellingWithinTwoHoursIsRejected(t *testing.T) {
	now := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	userID := uuid.New()
	bookingID := uuid.New()
	repo := &bookingRepoStub{booking: &aggregate.Booking{
		ID:         entity.BookingID(bookingID),
		ParkingID:  entity.ParkingID(uuid.New()),
		UserID:     entity.UserID(userID),
		Status:     entity.BookingStatusPending,
		StartTime:  now.Add(2 * time.Hour),
		EndTime:    now.Add(3 * time.Hour),
		TotalPrice: 10,
	}}
	refunder := &bookingRefunderStub{repo: repo}
	service := NewBookingService(repo, &bookingCacheStub{}, nil, &parkingReaderStub{}, nil, refunder)
	service.now = func() time.Time { return now }

	err := service.ChangeBookingStatus(context.Background(), bookingID, string(entity.BookingStatusCancelled), userID, string(entity.UserRoleRegular))
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
	if refunder.called {
		t.Fatal("expected refund not to be attempted")
	}
	if len(repo.statusChanges) != 0 {
		t.Fatalf("expected no booking status change, got %+v", repo.statusChanges)
	}
}
