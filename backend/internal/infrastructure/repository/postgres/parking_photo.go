package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	pg "github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/jackc/pgx/v5"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

// TODO: remake queries, delete parkingPhotoColumns

type ParkingPhotoPostgresRepo struct {
	db *pg.DB
}

var parkingPhotoColumns = []string{"id", "parking_id", "image", "is_cover", "sort_order"}

func NewParkingPhotoPostgresRepo(db *pg.DB) *ParkingPhotoPostgresRepo {
	return &ParkingPhotoPostgresRepo{db: db}
}

func (r *ParkingPhotoPostgresRepo) Create(ctx context.Context, photo *aggregates.ParkingPhoto) error {
	photoDTO := dto.ParkingPhotoDBDTOFromEntity(photo)

	query, args, err := r.db.Builder.
		Insert("parking_photos").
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

func (r *ParkingPhotoPostgresRepo) GetByID(ctx context.Context, id uuid.UUID) (*aggregates.ParkingPhoto, error) {
	query, args, err := r.db.Builder.
		Select(parkingPhotoColumns...).
		From("parking_photos").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get parking photo %s query: %w", id, err)
	}

	var parkingDTO dto.ParkingPhotoDBDTO
	err = r.db.QueryRow(ctx, query, args...).Scan(&parkingDTO)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrParkingPhotoNotFound
		}
		return nil, fmt.Errorf("get parking photo %s: %w", id, err)
	}

	return parkingDTO.ToEntity(), nil
}

func (r *ParkingPhotoPostgresRepo) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.ParkingPhoto, error) {
	query, args, err := r.db.Builder.
		Select(parkingPhotoColumns...).
		From("parking_photos").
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

	var out []*aggregates.ParkingPhoto
	for rows.Next() {
		var parkingPhotoDTO dto.ParkingPhotoDBDTO
		if err = rows.Scan(&parkingPhotoDTO); err != nil {
			return nil, fmt.Errorf("scan parking photo: %w", err)
		}
		out = append(out, parkingPhotoDTO.ToEntity())
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parking photos: %w", err)
	}

	return out, nil
}

func (r *ParkingPhotoPostgresRepo) Update(ctx context.Context, photo *aggregates.ParkingPhoto) error {
	parkingPhotoDTO := dto.ParkingPhotoDBDTOFromEntity(photo)

	query, args, err := r.db.Builder.
		Update("parking_photos").
		Set("parking_id", parkingPhotoDTO.ParkingID).
		Set("image", parkingPhotoDTO.Image).
		Set("is_cover", parkingPhotoDTO.IsCover).
		Set("sort_order", parkingPhotoDTO.SortOrder).
		Where(sq.Eq{"id": parkingPhotoDTO.ID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build update parking photo %s query: %w", photo.ID, err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update parking photo %s: %w", photo.ID, err)
	}
	return nil
}

func (r *ParkingPhotoPostgresRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query, args, err := r.db.Builder.
		Delete("parking_photos").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build delete parking photo %s query: %w", id, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("delete parking photo %s: %w", id, err)
	}
	return nil
}

func (r *ParkingPhotoPostgresRepo) CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error) {
	query, args, err := r.db.Builder.
		Select("count(*)").
		From("parking_photos").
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
