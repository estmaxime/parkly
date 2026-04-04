package postgres

import (
	"context"
	"fmt"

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

const parkingPhotoTable = "parking_photos"

var parkingPhotoColumns = []string{"id", "parking_id", "image", "is_cover", "sort_order"}

func NewParkingPhotoRepository(db *pg.DB) *parkingPhotoRepo {
	return &parkingPhotoRepo{db: db}
}

func (r *parkingPhotoRepo) Create(ctx context.Context, photo *aggregate.ParkingPhoto) error {
	photoDTO := dto.ParkingPhotoDBDTOFromEntity(photo)

	query, args, err := r.db.Builder.
		Insert(parkingPhotoTable).
		Columns(parkingPhotoColumns...).
		Values(photoDTO.ID, photoDTO.ParkingID, photoDTO.Image, photoDTO.IsCover, photoDTO.SortOrder).
		ToSql()
	if err != nil {
		return fmt.Errorf("build create parking photo query: %w", err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("create parking photo %s: %w", photo.ID, err)
	}
	return nil
}

func (r *parkingPhotoRepo) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
	query, args, err := r.db.Builder.
		Select(parkingPhotoColumns...).
		From(parkingPhotoTable).
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get parking photo %s query: %w", id, err)
	}

	var parkingDTO dto.ParkingPhotoDBDTO
	err = r.db.QueryRow(ctx, query, args...).Scan(parkingDTO.ScanDest()...)
	if err != nil {
		if pg.NoRowsFound(err) {
			return nil, errs.ErrParkingPhotoNotFound
		}
		return nil, fmt.Errorf("get parking photo %s: %w", id, err)
	}

	return parkingDTO.ToEntity(), nil
}

func (r *parkingPhotoRepo) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error) {
	query, args, err := r.db.Builder.
		Select(parkingPhotoColumns...).
		From(parkingPhotoTable).
		Where(sq.Eq{"parking_id": parkingID}).
		OrderBy("sort_order asc", "id asc").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query photos by parking %s: %w", parkingID, err)
	}

	var rows pgx.Rows
	rows, err = r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query photos by parking %s: %w", parkingID, err)
	}
	defer rows.Close()

	var out []*aggregate.ParkingPhoto
	for rows.Next() {
		var parkingPhotoDTO dto.ParkingPhotoDBDTO
		if err = rows.Scan(parkingPhotoDTO.ScanDest()...); err != nil {
			return nil, fmt.Errorf("scan parking photo: %w", err)
		}
		out = append(out, parkingPhotoDTO.ToEntity())
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parking photos: %w", err)
	}

	return out, nil
}

func (r *parkingPhotoRepo) Update(ctx context.Context, photo *aggregate.ParkingPhoto) error {
	parkingPhotoDTO := dto.ParkingPhotoDBDTOFromEntity(photo)

	query, args, err := r.db.Builder.
		Update(parkingPhotoTable).
		Set("parking_id", parkingPhotoDTO.ParkingID).
		Set("image", parkingPhotoDTO.Image).
		Set("is_cover", parkingPhotoDTO.IsCover).
		Set("sort_order", parkingPhotoDTO.SortOrder).
		Where(sq.Eq{"id": parkingPhotoDTO.ID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build update parking photo %s query: %w", photo.ID, err)
	}

	ct, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update parking photo %s: %w", photo.ID, err)
	}
	if ct.RowsAffected() == 0 {
		return errs.ErrParkingPhotoNotFound
	}
	return nil
}

func (r *parkingPhotoRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query, args, err := r.db.Builder.
		Delete(parkingPhotoTable).
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build delete parking photo %s query: %w", id, err)
	}

	ct, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("delete parking photo %s: %w", id, err)
	}
	if ct.RowsAffected() == 0 {
		return errs.ErrParkingPhotoNotFound
	}
	return nil
}

func (r *parkingPhotoRepo) UpdateAll(ctx context.Context, photos []*aggregate.ParkingPhoto) error {
	const op = "postgres.(parkingPhotoRepo).UpdateAll"

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("%s: begin tx: %w", op, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	for _, photo := range photos {
		photoDTO := dto.ParkingPhotoDBDTOFromEntity(photo)
		query, args, qErr := r.db.Builder.
			Update(parkingPhotoTable).
			Set("is_cover", photoDTO.IsCover).
			Set("sort_order", photoDTO.SortOrder).
			Where(sq.Eq{"id": photoDTO.ID}).
			ToSql()
		if qErr != nil {
			err = fmt.Errorf("%s: build update photo %s query: %w", op, photo.ID, qErr)
			return err
		}
		if _, err = tx.Exec(ctx, query, args...); err != nil {
			return fmt.Errorf("%s: update photo %s: %w", op, photo.ID, err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit tx: %w", op, err)
	}
	return nil
}

func (r *parkingPhotoRepo) CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error) {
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
