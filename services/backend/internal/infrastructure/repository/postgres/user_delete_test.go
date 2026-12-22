package postgres

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	pgxmock "github.com/pashagolub/pgxmock/v3"

	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
)

func TestUserRepository_DeleteCascade_DeletesBookingsAndListings(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	userID, driverID, bookingID, parkingID := uuid.New(), uuid.New(), uuid.New(), uuid.New()

	mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	mock.ExpectExec("UPDATE users").WithArgs(anyArgs(2)...).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	// The locks come before the bookings are read, so a running confirm finishes first.
	mock.ExpectExec("SELECT pg_advisory_xact_lock").WithArgs(confirmLockClass, userID).
		WillReturnResult(pgxmock.NewResult("SELECT", 1))
	mock.ExpectQuery(`SELECT count\(\*\) FROM bookings`).WithArgs(anyArgs(5)...).
		WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(int64(0)))
	mock.ExpectQuery("UPDATE bookings").WithArgs(anyArgs(4)...).
		WillReturnRows(pgxmock.NewRows([]string{"id", "user_id"}).AddRow(bookingID, driverID))
	mock.ExpectQuery("UPDATE parkings").WithArgs(anyArgs(2)...).
		WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(parkingID))
	mock.ExpectCommit()

	result, err := NewUserRepository(db).DeleteCascade(t.Context(), entity.UserID(userID))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.ParkingIDs) != 1 || result.ParkingIDs[0] != parkingID {
		t.Errorf("parking ids: want [%v] got %v", parkingID, result.ParkingIDs)
	}

	if len(result.DeletedBookings) != 1 || result.DeletedBookings[0].BookingID != bookingID ||
		result.DeletedBookings[0].UserID != driverID {
		t.Errorf("deleted bookings: want %v of %v, got %+v", bookingID, driverID, result.DeletedBookings)
	}

	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_DeleteCascade_RefusesWhileABookingIsOpen(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	mock.ExpectExec("UPDATE users").WithArgs(anyArgs(2)...).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectExec("SELECT pg_advisory_xact_lock").WithArgs(anyArgs(2)...).WillReturnResult(pgxmock.NewResult("SELECT", 1))
	mock.ExpectQuery(`SELECT count\(\*\) FROM bookings`).WithArgs(anyArgs(5)...).
		WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(int64(1)))
	mock.ExpectRollback()

	_, err := NewUserRepository(db).DeleteCascade(t.Context(), entity.UserID(uuid.New()))
	if !errors.Is(err, repoerrs.ErrOpenBookingsLeft) {
		t.Errorf("expected ErrOpenBookingsLeft, got: %v", err)
	}

	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_DeleteCascade_UnknownUser(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	mock.ExpectExec("UPDATE users").WithArgs(anyArgs(2)...).WillReturnResult(pgxmock.NewResult("UPDATE", 0))
	mock.ExpectRollback()

	_, err := NewUserRepository(db).DeleteCascade(t.Context(), entity.UserID(uuid.New()))
	if !errors.Is(err, repoerrs.ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got: %v", err)
	}

	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
