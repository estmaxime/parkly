package postgres_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v3"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/booking-payment/internal/repository/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/repository/postgres"
)

func TestBookingRepository_CallOff(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		rows int64
		want error
	}{
		"stores the reason and marks the event as pending": {rows: 1, want: nil},
		"0 rows mean the status changed meanwhile":         {rows: 0, want: repoerrs.ErrBookingStatusChanged},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db, mock := newMockDB(t)
			id := entity.NewBookingID()

			mock.ExpectExec(regexp.QuoteMeta("UPDATE bookings SET status = $1, updated_at = $2, called_off_reason = $3, "+
				"call_off_event_pending = $4 WHERE deleted_at IS NULL AND id = $5 AND status = $6")).
				WithArgs("cancelled", pgxmock.AnyArg(), "driver", true, id.String(), "active").
				WillReturnResult(pgxmock.NewResult("UPDATE", tc.rows))

			err := postgres.NewBookingRepository(db).CallOff(t.Context(), id,
				entity.BookingStatusActive, entity.BookingStatusCancelled, entity.CallOffByDriver)
			if !errors.Is(err, tc.want) {
				t.Errorf("CallOff() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestBookingRepository_UndoCallOff(t *testing.T) {
	t.Parallel()

	const update = "UPDATE bookings SET status = $1, updated_at = $2, called_off_reason = $3, call_off_event_pending = $4 " +
		"WHERE deleted_at IS NULL AND id = $5 AND status = $6 AND call_off_event_pending = $7"

	t.Run("a pending booking, unless its event is published", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		id := entity.NewBookingID()

		mock.ExpectExec(regexp.QuoteMeta(update)).
			WithArgs("pending", pgxmock.AnyArg(), nil, false, id.String(), "rejected", true).
			WillReturnResult(pgxmock.NewResult("UPDATE", 0))

		err := postgres.NewBookingRepository(db).UndoCallOff(t.Context(), id, entity.BookingStatusRejected, entity.BookingStatusPending)
		if !errors.Is(err, repoerrs.ErrBookingStatusChanged) {
			t.Errorf("UndoCallOff() = %v, want ErrBookingStatusChanged", err)
		}
	})

	t.Run("an active booking takes the lock of a confirm", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		id := entity.NewBookingID()

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec("pg_advisory_xact_lock").WithArgs(int32(1), id.UUID()).WillReturnResult(pgxmock.NewResult("SELECT", 1))
		mock.ExpectExec(regexp.QuoteMeta(update)).
			WithArgs("active", pgxmock.AnyArg(), nil, false, id.String(), "cancelled", true).
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		mock.ExpectCommit()

		err := postgres.NewBookingRepository(db).UndoCallOff(t.Context(), id, entity.BookingStatusCancelled, entity.BookingStatusActive)
		if err != nil {
			t.Errorf("UndoCallOff: %v", err)
		}
	})
}

func TestBookingRepository_FinishCallOff(t *testing.T) {
	t.Parallel()

	for name, updated := range map[string]int64{"pending": 1, "published already": 0} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db, mock := newMockDB(t)
			id := entity.NewBookingID()

			// No condition on deleted_at: a deleted user's bookings are finished too.
			mock.ExpectExec(
				"^"+regexp.QuoteMeta("UPDATE bookings SET call_off_event_pending = $1 WHERE call_off_event_pending = $2 AND id = $3")+"$",
			).
				WithArgs(
					false,
					true,
					id.String(),
				).
				WillReturnResult(
					pgxmock.NewResult("UPDATE", updated),
				)

			pending, err := postgres.NewBookingRepository(db).FinishCallOff(t.Context(), id)
			if err != nil || pending != (updated == 1) {
				t.Errorf("FinishCallOff() = %t, %v", pending, err)
			}
		})
	}
}

func TestBookingRepository_CancelOpen(t *testing.T) {
	t.Parallel()

	const open = "deleted_at is null and status in ('pending', 'active') and end_time > $2::timestamptz and "

	now := time.Now()

	t.Run("an account's bookings, after locking their parkings in one order", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		b := newTestBooking()
		b.Status, b.CalledOffReason = entity.BookingStatusCancelled, entity.CallOffAccountDeleted

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec(regexp.QuoteMeta("select pg_advisory_xact_lock($3::int4, key) from (select distinct hashtext(parking_id::text) as key "+
			"from bookings where "+open+"(user_id = $1::uuid or owner_id = $1::uuid) order by key) parkings")).
			WithArgs(b.UserID.UUID(), now, int32(1)).
			WillReturnResult(pgxmock.NewResult("SELECT", 1))
		mock.ExpectQuery(regexp.QuoteMeta("update bookings set status = 'cancelled', called_off_reason = $3::booking_call_off_reason, "+
			"call_off_event_pending = true where "+open+"(user_id = $1::uuid or owner_id = $1::uuid) returning id, parking_id, user_id, owner_id")).
			WithArgs(b.UserID.UUID(), now, "account_deleted").
			WillReturnRows(bookingRows(b))
		mock.ExpectCommit()

		got, err := postgres.NewBookingRepository(db).CancelOpenByAccount(t.Context(), b.UserID, entity.CallOffAccountDeleted, now)
		if err != nil || len(got) != 1 || got[0].ID != b.ID || got[0].OwnerID != b.OwnerID ||
			got[0].CalledOffReason != entity.CallOffAccountDeleted {
			t.Errorf("CancelOpenByAccount() = %+v, %v", got, err)
		}
	})

	t.Run("a listing's bookings, and a deadlock is reported as such", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		parkingID := entity.NewParkingID()

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec(regexp.QuoteMeta(open+"parking_id = $1::uuid order by key")).
			WithArgs(parkingID.UUID(), now, int32(1)).WillReturnResult(pgxmock.NewResult("SELECT", 0))
		mock.ExpectQuery(regexp.QuoteMeta(open+"parking_id = $1::uuid returning")).
			WithArgs(parkingID.UUID(), now, "listing_deleted").WillReturnError(pgErr(pgerrcode.DeadlockDetected))
		mock.ExpectRollback()

		_, err := postgres.NewBookingRepository(db).CancelOpenByParking(t.Context(), parkingID, entity.CallOffListingDeleted, now)
		if !errors.Is(err, repoerrs.ErrDeadlockDetected) {
			t.Errorf("CancelOpenByParking() = %v, want ErrDeadlockDetected", err)
		}
	})
}

func TestBookingRepository_DeleteByUser(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	b := newTestBooking()

	mock.ExpectQuery(regexp.QuoteMeta("UPDATE bookings SET deleted_at = $1 WHERE deleted_at IS NULL AND user_id = $2 RETURNING id, parking_id")).
		WithArgs(pgxmock.AnyArg(), b.UserID.String()).
		WillReturnRows(bookingRows(b))

	got, err := postgres.NewBookingRepository(db).DeleteByUser(t.Context(), b.UserID)
	if err != nil || len(got) != 1 || got[0].ID != b.ID {
		t.Errorf("DeleteByUser() = %+v, %v", got, err)
	}
}

// Deleted bookings are included, so there is no condition on deleted_at.
func TestBookingRepository_GetUnfinishedCallOffs(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	b, cutoff := newTestBooking(), time.Now()
	b.Status, b.CalledOffReason = entity.BookingStatusRejected, entity.CallOffSlotTaken

	mock.ExpectQuery(regexp.QuoteMeta("FROM bookings WHERE status IN ($1,$2) AND updated_at <= $3 AND (call_off_event_pending "+
		"OR EXISTS (SELECT 1 FROM parking_sessions p WHERE p.booking_id = bookings.id AND p.status = $4)) ORDER BY updated_at, id")).
		WithArgs("cancelled", "rejected", cutoff, "paid").
		WillReturnRows(bookingRows(b))

	got, err := postgres.NewBookingRepository(db).GetUnfinishedCallOffs(t.Context(), cutoff)
	if err != nil || len(got) != 1 || got[0].ID != b.ID || got[0].CalledOffReason != entity.CallOffSlotTaken {
		t.Errorf("GetUnfinishedCallOffs() = %+v, %v", got, err)
	}
}

func TestBookingRepository_CountByParking(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	parkingID := entity.NewParkingID()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM bookings WHERE deleted_at IS NULL AND parking_id = $1 AND status <> $2")).
		WithArgs(parkingID.String(), "cancelled").
		WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(7))

	if total, err := postgres.NewBookingRepository(db).CountByParking(t.Context(), parkingID); err != nil || total != 7 {
		t.Errorf("CountByParking() = %d, %v", total, err)
	}
}

func TestBookingRepository_Review(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	b, cutoff := newTestBooking(), time.Now()

	mock.ExpectQuery(regexp.QuoteMeta("FROM bookings WHERE deleted_at IS NULL AND review_reminded_at IS NULL AND status = $1 AND end_time <= $2")).
		WithArgs("active", cutoff).
		WillReturnRows(bookingRows(b))

	due, err := postgres.NewBookingRepository(db).GetReviewDue(t.Context(), cutoff)
	if err != nil || len(due) != 1 || due[0].ID != b.ID {
		t.Errorf("GetReviewDue() = %+v, %v", due, err)
	}

	for _, updated := range []int64{1, 0} {
		mock.ExpectExec(regexp.QuoteMeta("UPDATE bookings SET review_reminded_at = $1 WHERE deleted_at IS NULL AND id = $2 "+
			"AND review_reminded_at IS NULL AND status = $3")).
			WithArgs(pgxmock.AnyArg(), b.ID.String(), "active").
			WillReturnResult(pgxmock.NewResult("UPDATE", updated))

		marked, err := postgres.NewBookingRepository(db).MarkReviewReminded(t.Context(), b.ID)
		if err != nil || marked != (updated == 1) {
			t.Errorf("MarkReviewReminded() = %t, %v with %d rows", marked, err, updated)
		}
	}
}
