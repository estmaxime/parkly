package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/repository/errs"
	"github.com/estmaxime/parkly/services/parking-operation/internal/repository/postgres/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
	appdto "github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
)

var _ service.ReviewRepository = (*ReviewRepository)(nil)

// ReviewRepository stores reviews.
type ReviewRepository struct {
	db *postgres.DB
}

// NewReviewRepository returns a ReviewRepository on db.
func NewReviewRepository(db *postgres.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

// Create inserts a review. A second review of the same listing by the same
// user is ErrReviewAlreadyExists.
func (r *ReviewRepository) Create(ctx context.Context, review *aggregate.Review) error {
	row := dto.FromReviewEntity(review)

	query, args, err := r.db.Builder.
		Insert(reviewTable).
		Columns(reviewColumns()...).
		Values(row.ID, row.ParkingID, row.UserID, row.Rating, row.ReviewText,
			row.EasyAccess, row.Safe, row.AccurateListing, row.GreatHost, row.Clean,
			row.CreatedAt, row.UpdatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("build insert review query: %w", err)
	}

	if _, err := r.db.Exec(ctx, query, args...); err != nil {
		if postgres.UniqueConstraintViolation(err) {
			return fmt.Errorf("%w: %w", errs.ErrReviewAlreadyExists, err)
		}

		return translate(fmt.Errorf("insert review: %w", err))
	}

	return nil
}

// GetByID returns a review that isn't deleted.
func (r *ReviewRepository) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error) {
	query, args, err := r.db.Builder.
		Select(reviewColumns()...).
		From(reviewTable).
		Where(sq.Eq{idColumn: id, deletedAtColumn: nil}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get review query: %w", err)
	}

	var row dto.Review
	if err := r.db.QueryRow(ctx, query, args...).Scan(row.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, errs.ErrReviewNotFound
		}

		return nil, fmt.Errorf("get review %s: %w", id, err)
	}

	return row.ToEntity(), nil
}

// ListByParkingID returns one page of a listing's reviews, newest first.
func (r *ReviewRepository) ListByParkingID(
	ctx context.Context, parkingID uuid.UUID, limit, offset uint64,
) ([]*aggregate.Review, error) {
	query, args, err := r.db.Builder.
		Select(reviewColumns()...).
		From(reviewTable).
		Where(sq.Eq{parkingIDColumn: parkingID, deletedAtColumn: nil}).
		OrderBy(createdAtColumn+" DESC", idColumn+" DESC").
		Limit(limit).
		Offset(offset).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list reviews query: %w", err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list reviews of parking %s: %w", parkingID, err)
	}
	defer rows.Close()

	reviews := make([]*aggregate.Review, 0)

	for rows.Next() {
		var row dto.Review
		if err := rows.Scan(row.ScanDest()...); err != nil {
			return nil, fmt.Errorf("scan review: %w", err)
		}

		reviews = append(reviews, row.ToEntity())
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate reviews: %w", err)
	}

	return reviews, nil
}

// Delete soft-deletes a review.
func (r *ReviewRepository) Delete(ctx context.Context, id uuid.UUID) error {
	now := time.Now()

	query, args, err := r.db.Builder.
		Update(reviewTable).
		Set(deletedAtColumn, now).
		Set(updatedAtColumn, now).
		Where(sq.Eq{idColumn: id, deletedAtColumn: nil}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build delete review query: %w", err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("delete review %s: %w", id, err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrReviewNotFound
	}

	return nil
}

// Rating returns what the reviews of a listing that aren't deleted add up to.
func (r *ReviewRepository) Rating(ctx context.Context, parkingID uuid.UUID) (*appdto.Rating, error) {
	var rating appdto.Rating

	err := r.db.QueryRow(ctx, ratingQuery, parkingID).Scan(
		&rating.Average, &rating.Count,
		&rating.EasyAccess, &rating.Safe, &rating.AccurateListing, &rating.GreatHost, &rating.Clean,
	)
	if err != nil {
		return nil, fmt.Errorf("get rating of parking %s: %w", parkingID, err)
	}

	return &rating, nil
}
