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

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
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

func TestBookingRepository_ChangeStatus_Success(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	defer mock.Close()

	repo := NewBookingRepository(db)
	bookingID := entity.BookingID(uuid.New())

	// UPDATE bookings SET status=$1, updated_at=$2 WHERE id=$3 AND deleted_at IS NULL → 3 args
	mock.ExpectExec("UPDATE bookings").WithArgs(anyArgs(3)...).WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err := repo.ChangeStatus(context.Background(), bookingID, entity.BookingStatusActive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
