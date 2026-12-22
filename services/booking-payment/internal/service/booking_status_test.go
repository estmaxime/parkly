package service_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/booking-payment/internal/repository/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
)

type role int

const (
	roleDriver role = iota
	roleOwner
	roleAdmin
	roleStranger
)

func (r role) String() string {
	return [...]string{"driver", "owner", "admin", "stranger"}[r]
}

var allStatuses = []entity.BookingStatus{
	entity.BookingStatusPending, entity.BookingStatusActive, entity.BookingStatusCompleted,
	entity.BookingStatusCancelled, entity.BookingStatusRejected,
}

// transitionTable is the whole table: who may take each action, from which
// statuses, to which status, and whether it calls the booking off.
var transitionTable = map[service.BookingAction]struct {
	from    []entity.BookingStatus
	to      entity.BookingStatus
	actors  []role
	callOff bool
}{
	service.BookingActionCancel: {
		from: []entity.BookingStatus{entity.BookingStatusPending, entity.BookingStatusActive}, to: entity.BookingStatusCancelled,
		actors: []role{roleDriver, roleAdmin}, callOff: true,
	},
	service.BookingActionConfirm: {
		from: []entity.BookingStatus{entity.BookingStatusPending}, to: entity.BookingStatusActive,
		actors: []role{roleOwner, roleAdmin}, callOff: false,
	},
	service.BookingActionReject: {
		from: []entity.BookingStatus{entity.BookingStatusPending}, to: entity.BookingStatusRejected,
		actors: []role{roleOwner, roleAdmin}, callOff: true,
	},
	service.BookingActionComplete: {
		from: []entity.BookingStatus{entity.BookingStatusActive}, to: entity.BookingStatusCompleted,
		actors: []role{roleAdmin}, callOff: false,
	},
}

// expectCallOff expects the first step of calling booking off: the status, and the
// booking count of a cancelled one, in one transaction.
func (f bookingFixture) expectCallOff(
	booking *aggregate.Booking, from, to entity.BookingStatus, reason entity.CallOffReason,
) {
	f.repo.EXPECT().CallOff(inTx(), booking.ID, from, to, reason).Return(nil)

	if to == entity.BookingStatusCancelled {
		f.expectCount(booking.ParkingID, 3)
	}
}

// expectFinished expects the other two: the refund, then the event with what was paid back.
func (f bookingFixture) expectFinished(booking *aggregate.Booking, refunded bool, refund *entity.Money) {
	gomock.InOrder(
		f.refunder.EXPECT().RefundBookingPayment(notInTx(), sameBooking(booking)).Return(refunded, nil),
		f.repo.EXPECT().FinishCallOff(inTx(), booking.ID).Return(true, nil),
		f.events.EXPECT().BookingCalledOff(inTx(), sameBooking(booking), gomock.Eq(refund)).Return(nil),
	)
}

func sameBooking(want *aggregate.Booking) gomock.Matcher {
	return gomock.Cond(func(got *aggregate.Booking) bool { return got.ID == want.ID })
}

func contains[T comparable](items []T, item T) bool {
	for _, it := range items {
		if it == item {
			return true
		}
	}

	return false
}

// TestChangeBookingStatus_TransitionTable runs every action, from every status,
// for every kind of caller: allowed callers move allowed statuses (refunding
// where the table says so), other statuses are 409, other callers are 403
// whatever the status.
func TestChangeBookingStatus_TransitionTable(t *testing.T) {
	t.Parallel()

	for action, rule := range transitionTable {
		for _, from := range allStatuses {
			for _, r := range []role{roleDriver, roleOwner, roleAdmin, roleStranger} {
				t.Run(string(action)+"/"+string(from)+"/"+r.String(), func(t *testing.T) {
					t.Parallel()

					runTransition(t, action, from, r, rule.to, contains(rule.actors, r), contains(rule.from, from), rule.callOff)
				})
			}
		}
	}
}

func runTransition(
	t *testing.T, action service.BookingAction, from entity.BookingStatus, r role,
	to entity.BookingStatus, allowedCaller, allowedStatus, callOff bool,
) {
	t.Helper()

	f := newBookingFixture(t)
	driverID, ownerID := uuid.New(), uuid.New()
	booking := testBooking(driverID, from)
	booking.OwnerID = entity.UserID(ownerID)
	parking := testParking(ownerID, dto.ParkingRate{})

	caller := map[role]dto.Caller{
		roleDriver:   {ID: driverID, Admin: false},
		roleOwner:    {ID: ownerID, Admin: false},
		roleAdmin:    {ID: uuid.New(), Admin: true},
		roleStranger: {ID: uuid.New(), Admin: false},
	}[r]

	f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
	// The owner is looked up for access checks and for the driver's entry code.
	f.parkingOperation.EXPECT().GetParking(gomock.Any(), booking.ParkingID.UUID()).Return(parking, nil).AnyTimes()

	if allowedCaller && allowedStatus {
		reason := map[role]entity.CallOffReason{
			roleDriver: entity.CallOffByDriver, roleOwner: entity.CallOffByOwner, roleAdmin: entity.CallOffByAdmin,
			roleStranger: "", // never allowed
		}[r]

		switch {
		case callOff:
			f.expectCallOff(booking, from, to, reason)
			f.expectFinished(booking, false, nil)
		case to == entity.BookingStatusActive:
			f.repo.EXPECT().Confirm(inTx(), booking.ID).Return(nil, nil)
			f.events.EXPECT().BookingConfirmed(inTx(), booking, booking.StartTime.Add(-2*time.Hour)).Return(nil)
		default:
			f.repo.EXPECT().ChangeStatus(gomock.Any(), booking.ID, from, to).Return(nil)
		}
	}

	info, err := f.svc.ChangeBookingStatus(t.Context(), booking.ID.UUID(), action, caller)

	switch {
	case !allowedCaller:
		expectErr(t, err, errs.ErrorNotOwner)
	case !allowedStatus:
		expectErr(t, err, errs.ErrorStatusChangeNotAllowed)
	case err != nil:
		t.Fatalf("ChangeBookingStatus: %v", err)
	case info.Booking.Status != to:
		t.Fatalf("expected status %s, got %s", to, info.Booking.Status)
	}
}

func TestChangeBookingStatus_Rules(t *testing.T) {
	t.Parallel()

	t.Run("an unknown action is 400", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		_, err := f.svc.ChangeBookingStatus(t.Context(), uuid.New(), "archive", dto.Caller{ID: uuid.New(), Admin: true})
		expectErr(t, err, errs.ErrorValidationFailed)
	})

	t.Run("the driver can't cancel within two hours of the start; an admin can", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusActive)
		booking.StartTime = time.Now().Add(time.Hour)
		booking.EndTime = booking.StartTime.Add(time.Hour)

		f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil).Times(2)

		_, err := f.svc.ChangeBookingStatus(t.Context(), booking.ID.UUID(), service.BookingActionCancel, dto.Caller{ID: driverID, Admin: false})
		expectErr(t, err, errs.ErrorValidationFailed)

		f.expectCallOff(booking, entity.BookingStatusActive, entity.BookingStatusCancelled, entity.CallOffByAdmin)
		f.expectFinished(booking, false, nil)

		if _, err = f.svc.ChangeBookingStatus(t.Context(), booking.ID.UUID(), service.BookingActionCancel,
			dto.Caller{ID: uuid.New(), Admin: true}); err != nil {
			t.Fatalf("admin cancel: %v", err)
		}
	})

	for name, repoErr := range map[string]error{
		"another request changed it first": repoerrs.ErrBookingStatusChanged,
		"a deadlock was broken":            repoerrs.ErrDeadlockDetected,
	} {
		t.Run("409 try again when "+name, func(t *testing.T) {
			t.Parallel()

			f := newBookingFixture(t)
			ownerID := uuid.New()
			booking := testBooking(uuid.New(), entity.BookingStatusPending)
			f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
			f.parkingOperation.EXPECT().GetParking(gomock.Any(), booking.ParkingID.UUID()).Return(testParking(ownerID, dto.ParkingRate{}), nil)
			f.repo.EXPECT().Confirm(gomock.Any(), booking.ID).Return(nil, repoErr)

			_, err := f.svc.ChangeBookingStatus(t.Context(), booking.ID.UUID(), service.BookingActionConfirm, dto.Caller{ID: ownerID, Admin: false})
			expectErr(t, err, errs.ErrorConcurrentUpdate)
		})
	}
}
