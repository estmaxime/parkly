package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"

	sq "github.com/Masterminds/squirrel"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	pg "github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var _ application.ParkingPhotoRepository = (*ParkingPhotoRepo)(nil)

type ParkingPhotoRepo struct {
	db *pg.DB
}

func NewParkingPhotoRepository(db *pg.DB) *ParkingPhotoRepo {
	return &ParkingPhotoRepo{db: db}
}

func (r *ParkingPhotoRepo) Add(ctx context.Context, photo *aggregate.ParkingPhoto) error {
	const op = "postgres.(ParkingPhotoRepo).Add"
	photoDTO := dto.ParkingPhotoFromEntity(photo)

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("%s: begin tx: %w", op, err)
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	photoQuery, photoArgs, err := r.db.Builder.
		Insert(photoTable).
		Columns(photoColumns...).
		Values(photoDTO.Photo.ID, photoDTO.Photo.StorageKey, photoDTO.Photo.ContentType, photoDTO.Photo.CreatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build create photo query: %w", op, err)
	}

	tag, err := tx.Exec(ctx, photoQuery, photoArgs...)
	if err != nil {
		return fmt.Errorf("%s: insert general photo metadata: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrPhotoAlreadyExists
	}

	parkingPhotoQuery, parkingPhotoArgs, err := r.db.Builder.
		Insert(parkingPhotoTable).
		Columns(parkingPhotoColumns...).
		Values(photoDTO.ID, photoDTO.ParkingID, photoDTO.Photo.ID, photoDTO.IsCover, photoDTO.SortOrder).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build create parking photo query: %w", op, err)
	}

	_, err = tx.Exec(ctx, parkingPhotoQuery, parkingPhotoArgs...)
	if err != nil {
		if translated := errs.TranslatePG(err); translated != err {
			return translated
		}
		return fmt.Errorf("%s: insert parking photo metadata: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit tx: %w", op, err)
	}

	tx = nil
	_ = r.touchParkingUpdatedAt(ctx, photoDTO.ParkingID)
	return nil
}

func (r *ParkingPhotoRepo) BulkAdd(ctx context.Context, photos []*aggregate.ParkingPhoto) error {
	const op = "postgres.(ParkingPhotoRepo).BulkAdd"
	var photoDTOs []*dto.ParkingPhoto
	for _, photo := range photos {
		photoDTOs = append(photoDTOs, dto.ParkingPhotoFromEntity(photo))
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("%s: begin tx: %w", op, err)
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qb := r.db.Builder.Insert(photoTable).Columns(photoColumns...)
	for _, d := range photoDTOs {
		qb = qb.Values(d.Photo.ID, d.Photo.StorageKey,
			d.Photo.ContentType, d.Photo.CreatedAt)
	}
	photoQuery, photoArgs, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("%s: build bulk create photo query: %w", op, err)
	}

	if _, err = tx.Exec(ctx, photoQuery, photoArgs...); err != nil {
		return fmt.Errorf("%s: insert general photo metadata: %w", op, err)
	}

	parkingPhotoQB := r.db.Builder.Insert(parkingPhotoTable).Columns(parkingPhotoColumns...)
	for _, d := range photoDTOs {
		parkingPhotoQB = parkingPhotoQB.Values(d.ID, d.ParkingID, d.Photo.ID, d.IsCover, d.SortOrder)
	}
	query, args, err := parkingPhotoQB.ToSql()
	if err != nil {
		return fmt.Errorf("%s: build bulk create parking photos query: %w", op, err)
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: bulk create parking photos: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit tx: %w", op, err)
	}

	tx = nil
	if len(photoDTOs) > 0 {
		_ = r.touchParkingUpdatedAt(ctx, photoDTOs[0].ParkingID)
	}
	return nil
}

func (r *ParkingPhotoRepo) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
	const op = "postgres.(ParkingPhotoRepo).GetByID"

	query, args, err := r.db.Builder.
		Select("parking_photos.id, parking_photos.parking_id, photos.id AS photo_id, photos.storage_key, photos.content_type, photos.created_at, parking_photos.is_cover, parking_photos.sort_order").
		From(parkingPhotoTable).
		InnerJoin("photos ON parking_photos.photo_id = photos.id").
		Where(sq.Eq{"parking_photos.id": id}).
		Where(sq.Eq{"photos.deleted_at": nil}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build get parking photo %s query: %w", op, id, err)
	}

	var parkingPhotoDTO dto.ParkingPhoto
	if err = r.db.QueryRow(ctx, query, args...).Scan(parkingPhotoDTO.ScanDest()...); err != nil {
		if pg.NoRowsFound(err) {
			return nil, errs.ErrParkingPhotoNotFound
		}
		return nil, fmt.Errorf("%s: query parking photo: %w", op, err)
	}

	parkingPhoto, err := parkingPhotoDTO.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("%s: convert to entity: %w", op, err)
	}
	return parkingPhoto, nil
}

func (r *ParkingPhotoRepo) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error) {
	const op = "postgres.(ParkingPhotoRepo).GetByParkingID"

	query, args, err := r.db.Builder.
		Select("parking_photos.id, parking_photos.parking_id, photos.id AS photo_id, photos.storage_key, photos.content_type, photos.created_at, parking_photos.is_cover, parking_photos.sort_order").
		From(parkingPhotoTable).
		InnerJoin("photos ON parking_photos.photo_id = photos.id").
		Where(sq.Eq{"parking_id": parkingID}).
		Where(sq.Eq{"photos.deleted_at": nil}).
		OrderBy("sort_order asc", "id asc").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query photos by parking: %w", op, err)
	}

	var rows pgx.Rows
	rows, err = r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query photos by parking: %w", op, err)
	}
	defer rows.Close()

	var out []*aggregate.ParkingPhoto
	for rows.Next() {
		var parkingPhotoDTO dto.ParkingPhoto
		if err = rows.Scan(parkingPhotoDTO.ScanDest()...); err != nil {
			return nil, fmt.Errorf("%s: scan parking photo: %w", op, err)
		}

		var parkingPhoto *aggregate.ParkingPhoto
		parkingPhoto, err = parkingPhotoDTO.ToEntity()
		if err != nil {
			return nil, fmt.Errorf("%s: convert to entity: %w", op, err)
		}
		out = append(out, parkingPhoto)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate parking photos: %w", op, err)
	}

	return out, nil
}

func (r *ParkingPhotoRepo) Update(ctx context.Context, photo *aggregate.ParkingPhoto) error {
	const op = "postgres.(ParkingPhotoRepo).Update"
	parkingPhotoDTO := dto.ParkingPhotoFromEntity(photo)

	query, args, err := r.db.Builder.
		Update(parkingPhotoTable).
		Set("parking_id", parkingPhotoDTO.ParkingID).
		Set("is_cover", parkingPhotoDTO.IsCover).
		Set("sort_order", parkingPhotoDTO.SortOrder).
		Where(sq.Eq{"id": parkingPhotoDTO.ID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build update parking photo query: %w", op, err)
	}

	ct, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: update parking photo: %w", op, err)
	}
	if ct.RowsAffected() == 0 {
		return errs.ErrParkingPhotoNotFound
	}
	_ = r.touchParkingUpdatedAt(ctx, parkingPhotoDTO.ParkingID)
	return nil
}

func (r *ParkingPhotoRepo) DeleteByParkingID(ctx context.Context, parkingID uuid.UUID) error {
	const op = "postgres.(ParkingPhotoRepo).SoftDeleteByParking"

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("%s: begin tx: %w", op, err)
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	idsQuery, idsArgs, err := r.db.Builder.
		Select("photo_id").
		From(parkingPhotoTable).
		Where(sq.Eq{"parking_id": parkingID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build select ids: %w", op, err)
	}

	rows, err := tx.Query(ctx, idsQuery, idsArgs...)
	if err != nil {
		return fmt.Errorf("%s: select photo ids: %w", op, err)
	}
	photoIDs, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return fmt.Errorf("%s: collect photo ids: %w", op, err)
	}
	if len(photoIDs) == 0 {
		tx = nil
		return nil
	}

	updPhotos, updPhotosArgs, err := r.db.Builder.
		Update(photoTable).
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": photoIDs}).
		Where(sq.Eq{"deleted_at": nil}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build update photos: %w", op, err)
	}
	if _, err = tx.Exec(ctx, updPhotos, updPhotosArgs...); err != nil {
		return fmt.Errorf("%s: soft-delete photos: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit: %w", op, err)
	}
	tx = nil
	return nil
}

func (r *ParkingPhotoRepo) Delete(ctx context.Context, parkingPhotoID uuid.UUID) error {
	const op = "postgres.(ParkingPhotoRepo).Delete"

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("%s: begin tx: %w", op, err)
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	var parkingID, storedPhotoID uuid.UUID
	lookupQuery, lookupArgs, err := r.db.Builder.
		Select("parking_photos.parking_id", "parking_photos.photo_id").
		From(parkingPhotoTable).
		InnerJoin("photos ON parking_photos.photo_id = photos.id").
		Where(sq.Eq{"parking_photos.id": parkingPhotoID}).
		Where(sq.Eq{"photos.deleted_at": nil}).
		Limit(1).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build lookup parking photo query: %w", op, err)
	}
	if err = tx.QueryRow(ctx, lookupQuery, lookupArgs...).Scan(&parkingID, &storedPhotoID); err != nil {
		if pg.NoRowsFound(err) {
			return errs.ErrParkingPhotoNotFound
		}
		return fmt.Errorf("%s: lookup parking photo: %w", op, err)
	}

	query, args, err := r.db.Builder.
		Update(photoTable).
		Set(deletedAtColumn, time.Now()).
		Where(sq.Eq{"id": storedPhotoID}).
		Where(sq.Eq{deletedAtColumn: nil}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build delete parking photo query: %w", op, err)
	}

	ct, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: executing delete parking photo: %w", op, err)
	}
	if ct.RowsAffected() == 0 {
		return errs.ErrParkingPhotoNotFound
	}

	deleteQuery, deleteArgs, err := r.db.Builder.
		Delete(parkingPhotoTable).
		Where(sq.Eq{"id": parkingPhotoID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build delete parking photo association query: %w", op, err)
	}
	ct, err = tx.Exec(ctx, deleteQuery, deleteArgs...)
	if err != nil {
		return fmt.Errorf("%s: delete parking photo association: %w", op, err)
	}
	if ct.RowsAffected() == 0 {
		return errs.ErrParkingPhotoNotFound
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit tx: %w", op, err)
	}

	tx = nil
	_ = r.touchParkingUpdatedAt(ctx, parkingID)
	return nil
}

func (r *ParkingPhotoRepo) UpdateAll(ctx context.Context, photos []*aggregate.ParkingPhoto) error {
	const op = "postgres.(ParkingPhotoRepo).UpdateAll"
	if len(photos) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("%s: begin tx: %w", op, err)
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	ids := make([]uuid.UUID, len(photos))
	isCovers := make([]bool, len(photos))
	sortOrders := make([]int, len(photos))
	parkingID := photos[0].ParkingID.UUID()

	for i, p := range photos {
		d := dto.ParkingPhotoFromEntity(p)
		ids[i] = d.ID
		isCovers[i] = d.IsCover
		sortOrders[i] = d.SortOrder
	}

	if _, err = tx.Exec(ctx, "SET CONSTRAINTS parking_photos_order_unique DEFERRED"); err != nil {
		return fmt.Errorf("%s: defer parking photo order constraint: %w", op, err)
	}

	demoteQuery, demoteArgs, err := r.db.Builder.
		Update(parkingPhotoTable).
		Set("is_cover", false).
		Where(sq.Eq{"parking_id": parkingID}).
		Where(sq.Eq{"is_cover": true}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build demote covers query: %w", op, err)
	}

	if _, err = tx.Exec(ctx, demoteQuery, demoteArgs...); err != nil {
		return fmt.Errorf("%s: demote existing covers: %w", op, err)
	}

	_, err = tx.Exec(ctx, BulkUpdateParkingPhotosQuery, ids, isCovers, sortOrders)
	if err != nil {
		return fmt.Errorf("%s: bulk update parking photos: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit tx: %w", op, err)
	}

	tx = nil
	_ = r.touchParkingUpdatedAt(ctx, parkingID)
	return nil
}

func (r *ParkingPhotoRepo) touchParkingUpdatedAt(ctx context.Context, parkingID uuid.UUID) error {
	query, args, err := r.db.Builder.
		Update(parkingTable).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{idColumn: parkingID}).
		ToSql()
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, query, args...)
	return err
}

func (r *ParkingPhotoRepo) CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error) {
	query, args, err := r.db.Builder.
		Select("count(*)").
		From(parkingPhotoTable).
		Where(sq.Eq{"parking_id": parkingID}).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("build count parking photos by parking %s query: %w", parkingID, err)
	}

	var count int
	if err = r.db.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count parking photos by parking %s: %w", parkingID, err)
	}
	return count, nil
}
