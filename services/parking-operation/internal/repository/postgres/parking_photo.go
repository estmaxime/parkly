package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/repository/errs"
	"github.com/estmaxime/parkly/services/parking-operation/internal/repository/postgres/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
)

var _ service.ParkingPhotoRepository = (*ParkingPhotoRepo)(nil)

// ParkingPhotoRepo stores listings' photos in photos and parking_photos.
type ParkingPhotoRepo struct {
	db *postgres.DB
}

// NewParkingPhotoRepository returns a ParkingPhotoRepo on db.
func NewParkingPhotoRepository(db *postgres.DB) *ParkingPhotoRepo {
	return &ParkingPhotoRepo{db: db}
}

// Add stores one photo of a listing.
func (r *ParkingPhotoRepo) Add(ctx context.Context, photo *aggregate.ParkingPhoto) error {
	return r.BulkAdd(ctx, []*aggregate.ParkingPhoto{photo})
}

// BulkAdd stores photos of one listing in one transaction and touches the
// listing's updated_at. A photo id that is already stored is ErrPhotoAlreadyExists.
func (r *ParkingPhotoRepo) BulkAdd(ctx context.Context, photos []*aggregate.ParkingPhoto) error {
	if len(photos) == 0 {
		return nil
	}

	photoInsert := r.db.Builder.Insert(photoTable).Columns(photoColumns()...)
	linkInsert := r.db.Builder.Insert(parkingPhotoTable).Columns(parkingPhotoColumns()...)

	for _, photo := range photos {
		row := dto.ParkingPhotoFromEntity(photo)
		photoInsert = photoInsert.Values(row.Photo.ID, row.Photo.StorageKey, row.Photo.ContentType, row.Photo.CreatedAt)
		linkInsert = linkInsert.Values(row.ID, row.ParkingID, row.Photo.ID, row.IsCover, row.SortOrder)
	}

	return r.inTx(ctx, photos[0].ParkingID.UUID(), func(tx pgx.Tx) error {
		query, args, err := photoInsert.ToSql()
		if err != nil {
			return fmt.Errorf("build insert photos query: %w", err)
		}

		if _, err = tx.Exec(ctx, query, args...); err != nil {
			if postgres.UniqueConstraintViolation(err) {
				return fmt.Errorf("%w: %w", errs.ErrPhotoAlreadyExists, err)
			}

			return translate(fmt.Errorf("insert photos: %w", err))
		}

		query, args, err = linkInsert.ToSql()
		if err != nil {
			return fmt.Errorf("build insert parking photos query: %w", err)
		}

		if _, err := tx.Exec(ctx, query, args...); err != nil {
			return translate(fmt.Errorf("insert parking photos: %w", err))
		}

		return nil
	})
}

// GetByID returns a photo attached to a listing.
func (r *ParkingPhotoRepo) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
	query, args, err := r.selectPhotos().Where(sq.Eq{"parking_photos.id": id}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get parking photo query: %w", err)
	}

	var row dto.ParkingPhoto
	if err := r.db.QueryRow(ctx, query, args...).Scan(row.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, errs.ErrParkingPhotoNotFound
		}

		return nil, fmt.Errorf("get parking photo %s: %w", id, err)
	}

	return row.ToEntity()
}

// GetByParkingID returns a listing's photos in display order.
func (r *ParkingPhotoRepo) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error) {
	query, args, err := r.selectPhotos().
		Where(sq.Eq{"parking_photos.parking_id": parkingID}).
		OrderBy("parking_photos.sort_order ASC", "parking_photos.id ASC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list parking photos query: %w", err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list photos of parking %s: %w", parkingID, err)
	}
	defer rows.Close()

	out := make([]*aggregate.ParkingPhoto, 0)

	for rows.Next() {
		var row dto.ParkingPhoto
		if err := rows.Scan(row.ScanDest()...); err != nil {
			return nil, fmt.Errorf("scan parking photo: %w", err)
		}

		photo, err := row.ToEntity()
		if err != nil {
			return nil, err
		}

		out = append(out, photo)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parking photos: %w", err)
	}

	return out, nil
}

// UpdateAll stores the cover flag and sort order of photos of one listing in
// one transaction. The sort order constraint is deferred while they change, so positions can be
// swapped, and checked before UpdateAll returns.
func (r *ParkingPhotoRepo) UpdateAll(ctx context.Context, photos []*aggregate.ParkingPhoto) error {
	if len(photos) == 0 {
		return nil
	}

	parkingID := photos[0].ParkingID.UUID()
	ids := make([]uuid.UUID, len(photos))
	covers := make([]bool, len(photos))
	orders := make([]int, len(photos))

	for i, photo := range photos {
		ids[i], covers[i], orders[i] = photo.ID, photo.IsCover, photo.SortOrder
	}

	return r.inTx(ctx, parkingID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SET CONSTRAINTS parking_photos_order_unique DEFERRED"); err != nil {
			return fmt.Errorf("defer parking photo order constraint: %w", err)
		}

		query, args, err := r.db.Builder.
			Update(parkingPhotoTable).
			Set("is_cover", false).
			Where(sq.Eq{parkingIDColumn: parkingID, "is_cover": true}).
			ToSql()
		if err != nil {
			return fmt.Errorf("build demote covers query: %w", err)
		}

		if _, err := tx.Exec(ctx, query, args...); err != nil {
			return translate(fmt.Errorf("demote covers: %w", err))
		}

		if _, err := tx.Exec(ctx, bulkUpdateParkingPhotosQuery, ids, covers, orders); err != nil {
			return translate(fmt.Errorf("update parking photos: %w", err))
		}

		// Inside a longer transaction a broken order would otherwise only fail its commit.
		if _, err := tx.Exec(ctx, "SET CONSTRAINTS parking_photos_order_unique IMMEDIATE"); err != nil {
			return translate(fmt.Errorf("check parking photo order: %w", err))
		}

		return nil
	})
}

// Delete detaches a photo from its listing and soft-deletes the photo.
func (r *ParkingPhotoRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query, args, err := r.db.Builder.
		Select(parkingIDColumn, "photo_id").
		From(parkingPhotoTable).
		Where(sq.Eq{idColumn: id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build lookup parking photo query: %w", err)
	}

	var parkingID, photoID uuid.UUID
	if err := r.db.QueryRow(ctx, query, args...).Scan(&parkingID, &photoID); err != nil {
		if postgres.NoRowsFound(err) {
			return errs.ErrParkingPhotoNotFound
		}

		return fmt.Errorf("look up parking photo %s: %w", id, err)
	}

	return r.inTx(ctx, parkingID, func(tx pgx.Tx) error {
		query, args, err := r.db.Builder.Delete(parkingPhotoTable).Where(sq.Eq{idColumn: id}).ToSql()
		if err != nil {
			return fmt.Errorf("build delete parking photo query: %w", err)
		}

		tag, err := tx.Exec(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("delete parking photo %s: %w", id, err)
		}

		if tag.RowsAffected() == 0 {
			return errs.ErrParkingPhotoNotFound
		}

		query, args, err = r.db.Builder.
			Update(photoTable).
			Set(deletedAtColumn, time.Now()).
			Where(sq.Eq{idColumn: photoID, deletedAtColumn: nil}).
			ToSql()
		if err != nil {
			return fmt.Errorf("build soft-delete photo query: %w", err)
		}

		if _, err := tx.Exec(ctx, query, args...); err != nil {
			return fmt.Errorf("soft-delete photo %s: %w", photoID, err)
		}

		return nil
	})
}

// CountByParkingID returns how many photos a listing has.
func (r *ParkingPhotoRepo) CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error) {
	query, args, err := r.db.Builder.
		Select("COUNT(*)").
		From(parkingPhotoTable).
		Where(sq.Eq{parkingIDColumn: parkingID}).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("build count parking photos query: %w", err)
	}

	var count int
	if err := r.db.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count photos of parking %s: %w", parkingID, err)
	}

	return count, nil
}

func (r *ParkingPhotoRepo) selectPhotos() sq.SelectBuilder {
	return r.db.Builder.
		Select(parkingPhotoSelect).
		From(parkingPhotoTable).
		InnerJoin("photos ON parking_photos.photo_id = photos.id").
		Where(sq.Eq{"photos.deleted_at": nil})
}

// inTx runs write in a transaction that also touches the listing's
// updated_at, since its photos are part of it.
func (r *ParkingPhotoRepo) inTx(ctx context.Context, parkingID uuid.UUID, write func(tx pgx.Tx) error) error {
	return r.db.InTx(ctx, postgres.ReadCommitted, func(tx pgx.Tx) error {
		if err := write(tx); err != nil {
			return err
		}

		return r.touchParking(ctx, tx, parkingID)
	})
}

func (r *ParkingPhotoRepo) touchParking(ctx context.Context, tx pgx.Tx, parkingID uuid.UUID) error {
	query, args, err := r.db.Builder.
		Update(parkingTable).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{idColumn: parkingID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build touch parking query: %w", err)
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return translate(fmt.Errorf("touch parking %s: %w", parkingID, err))
	}

	return nil
}
