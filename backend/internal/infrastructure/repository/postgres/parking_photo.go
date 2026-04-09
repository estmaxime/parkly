package postgres

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	pg "github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type parkingPhotoRepo struct {
	db *pg.DB
}

func NewParkingPhotoRepository(db *pg.DB) *parkingPhotoRepo {
	return &parkingPhotoRepo{db: db}
}

func (r *parkingPhotoRepo) Add(ctx context.Context, photo *aggregate.ParkingPhoto) error {
	const op = "postgres.(parkingPhotoRepo).Add"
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

	parkingPhotoQuery, parkingPhotoArgs, err := r.db.Builder.
		Insert(parkingPhotoTable).
		Columns(parkingPhotoColumns...).
		Values(photoDTO.ID, photoDTO.ParkingID, photoDTO.Photo.ID, photoDTO.IsCover, photoDTO.SortOrder).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build create parking photo query: %w", op, err)
	}

	photoQuery, photoArgs, err := r.db.Builder.
		Insert(photoTable).
		Columns(photoColumns...).
		Values(photoDTO.Photo.ID, photoDTO.Photo.StorageKey, photoDTO.Photo.PublicURL, photoDTO.Photo.UploadedBy, photoDTO.Photo.ContentType, photoDTO.Photo.CreatedAt).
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

	_, err = tx.Exec(ctx, parkingPhotoQuery, parkingPhotoArgs...)
	if err != nil {
		return fmt.Errorf("%s: insert parking photo metadata: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit tx: %w", op, err)
	}

	tx = nil
	return nil
}

func (r *parkingPhotoRepo) BulkAdd(ctx context.Context, photos []*aggregate.ParkingPhoto) error {
	const op = "postgres.(parkingPhotoRepo).BulkAdd"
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
		qb = qb.Values(d.Photo.ID, d.Photo.StorageKey, d.Photo.PublicURL,
			d.Photo.UploadedBy, d.Photo.ContentType, d.Photo.CreatedAt)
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
	return nil
}

func (r *parkingPhotoRepo) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
	const op = "postgres.(parkingPhotoRepo).GetByID"

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return nil, fmt.Errorf("%s: begin tx: %w", op, err)
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	parkingPhotoQuery, parkingPhotoArgs, err := r.db.Builder.
		Select(parkingPhotoColumns...).
		From(parkingPhotoTable).
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build get parking photo %s query: %w", op, id, err)
	}

	var photoDTO dto.ParkingPhoto
	err = tx.QueryRow(ctx, parkingPhotoQuery, parkingPhotoArgs...).Scan(photoDTO.ScanPartialDest()...)
	if err != nil {
		if pg.NoRowsFound(err) {
			return nil, errs.ErrParkingPhotoNotFound
		}
		return nil, fmt.Errorf("%s: query photo: %w", op, err)
	}

	photoQuery, photoArgs, err := r.db.Builder.
		Select(photoColumns...).
		From(photoTable).
		Where(sq.Eq{"id": photoDTO.Photo.ID}).
		Where(sq.Eq{deletedAtColumn: nil}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build get photo %s query: %w", op, id, err)
	}

	var photo dto.Photo
	err = tx.QueryRow(ctx, photoQuery, photoArgs...).Scan(photo.ScanDest()...)
	if err != nil {
		if pg.NoRowsFound(err) {
			return nil, errs.ErrPhotoNotFound
		}
		return nil, fmt.Errorf("%s: query parking photo: %w", op, err)
	}

	photoDTO.Photo.ID = photo.ID
	photoDTO.Photo.StorageKey = photo.StorageKey
	photoDTO.Photo.PublicURL = photo.PublicURL
	photoDTO.Photo.UploadedBy = photo.UploadedBy
	photoDTO.Photo.ContentType = photo.ContentType
	photoDTO.Photo.CreatedAt = photo.CreatedAt

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("%s: commit tx: %w", op, err)
	}

	tx = nil
	return photoDTO.ToEntity()
}

func (r *parkingPhotoRepo) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error) {
	const op = "postgres.(parkingPhotoRepo).GetByParkingID"

	query, args, err := r.db.Builder.
		Select("parking_photos.id, parking_photos.parking_id, photos.id AS photo_id, photos.storage_key, photos.public_url, photos.uploaded_by, photos.content_type, photos.created_by, parking_photos.is_cover, parking_photos.sort_order").
		From(parkingPhotoTable).
		InnerJoin(photoTable, sq.Eq{"parking_photos.photo_id": "photos.id"}).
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

func (r *parkingPhotoRepo) Update(ctx context.Context, photo *aggregate.ParkingPhoto) error {
	const op = "postgres.(parkingPhotoRepo).Update"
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
	return nil
}

func (r *parkingPhotoRepo) DeleteByParkingID(ctx context.Context, parkingID uuid.UUID) error {
	const op = "postgres.(parkingPhotoRepo).SoftDeleteByParking"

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

func (r *parkingPhotoRepo) Delete(ctx context.Context, photoID uuid.UUID) error {
	const op = "postgres.(parkingPhotoRepo).Delete"

	query, args, err := r.db.Builder.
		Update(photoTable).
		Set(deletedAtColumn, time.Now()).
		Where(sq.Eq{"id": photoID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build delete parking photo query: %w", op, err)
	}

	ct, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: executing delete parking photo: %w", op, err)
	}
	if ct.RowsAffected() == 0 {
		return errs.ErrParkingPhotoNotFound
	}
	return nil
}

func (r *parkingPhotoRepo) UpdateAll(ctx context.Context, photos []*aggregate.ParkingPhoto) error {
	const op = "postgres.(parkingPhotoRepo).UpdateAll"
	if len(photos) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, len(photos))
	isCovers := make([]bool, len(photos))
	sortOrders := make([]int, len(photos))

	for i, p := range photos {
		d := dto.ParkingPhotoFromEntity(p)
		ids[i] = d.ID
		isCovers[i] = d.IsCover
		sortOrders[i] = d.SortOrder
	}

	_, err := r.db.Exec(ctx, BulkUpdateParkingPhotosQuery, ids, isCovers, sortOrders)
	if err != nil {
		return fmt.Errorf("%s: bulk update parking photos: %w", op, err)
	}
	return nil
}
