package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"parkly-backend/internal/domain/entities"
	repoerrors "parkly-backend/internal/repositories/errors"
	"parkly-backend/pkg/postgre"

	"github.com/google/uuid"
)

type ParkingPhotoPostgresRepo struct {
	db postgre.DBInteraction
}

func NewParkingPhotoPostgresRepo(db postgre.DBInteraction) *ParkingPhotoPostgresRepo {
	return &ParkingPhotoPostgresRepo{db: db}
}

func (r *ParkingPhotoPostgresRepo) Create(ctx context.Context, photo *entities.ParkingPhoto) error {
	const query = `
insert into parking_photos (id, parking_id, image, is_cover, sort_order)
values ($1, $2, $3, $4, $5)`

	_, err := r.db.ExecContext(
		ctx,
		query,
		photo.ID,
		photo.ParkingID,
		photo.Image,
		photo.IsCover,
		photo.SortOrder,
	)
	if err != nil {
		return fmt.Errorf("create parking photo %s: %w", photo.ID, err)
	}
	return nil
}

func (r *ParkingPhotoPostgresRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.ParkingPhoto, error) {
	const query = `
select id, parking_id, image, is_cover, sort_order
from parking_photos
where id = $1`

	var photo entities.ParkingPhoto
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&photo.ID,
		&photo.ParkingID,
		&photo.Image,
		&photo.IsCover,
		&photo.SortOrder,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repoerrors.NewParkingPhotoNotFoundError(id)
		}
		return nil, fmt.Errorf("get parking photo %s: %w", id, err)
	}

	return &photo, nil
}

func (r *ParkingPhotoPostgresRepo) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*entities.ParkingPhoto, error) {
	const query = `
select id, parking_id, image, is_cover, sort_order
from parking_photos
where parking_id = $1
order by sort_order asc, id asc`

	rows, err := r.db.QueryContext(ctx, query, parkingID)
	if err != nil {
		return nil, fmt.Errorf("query photos by parking %s: %w", parkingID, err)
	}
	defer rows.Close()

	var out []*entities.ParkingPhoto
	for rows.Next() {
		var photo entities.ParkingPhoto
		if err := rows.Scan(&photo.ID, &photo.ParkingID, &photo.Image, &photo.IsCover, &photo.SortOrder); err != nil {
			return nil, fmt.Errorf("scan parking photo: %w", err)
		}
		out = append(out, &photo)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parking photos: %w", err)
	}

	return out, nil
}

func (r *ParkingPhotoPostgresRepo) Update(ctx context.Context, photo *entities.ParkingPhoto) error {
	const query = `
update parking_photos set
	parking_id = $2,
	image = $3,
	is_cover = $4,
	sort_order = $5
where id = $1`

	_, err := r.db.ExecContext(
		ctx,
		query,
		photo.ID,
		photo.ParkingID,
		photo.Image,
		photo.IsCover,
		photo.SortOrder,
	)
	if err != nil {
		return fmt.Errorf("update parking photo %s: %w", photo.ID, err)
	}
	return nil
}

func (r *ParkingPhotoPostgresRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `delete from parking_photos where id = $1`
	if _, err := r.db.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("delete parking photo %s: %w", id, err)
	}
	return nil
}

func (r *ParkingPhotoPostgresRepo) CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error) {
	const query = `select count(*) from parking_photos where parking_id = $1`
	var count int
	if err := r.db.QueryRowContext(ctx, query, parkingID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count parking photos by parking %s: %w", parkingID, err)
	}
	return count, nil
}
