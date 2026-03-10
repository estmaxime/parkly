package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"parkly-backend/internal/domain/entities"
	dtos "parkly-backend/internal/infrastructure/storage/postgres/dto"
	repoerrors "parkly-backend/internal/repositories/errors"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

type ParkingPhotoPostgresRepo struct {
	db SQLDB
}

var parkingPhotoPostgresQueryBuilder = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

var parkingPhotoColumns = []string{"id", "parking_id", "image", "is_cover", "sort_order"}

func NewParkingPhotoPostgresRepo(db SQLDB) *ParkingPhotoPostgresRepo {
	return &ParkingPhotoPostgresRepo{db: db}
}

func (r *ParkingPhotoPostgresRepo) Create(ctx context.Context, photo *entities.ParkingPhoto) error {
	dto := dtos.ParkingPhotoDBDTOFromEntity(photo)

	query, args, err := parkingPhotoPostgresQueryBuilder.
		Insert("parking_photos").
		Columns(parkingPhotoColumns...).
		Values(dto.ID, dto.ParkingID, dto.Image, dto.IsCover, dto.SortOrder).
		ToSql()
	if err != nil {
		return fmt.Errorf("build create parking photo query: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("create parking photo %s: %w", photo.ID, err)
	}
	return nil
}

func (r *ParkingPhotoPostgresRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.ParkingPhoto, error) {
	query, args, err := parkingPhotoPostgresQueryBuilder.
		Select(parkingPhotoColumns...).
		From("parking_photos").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get parking photo %s query: %w", id, err)
	}

	var dto dtos.ParkingPhotoDBDTO
	err = r.db.QueryRowContext(ctx, query, args...).Scan(dto.ScanDest()...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repoerrors.NewParkingPhotoNotFoundError(id)
		}
		return nil, fmt.Errorf("get parking photo %s: %w", id, err)
	}

	return dto.ToEntity(), nil
}

func (r *ParkingPhotoPostgresRepo) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*entities.ParkingPhoto, error) {
	query, args, err := parkingPhotoPostgresQueryBuilder.
		Select(parkingPhotoColumns...).
		From("parking_photos").
		Where(sq.Eq{"parking_id": parkingID}).
		OrderBy("sort_order asc", "id asc").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query photos by parking %s: %w", parkingID, err)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query photos by parking %s: %w", parkingID, err)
	}
	defer rows.Close()

	var out []*entities.ParkingPhoto
	for rows.Next() {
		var dto dtos.ParkingPhotoDBDTO
		if err := rows.Scan(dto.ScanDest()...); err != nil {
			return nil, fmt.Errorf("scan parking photo: %w", err)
		}
		out = append(out, dto.ToEntity())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parking photos: %w", err)
	}

	return out, nil
}

func (r *ParkingPhotoPostgresRepo) Update(ctx context.Context, photo *entities.ParkingPhoto) error {
	dto := dtos.ParkingPhotoDBDTOFromEntity(photo)

	query, args, err := parkingPhotoPostgresQueryBuilder.
		Update("parking_photos").
		Set("parking_id", dto.ParkingID).
		Set("image", dto.Image).
		Set("is_cover", dto.IsCover).
		Set("sort_order", dto.SortOrder).
		Where(sq.Eq{"id": dto.ID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build update parking photo %s query: %w", photo.ID, err)
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update parking photo %s: %w", photo.ID, err)
	}
	return nil
}

func (r *ParkingPhotoPostgresRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query, args, err := parkingPhotoPostgresQueryBuilder.
		Delete("parking_photos").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build delete parking photo %s query: %w", id, err)
	}

	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("delete parking photo %s: %w", id, err)
	}
	return nil
}

func (r *ParkingPhotoPostgresRepo) CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error) {
	query, args, err := parkingPhotoPostgresQueryBuilder.
		Select("count(*)").
		From("parking_photos").
		Where(sq.Eq{"parking_id": parkingID}).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("build count parking photos by parking %s query: %w", parkingID, err)
	}

	var count int
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count parking photos by parking %s: %w", parkingID, err)
	}
	return count, nil
}
