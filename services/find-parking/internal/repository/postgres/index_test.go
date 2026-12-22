package postgres_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v3"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	"github.com/estmaxime/parkly/services/find-parking/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/find-parking/internal/repository/errs"
	pgrepo "github.com/estmaxime/parkly/services/find-parking/internal/repository/postgres"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
)

func newIndexRepo(t *testing.T) (*pgrepo.IndexRepository, pgxmock.PgxPoolIface) {
	t.Helper()

	mock, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherFunc(inOrder)))
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}

	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})

	db := &postgres.DB{Pool: mock, Builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)}

	return pgrepo.NewIndexRepository(db), mock
}

func TestIndexRepository_SaveListing(t *testing.T) {
	t.Parallel()

	repo, mock := newIndexRepo(t)
	cover, hourly := uuid.New(), 3.5
	listing := dto.Listing{
		ID: uuid.New(), Title: "Garage", Description: nil,
		Location: entity.Location{Address: "1 Main St", Latitude: lat, Longitude: lng},
		SpotType: entity.SpotTypeGarage, MaxVehicleSize: entity.VehicleSizeSUV,
		Rate:         entity.ParkingRate{HourlyRate: &hourly, DailyRate: nil, MinimumBookingDurationHours: 2},
		CoverPhotoID: &cover,
		CreatedAt:    time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC),
	}

	// The point takes the longitude first.
	mock.ExpectExec("INSERT INTO explore_parkings\nON CONFLICT (id) DO UPDATE SET").
		WithArgs(listing.ID, "Garage", (*string)(nil), "1 Main St", lng, lat, &cover, entity.SpotTypeGarage,
			entity.VehicleSizeSUV, &hourly, (*float64)(nil), 2, listing.CreatedAt, listing.UpdatedAt).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	if err := repo.SaveListing(t.Context(), listing); err != nil {
		t.Errorf("SaveListing: %v", err)
	}
}

// Saving a listing must never touch deleted_at: a repeated event would bring a deleted listing back.
func TestIndexRepository_SaveListing_KeepsItDeleted(t *testing.T) {
	t.Parallel()

	mock, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherFunc(func(_, actual string) error {
		if strings.Contains(actual, "deleted_at") {
			return errors.New("the query changes deleted_at")
		}

		return nil
	})))
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}

	mock.ExpectExec("").WithArgs(anyArgs(14)...).WillReturnResult(pgxmock.NewResult("INSERT", 1))

	db := &postgres.DB{Pool: mock, Builder: squirrel.StatementBuilder}
	if err := pgrepo.NewIndexRepository(db).SaveListing(t.Context(), dto.Listing{}); err != nil {
		t.Errorf("SaveListing: %v", err)
	}
}

func anyArgs(n int) []any {
	args := make([]any, n)
	for i := range args {
		args[i] = pgxmock.AnyArg()
	}

	return args
}

func TestIndexRepository_DeleteListing(t *testing.T) {
	t.Parallel()

	repo, mock := newIndexRepo(t)
	id := uuid.New()
	mock.ExpectExec("UPDATE explore_parkings SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL").
		WithArgs(id).WillReturnResult(pgxmock.NewResult("UPDATE", 0))

	if err := repo.DeleteListing(t.Context(), id); err != nil {
		t.Errorf("DeleteListing() of an unknown listing = %v, want nil", err)
	}
}

func TestIndexRepository_Stats(t *testing.T) {
	t.Parallel()

	repo, mock := newIndexRepo(t)
	id := uuid.New()

	mock.ExpectExec("INSERT INTO parking_stats\nON CONFLICT (parking_id) DO UPDATE SET\nrating_avg").
		WithArgs(id, 4.33, 3, true, false, true, false, true).WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectExec("INSERT INTO parking_stats\nON CONFLICT (parking_id) DO UPDATE SET total_bookings").
		WithArgs(id, 7).WillReturnResult(pgxmock.NewResult("INSERT", 1))

	rating := dto.Rating{Average: 4.33, Count: 3, Perks: entity.ParkingPerks{
		EasyAccess: true, Safe: false, AccurateListing: true, GreatHost: false, Clean: true,
	}}
	if err := repo.SaveRating(t.Context(), id, rating); err != nil {
		t.Errorf("SaveRating: %v", err)
	}

	if err := repo.SaveBookingCount(t.Context(), id, 7); err != nil {
		t.Errorf("SaveBookingCount: %v", err)
	}
}

func TestIndexRepository_Errors(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		err     error
		refused bool
	}{
		"a broken check":    {err: &pgconn.PgError{Code: "23514"}, refused: true},
		"no database there": {err: errors.New("connection refused"), refused: false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			repo, mock := newIndexRepo(t)
			id := uuid.New()
			mock.ExpectExec("INSERT INTO parking_stats").WithArgs(id, -1).WillReturnError(tc.err)

			err := repo.SaveBookingCount(t.Context(), id, -1)
			if !errors.Is(err, tc.err) || errors.Is(err, repoerrs.ErrInvalidInput) != tc.refused {
				t.Errorf("SaveBookingCount() = %v, want ErrInvalidInput: %t", err, tc.refused)
			}
		})
	}
}
