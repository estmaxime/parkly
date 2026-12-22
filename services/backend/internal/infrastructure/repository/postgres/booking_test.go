package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	pgxmock "github.com/pashagolub/pgxmock/v3"

	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
)

func newTestBooking() *aggregate.Booking {
	now := time.Now().Truncate(time.Millisecond)
	return &aggregate.Booking{
		ID:         entity.BookingID(uuid.New()),
		ParkingID:  entity.ParkingID(uuid.New()),
		UserID:     entity.UserID(uuid.New()),
		Status:     entity.BookingStatusPending,
		StartTime:  now.Add(time.Hour),
		EndTime:    now.Add(3 * time.Hour),
		TotalPrice: 25.00,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

func TestBookingRepository_Create_Success(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewBookingRepository(db)
	booking := newTestBooking()
	returnedID := uuid.New()

	rows := pgxmock.NewRows([]string{"id"}).AddRow(returnedID)
	// INSERT INTO bookings (id, parking_id, user_id, status, start_time, end_time,
	//   total_price, created_at, updated_at) VALUES ($1...$9) RETURNING id → 9 args
	mock.ExpectQuery("INSERT INTO bookings").WithArgs(anyArgs(9)...).WillReturnRows(rows)

	id, err := repo.Create(context.Background(), booking)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != returnedID {
		t.Errorf("ID mismatch: want %v got %v", returnedID, id)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestBookingRepository_Create_SlotTaken(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewBookingRepository(db)
	booking := newTestBooking()

	pgErr := &pgconn.PgError{Code: pgerrcode.ExclusionViolation}
	mock.ExpectQuery("INSERT INTO bookings").WithArgs(anyArgs(9)...).WillReturnError(pgErr)

	_, err := repo.Create(context.Background(), booking)
	if !errors.Is(err, repoerrs.ErrBookingSlotTaken) {
		t.Errorf("expected ErrBookingSlotTaken, got: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestBookingRepository_GetByID_Success(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewBookingRepository(db)
	bookingID := entity.BookingID(uuid.New())
	now := time.Now().Truncate(time.Millisecond)

	rows := pgxmock.NewRows([]string{
		"id", "parking_id", "user_id",
		"status", "start_time", "end_time",
		"total_price", "created_at", "updated_at",
	}).AddRow(
		uuid.UUID(bookingID), uuid.New(), uuid.New(),
		"pending", now.Add(time.Hour), now.Add(3*time.Hour),
		25.00, now, now,
	)

	// WHERE id=$1 AND deleted_at IS NULL → 1 arg
	mock.ExpectQuery("SELECT .* FROM bookings").WithArgs(anyArgs(1)...).WillReturnRows(rows)

	booking, err := repo.GetByID(context.Background(), bookingID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if booking.ID != bookingID {
		t.Errorf("ID mismatch: want %v got %v", bookingID, booking.ID)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestBookingRepository_GetByID_NotFound(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewBookingRepository(db)
	bookingID := entity.BookingID(uuid.New())

	mock.ExpectQuery("SELECT .* FROM bookings").WithArgs(anyArgs(1)...).WillReturnError(pgx.ErrNoRows)

	_, err := repo.GetByID(context.Background(), bookingID)
	if !errors.Is(err, repoerrs.ErrBookingNotFound) {
		t.Errorf("expected ErrBookingNotFound, got: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestBookingRepository_GetAll_Success(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewBookingRepository(db)
	now := time.Now().Truncate(time.Millisecond)

	rows := pgxmock.NewRows([]string{
		"id", "parking_id", "user_id",
		"status", "start_time", "end_time",
		"total_price", "created_at", "updated_at",
	}).
		AddRow(uuid.New(), uuid.New(), uuid.New(), "pending", now.Add(time.Hour), now.Add(3*time.Hour), 25.00, now, now).
		AddRow(uuid.New(), uuid.New(), uuid.New(), "active", now.Add(2*time.Hour), now.Add(4*time.Hour), 50.00, now, now)

	// GetAll with nil filter: WHERE deleted_at IS NULL → 0 args
	mock.ExpectQuery("SELECT .* FROM bookings").WillReturnRows(rows)

	bookings, err := repo.GetAll(context.Background(), nil, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(bookings) != 2 {
		t.Errorf("expected 2 bookings, got %d", len(bookings))
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestBookingRepository_Delete_Success(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewBookingRepository(db)
	bookingID := entity.BookingID(uuid.New())

	// UPDATE bookings SET deleted_at=$1, updated_at=$2 WHERE id=$3 AND deleted_at IS NULL → 3 args
	mock.ExpectExec("UPDATE bookings").WithArgs(anyArgs(3)...).WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err := repo.Delete(context.Background(), bookingID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestBookingRepository_Delete_NotFound(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewBookingRepository(db)
	bookingID := entity.BookingID(uuid.New())

	mock.ExpectExec("UPDATE bookings").WithArgs(anyArgs(3)...).WillReturnResult(pgxmock.NewResult("UPDATE", 0))

	err := repo.Delete(context.Background(), bookingID)
	if !errors.Is(err, repoerrs.ErrBookingNotFound) {
		t.Errorf("expected ErrBookingNotFound, got: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

const (
	changeStatusUpdateSQL = `UPDATE bookings SET status = \$1, updated_at = \$2 WHERE \(id = \$3 AND status = \$4 AND deleted_at IS NULL\)`
	confirmLockSQL        = `SELECT pg_advisory_xact_lock\(\$1, hashtext\(parking_id::text\)\) FROM bookings WHERE id = \$2`

	rejectedByConfirmQuerySQL = `FROM bookings WHERE parking_id = \(SELECT parking_id FROM bookings WHERE id = \$1\) ` +
		`AND status = 'rejected' AND deleted_at IS NULL AND xmin = pg_current_xact_id\(\)::xid`
)

func bookingRow(b *aggregate.Booking) *pgxmock.Rows {
	return pgxmock.NewRows([]string{
		"id", "parking_id", "user_id", "status", "start_time", "end_time", "total_price", "created_at", "updated_at",
	}).AddRow(b.ID.UUID(), b.ParkingID.UUID(), b.UserID.UUID(), string(b.Status), b.StartTime, b.EndTime,
		b.TotalPrice, b.CreatedAt, b.UpdatedAt)
}

func TestBookingRepository_Confirm_LocksParkingFirstAndReturnsRejected(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewBookingRepository(db)
	bookingID := entity.BookingID(uuid.New())
	rejected := newTestBooking()
	rejected.Status = entity.BookingStatusRejected

	mock.ExpectBegin()
	mock.ExpectExec(confirmLockSQL).
		WithArgs(int32(1), bookingID.UUID()).
		WillReturnResult(pgxmock.NewResult("SELECT", 1))
	mock.ExpectExec(changeStatusUpdateSQL).
		WithArgs(entity.BookingStatusActive, pgxmock.AnyArg(), bookingID.UUID().String(), entity.BookingStatusPending).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectQuery(rejectedByConfirmQuerySQL).
		WithArgs(bookingID.UUID()).
		WillReturnRows(bookingRow(rejected))
	mock.ExpectCommit()

	got, err := repo.Confirm(context.Background(), bookingID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got) != 1 || got[0].ID != rejected.ID || got[0].Status != entity.BookingStatusRejected {
		t.Fatalf("expected the rejected booking %s, got %+v", rejected.ID, got)
	}

	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// Without the list of rejected bookings nobody could be refunded, so nothing is confirmed either.
func TestBookingRepository_Confirm_RollsBackWhenRejectedCannotBeRead(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	queryErr := errors.New("connection reset")

	mock.ExpectBegin()
	mock.ExpectExec(confirmLockSQL).WithArgs(anyArgs(2)...).WillReturnResult(pgxmock.NewResult("SELECT", 1))
	mock.ExpectExec(changeStatusUpdateSQL).WithArgs(anyArgs(4)...).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectQuery(rejectedByConfirmQuerySQL).WithArgs(anyArgs(1)...).WillReturnError(queryErr)
	mock.ExpectRollback()

	_, err := NewBookingRepository(db).Confirm(context.Background(), entity.BookingID(uuid.New()))
	if !errors.Is(err, queryErr) {
		t.Errorf("expected %v, got: %v", queryErr, err)
	}

	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// Deleted bookings are included, so there is no condition on deleted_at.
func TestBookingRepository_GetRefundOwed(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	cutoff := time.Now()
	owed := newTestBooking()
	owed.Status = entity.BookingStatusRejected

	mock.ExpectQuery(`FROM bookings WHERE \(status IN \(\$1,\$2\) AND updated_at <= \$3 AND EXISTS \(SELECT 1 FROM parking_sessions p `+
		`WHERE p\.booking_id = bookings\.id AND p\.status = \$4\)\) ORDER BY updated_at, id`).
		WithArgs("cancelled", "rejected", cutoff, "paid").
		WillReturnRows(bookingRow(owed))

	got, err := NewBookingRepository(db).GetRefundOwed(context.Background(), cutoff)
	if err != nil || len(got) != 1 || got[0].ID != owed.ID {
		t.Fatalf("GetRefundOwed = (%+v, %v)", got, err)
	}

	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestBookingRepository_ChangeStatus_OtherStatusesTakeNoLock(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewBookingRepository(db)
	bookingID := entity.BookingID(uuid.New())

	// No Begin and no lock query: only a confirm fires the trigger that can deadlock.
	mock.ExpectExec(changeStatusUpdateSQL).
		WithArgs(entity.BookingStatusCancelled, pgxmock.AnyArg(), bookingID.UUID().String(), entity.BookingStatusActive).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err := repo.ChangeStatus(context.Background(), bookingID, entity.BookingStatusActive, entity.BookingStatusCancelled)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestBookingRepository_ChangeStatus_Errors(t *testing.T) {
	t.Parallel()

	lockErr := errors.New("canceling statement due to user request")

	testCases := []struct {
		name    string
		to      entity.BookingStatus
		lockErr error
		result  pgconn.CommandTag
		execErr error
		want    error
	}{
		{
			name:   "confirm: status no longer the expected one",
			to:     entity.BookingStatusActive,
			result: pgxmock.NewResult("UPDATE", 0),
			want:   repoerrs.ErrBookingStatusChanged,
		},
		{
			name:    "confirm: overlapping active booking",
			to:      entity.BookingStatusActive,
			execErr: &pgconn.PgError{Code: pgerrcode.ExclusionViolation},
			want:    repoerrs.ErrBookingSlotTaken,
		},
		{
			name:    "confirm: deadlock with a writer that takes no lock",
			to:      entity.BookingStatusActive,
			execErr: &pgconn.PgError{Code: pgerrcode.DeadlockDetected},
			want:    repoerrs.ErrDeadlockDetected,
		},
		{
			name:    "confirm: waiting for the lock fails",
			to:      entity.BookingStatusActive,
			lockErr: lockErr,
			want:    lockErr,
		},
		{
			name:   "cancel: status no longer the expected one",
			to:     entity.BookingStatusCancelled,
			result: pgxmock.NewResult("UPDATE", 0),
			want:   repoerrs.ErrBookingStatusChanged,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			db, mock := newMockDB(t)
			defer mock.Close()

			confirming := testCase.to == entity.BookingStatusActive
			if confirming {
				mock.ExpectBegin()

				lock := mock.ExpectExec(confirmLockSQL).WithArgs(anyArgs(2)...)
				if testCase.lockErr != nil {
					lock.WillReturnError(testCase.lockErr)
				} else {
					lock.WillReturnResult(pgxmock.NewResult("SELECT", 1))
				}
			}

			if testCase.lockErr == nil {
				update := mock.ExpectExec(changeStatusUpdateSQL).WithArgs(anyArgs(4)...)
				if testCase.execErr != nil {
					update.WillReturnError(testCase.execErr)
				} else {
					update.WillReturnResult(testCase.result)
				}
			}

			if confirming {
				mock.ExpectRollback()
			}

			repo, id := NewBookingRepository(db), entity.BookingID(uuid.New())

			var err error
			if confirming {
				_, err = repo.Confirm(context.Background(), id)
			} else {
				err = repo.ChangeStatus(context.Background(), id, entity.BookingStatusPending, testCase.to)
			}

			if !errors.Is(err, testCase.want) {
				t.Errorf("expected %v, got: %v", testCase.want, err)
			}

			if err = mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unfulfilled expectations: %v", err)
			}
		})
	}
}
