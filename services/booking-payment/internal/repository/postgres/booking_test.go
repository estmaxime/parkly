package postgres_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v3"

	sharedpg "github.com/estmaxime/parkly/services/shared/storage/postgres"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/booking-payment/internal/repository/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/repository/postgres"
	servicedto "github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
)

// newMockDB returns a DB on a pgxmock pool whose expectations must all be met by the end of the test.
func newMockDB(t *testing.T) (*sharedpg.DB, pgxmock.PgxPoolIface) {
	t.Helper()

	mock, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}

	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unfulfilled expectations: %v", err)
		}

		mock.Close()
	})

	db := &sharedpg.DB{
		Pool:    mock,
		Builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}

	return db, mock
}

// anyArgs returns n pgxmock.AnyArg matchers.
func anyArgs(n int) []any {
	args := make([]any, n)
	for i := range args {
		args[i] = pgxmock.AnyArg()
	}

	return args
}

func pgErr(code string) *pgconn.PgError { return &pgconn.PgError{Code: code} }

func newTestBooking() *aggregate.Booking {
	now := time.Now().UTC().Truncate(time.Millisecond)

	return &aggregate.Booking{
		ID:        entity.NewBookingID(),
		ParkingID: entity.NewParkingID(),
		UserID:    entity.NewUserID(),
		OwnerID:   entity.NewUserID(),
		Status:    entity.BookingStatusPending,
		StartTime: now.Add(time.Hour),
		EndTime:   now.Add(3 * time.Hour),
		Price:     entity.Money{AmountCents: 2500, Currency: "EUR"},
		Parking:   entity.ParkingSnapshot{Title: "Garage", Address: "1 Main St", Latitude: 48.1486, Longitude: 17.1077},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func bookingRows(bookings ...*aggregate.Booking) *pgxmock.Rows {
	rows := pgxmock.NewRows([]string{
		"id", "parking_id", "user_id", "owner_id", "status", "start_time", "end_time", "amount_cents", "currency",
		"parking_title", "parking_address", "latitude", "longitude", "called_off_reason", "created_at", "updated_at",
	})

	for _, b := range bookings {
		var reason *string

		if b.CalledOffReason != "" {
			r := string(b.CalledOffReason)
			reason = &r
		}

		rows.AddRow(b.ID.UUID(), b.ParkingID.UUID(), b.UserID.UUID(), b.OwnerID.UUID(), string(b.Status), b.StartTime, b.EndTime,
			b.Price.AmountCents, b.Price.Currency, b.Parking.Title, b.Parking.Address, b.Parking.Latitude, b.Parking.Longitude,
			reason, b.CreatedAt, b.UpdatedAt)
	}

	return rows
}

func TestBookingRepository_Create(t *testing.T) {
	t.Parallel()

	t.Run("stores the booking with its price and listing snapshot", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		b := newTestBooking()

		mock.ExpectQuery(regexp.QuoteMeta("insert into bookings")).
			WithArgs(b.ID.UUID(), b.ParkingID.UUID(), b.UserID.UUID(), b.OwnerID.UUID(), "pending", b.StartTime, b.EndTime, int64(2500), "EUR",
				"Garage", "1 Main St", 48.1486, 17.1077, b.CreatedAt, b.UpdatedAt).
			WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(b.ID.UUID()))

		id, err := postgres.NewBookingRepository(db).Create(t.Context(), b)
		if err != nil || id != b.ID.UUID() {
			t.Fatalf("Create = (%v, %v)", id, err)
		}
	})

	t.Run("no row inserted means an active booking holds the slot", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectQuery(regexp.QuoteMeta("insert into bookings")).WithArgs(anyArgs(15)...).WillReturnError(pgx.ErrNoRows)

		if _, err := postgres.NewBookingRepository(db).Create(t.Context(), newTestBooking()); !errors.Is(err, repoerrs.ErrBookingSlotTaken) {
			t.Fatalf("expected ErrBookingSlotTaken, got %v", err)
		}
	})
}

func TestBookingRepository_ChangeStatus(t *testing.T) {
	t.Parallel()

	t.Run("compare-and-set: 0 rows means the status changed meanwhile", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		id := entity.NewBookingID()

		mock.ExpectExec(regexp.QuoteMeta("UPDATE bookings SET status = $1, updated_at = $2 WHERE deleted_at IS NULL AND id = $3 AND status = $4")).
			WithArgs("cancelled", pgxmock.AnyArg(), id.String(), "pending").
			WillReturnResult(pgxmock.NewResult("UPDATE", 0))

		err := postgres.NewBookingRepository(db).ChangeStatus(t.Context(), id, entity.BookingStatusPending, entity.BookingStatusCancelled)
		if !errors.Is(err, repoerrs.ErrBookingStatusChanged) {
			t.Fatalf("expected ErrBookingStatusChanged, got %v", err)
		}
	})
}

func TestBookingRepository_Confirm(t *testing.T) {
	t.Parallel()

	t.Run("takes the parking's advisory lock first, and returns the bookings rejected in the same transaction", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		id, rejected := entity.NewBookingID(), newTestBooking()
		rejected.Status = entity.BookingStatusRejected

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec(regexp.QuoteMeta("select pg_advisory_xact_lock($1::int4, hashtext(parking_id::text)) from bookings where id = $2::uuid")).
			WithArgs(int32(1), id.UUID()).
			WillReturnResult(pgxmock.NewResult("SELECT", 1))
		mock.ExpectExec(regexp.QuoteMeta("UPDATE bookings SET status = $1")).
			WithArgs("active", pgxmock.AnyArg(), id.String(), "pending").
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		mock.ExpectQuery(regexp.QuoteMeta("FROM bookings WHERE parking_id = (select parking_id from bookings where id = $1) " +
			"and status = 'rejected' and deleted_at is null and xmin = pg_current_xact_id()::xid")).
			WithArgs(id.UUID()).
			WillReturnRows(bookingRows(rejected))
		mock.ExpectCommit()

		got, err := postgres.NewBookingRepository(db).Confirm(t.Context(), id)
		if err != nil || len(got) != 1 || got[0].ID != rejected.ID || got[0].Price != rejected.Price {
			t.Fatalf("Confirm = (%+v, %v)", got, err)
		}
	})

	for name, tc := range map[string]struct {
		rows int64
		err  error
		want error
	}{
		"0 rows mean the status changed meanwhile":       {rows: 0, err: nil, want: repoerrs.ErrBookingStatusChanged},
		"an exclusion violation means the slot is taken": {rows: 0, err: pgErr(pgerrcode.ExclusionViolation), want: repoerrs.ErrBookingSlotTaken},
		"a broken deadlock is reported as such":          {rows: 0, err: pgErr(pgerrcode.DeadlockDetected), want: repoerrs.ErrDeadlockDetected},
	} {
		t.Run(name+", and the transaction is rolled back", func(t *testing.T) {
			t.Parallel()

			db, mock := newMockDB(t)

			mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
			mock.ExpectExec("pg_advisory_xact_lock").WithArgs(anyArgs(2)...).WillReturnResult(pgxmock.NewResult("SELECT", 1))

			update := mock.ExpectExec(regexp.QuoteMeta("UPDATE bookings")).WithArgs(anyArgs(4)...)
			if tc.err != nil {
				update.WillReturnError(tc.err)
			} else {
				update.WillReturnResult(pgxmock.NewResult("UPDATE", tc.rows))
			}

			mock.ExpectRollback()

			if _, err := postgres.NewBookingRepository(db).Confirm(t.Context(), entity.NewBookingID()); !errors.Is(err, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, err)
			}
		})
	}

	t.Run("nothing is confirmed when the rejected bookings can't be read", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec("pg_advisory_xact_lock").WithArgs(anyArgs(2)...).WillReturnResult(pgxmock.NewResult("SELECT", 1))
		mock.ExpectExec(regexp.QuoteMeta("UPDATE bookings")).WithArgs(anyArgs(4)...).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		mock.ExpectQuery(regexp.QuoteMeta("FROM bookings")).WithArgs(anyArgs(1)...).WillReturnError(pgErr(pgerrcode.AdminShutdown))
		mock.ExpectRollback()

		if _, err := postgres.NewBookingRepository(db).Confirm(t.Context(), entity.NewBookingID()); err == nil {
			t.Fatal("expected an error")
		}
	})
}

func TestBookingRepository_DeleteUnpaid(t *testing.T) {
	t.Parallel()

	const deleteQuery = "UPDATE bookings SET deleted_at = $1, updated_at = $2 WHERE deleted_at IS NULL AND id = $3 " +
		"AND NOT EXISTS (SELECT 1 FROM parking_sessions WHERE booking_id = $4 AND status = $5)"

	t.Run("deletes a booking with no paid payment", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		id := entity.NewBookingID()

		mock.ExpectExec(regexp.QuoteMeta(deleteQuery)).
			WithArgs(pgxmock.AnyArg(), pgxmock.AnyArg(), id.String(), id.UUID(), "paid").
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))

		if err := postgres.NewBookingRepository(db).DeleteUnpaid(t.Context(), id); err != nil {
			t.Fatalf("DeleteUnpaid: %v", err)
		}
	})

	t.Run("a booking that is still there after the delete is paid", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		b := newTestBooking()

		mock.ExpectExec(regexp.QuoteMeta(deleteQuery)).WithArgs(anyArgs(5)...).WillReturnResult(pgxmock.NewResult("UPDATE", 0))
		mock.ExpectQuery(regexp.QuoteMeta("FROM bookings WHERE deleted_at IS NULL AND id = $1")).
			WithArgs(b.ID.String()).
			WillReturnRows(bookingRows(b))

		if err := postgres.NewBookingRepository(db).DeleteUnpaid(t.Context(), b.ID); !errors.Is(err, repoerrs.ErrBookingPaid) {
			t.Fatalf("expected ErrBookingPaid, got %v", err)
		}
	})

	t.Run("a booking that isn't there is not found", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		id := entity.NewBookingID()

		mock.ExpectExec(regexp.QuoteMeta(deleteQuery)).WithArgs(anyArgs(5)...).WillReturnResult(pgxmock.NewResult("UPDATE", 0))
		mock.ExpectQuery(regexp.QuoteMeta("FROM bookings")).WithArgs(id.String()).WillReturnError(pgx.ErrNoRows)

		if err := postgres.NewBookingRepository(db).DeleteUnpaid(t.Context(), id); !errors.Is(err, repoerrs.ErrBookingNotFound) {
			t.Fatalf("expected ErrBookingNotFound, got %v", err)
		}
	})
}

func TestBookingRepository_GetAll(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	b := newTestBooking()
	status, userID := entity.BookingStatusPending, b.UserID

	mock.ExpectQuery(regexp.QuoteMeta("FROM bookings WHERE deleted_at IS NULL AND status = $1 AND user_id = $2 "+
		"ORDER BY start_time DESC, id DESC LIMIT 20 OFFSET 40")).
		WithArgs("pending", userID.String()).
		WillReturnRows(bookingRows(b))

	got, err := postgres.NewBookingRepository(db).GetAll(t.Context(),
		servicedto.BookingFilter{Status: &status, UserID: &userID, ParkingID: nil}, servicedto.Page{Limit: 20, Offset: 40})
	if err != nil || len(got) != 1 || got[0].Price != b.Price || got[0].Parking != b.Parking {
		t.Fatalf("GetAll = (%+v, %v)", got, err)
	}
}

// Two events for one payment can be applied at the same time, so the update itself has to check that the
// payment isn't settled yet.
func TestPaymentRepository_ChangeUnsettledStatus(t *testing.T) {
	t.Parallel()

	for name, updated := range map[string]int64{"pending or failed": 1, "settled meanwhile": 0} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db, mock := newMockDB(t)
			id := uuid.New()
			mock.ExpectExec("^"+regexp.QuoteMeta("UPDATE parking_sessions SET status = $1 WHERE id = $2 AND status IN ($3,$4)")+"$").
				WithArgs("failed", id.String(), "pending", "failed").
				WillReturnResult(pgxmock.NewResult("UPDATE", updated))

			changed, err := postgres.NewPaymentRepository(db).ChangeUnsettledStatus(t.Context(), id, entity.PaymentStatusFailed)
			if err != nil || changed != (updated == 1) {
				t.Fatalf("ChangeUnsettledStatus = %t, %v", changed, err)
			}
		})
	}

	t.Run("database error", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectExec("UPDATE parking_sessions").WithArgs(anyArgs(4)...).WillReturnError(pgx.ErrTxClosed)

		_, err := postgres.NewPaymentRepository(db).ChangeUnsettledStatus(t.Context(), uuid.New(), entity.PaymentStatusPaid)
		if !errors.Is(err, pgx.ErrTxClosed) {
			t.Fatalf("expected the database error, got %v", err)
		}
	})
}

func TestPaymentRepository_Events(t *testing.T) {
	t.Parallel()

	t.Run("recording an event twice is not an error", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO processed_stripe_events (stripe_event_id,event_type,processed_at) "+
			"VALUES ($1,$2,$3) ON CONFLICT (stripe_event_id) DO NOTHING")).
			WithArgs("evt_1", "payment_intent.succeeded", pgxmock.AnyArg()).
			WillReturnResult(pgxmock.NewResult("INSERT", 0))

		if err := postgres.NewPaymentRepository(db).AddEvent(t.Context(), "payment_intent.succeeded", "evt_1"); err != nil {
			t.Fatalf("AddEvent: %v", err)
		}
	})

	t.Run("an unknown event was not applied", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectQuery(regexp.QuoteMeta("FROM processed_stripe_events")).WithArgs("evt_2").WillReturnError(pgx.ErrNoRows)

		seen, err := postgres.NewPaymentRepository(db).GetEvent(t.Context(), "evt_2")
		if err != nil || seen {
			t.Fatalf("GetEvent = (%v, %v)", seen, err)
		}
	})

	t.Run("a second payment for one PaymentIntent is a constraint violation", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO parking_sessions")).WithArgs(anyArgs(9)...).
			WillReturnError(pgErr(pgerrcode.UniqueViolation))

		bookingID, parkingID, intentID := uuid.New(), uuid.New(), "pi_1"
		p := &servicedto.Payment{
			ID: uuid.New(), UserID: uuid.New(), ParkingID: &parkingID, BookingID: &bookingID, Status: entity.PaymentStatusPending,
			StripePaymentIntentID: &intentID, Amount: entity.Money{AmountCents: 2500, Currency: "EUR"}, CreatedAt: time.Now(),
		}

		err := postgres.NewPaymentRepository(db).CreatePayment(t.Context(), p)
		if !errors.Is(err, repoerrs.ErrConstraintViolation) {
			t.Fatalf("expected ErrConstraintViolation, got %v", err)
		}
	})
}

func TestBookingRepository_HasActiveBooking(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	userID, parkingID := entity.NewUserID(), entity.NewParkingID()

	mock.ExpectQuery(`SELECT EXISTS \( SELECT 1 FROM bookings WHERE deleted_at IS NULL AND parking_id = \$1 AND status = \$2 AND user_id = \$3 \)`).
		WithArgs(parkingID.String(), "active", userID.String()).
		WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(true))

	active, err := postgres.NewBookingRepository(db).HasActiveBooking(t.Context(), userID, parkingID)
	if err != nil || !active {
		t.Errorf("HasActiveBooking = %v, %v", active, err)
	}
}
