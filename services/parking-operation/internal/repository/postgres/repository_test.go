package postgres_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v3"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/parking-operation/internal/repository/errs"
	pgrepo "github.com/estmaxime/parkly/services/parking-operation/internal/repository/postgres"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
)

func newMockDB(t *testing.T) (*postgres.DB, pgxmock.PgxPoolIface) {
	t.Helper()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}

	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})

	return &postgres.DB{Pool: mock, Builder: sq.StatementBuilder.PlaceholderFormat(sq.Dollar)}, mock
}

func TestParkingRepository_Delete(t *testing.T) {
	t.Parallel()

	const deleteSQL = `UPDATE parkings SET deleted_at = \$1 WHERE %s = \$2 AND deleted_at IS NULL RETURNING id, owner_id, title`

	columns := []string{"id", "owner_id", "title"}
	first := dto.DeletedListing{ID: uuid.New(), OwnerID: uuid.New(), Title: "Garage"}
	second := dto.DeletedListing{ID: uuid.New(), OwnerID: first.OwnerID, Title: "Driveway"}

	t.Run("one listing", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectQuery(fmt.Sprintf(deleteSQL, "id")).WithArgs(pgxmock.AnyArg(), first.ID.String()).
			WillReturnRows(pgxmock.NewRows(columns).AddRow(first.ID, first.OwnerID, first.Title))

		got, err := pgrepo.NewParkingRepository(db).DeleteParking(t.Context(), first.ID)
		if err != nil || *got != first {
			t.Errorf("DeleteParking() = %+v, %v", got, err)
		}
	})

	t.Run("a listing that is already deleted", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectQuery(fmt.Sprintf(deleteSQL, "id")).WithArgs(pgxmock.AnyArg(), first.ID.String()).WillReturnRows(pgxmock.NewRows(columns))

		if _, err := pgrepo.NewParkingRepository(db).DeleteParking(t.Context(), first.ID); !errors.Is(err, repoerrs.ErrParkingNotFound) {
			t.Errorf("DeleteParking() = %v, want ErrParkingNotFound", err)
		}
	})

	t.Run("an owner's listings", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectQuery(fmt.Sprintf(deleteSQL, "owner_id")).WithArgs(pgxmock.AnyArg(), first.OwnerID.String()).
			WillReturnRows(pgxmock.NewRows(columns).
				AddRow(first.ID, first.OwnerID, first.Title).AddRow(second.ID, second.OwnerID, second.Title))

		got, err := pgrepo.NewParkingRepository(db).DeleteParkingsByOwner(t.Context(), first.OwnerID)
		if err != nil || len(got) != 2 || got[0] != first || got[1] != second {
			t.Errorf("DeleteParkingsByOwner() = %+v, %v", got, err)
		}
	})
}

// A photo order that breaks the constraint must fail inside UpdateAll, not at the commit of the
// transaction around it, where it could only become a 500.
func TestParkingPhotoRepo_UpdateAll_ChecksTheOrderAtOnce(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	parkingID, photoID := uuid.New(), uuid.New()

	mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	mock.ExpectExec("SET CONSTRAINTS parking_photos_order_unique DEFERRED").WillReturnResult(pgxmock.NewResult("SET", 0))
	mock.ExpectExec("UPDATE parking_photos SET is_cover").WithArgs(false, true, parkingID.String()).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectExec("UPDATE parking_photos AS t").WithArgs([]uuid.UUID{photoID}, []bool{true}, []int{1}).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectExec("SET CONSTRAINTS parking_photos_order_unique IMMEDIATE").
		WillReturnError(&pgconn.PgError{Code: "23505", ConstraintName: "parking_photos_order_unique"})
	mock.ExpectRollback()

	err := pgrepo.NewParkingPhotoRepository(db).UpdateAll(t.Context(), []*aggregate.ParkingPhoto{
		{ID: photoID, ParkingID: entity.ParkingID(parkingID), Photo: nil, IsCover: true, SortOrder: 1},
	})
	if !errors.Is(err, repoerrs.ErrConstraintViolation) {
		t.Errorf("UpdateAll() = %v, want ErrConstraintViolation", err)
	}
}
