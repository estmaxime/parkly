package postgres

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	pg "github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type reviewRepository struct {
	db *pg.DB
}

func NewReviewRepository(store *pg.DB) *reviewRepository {
	return &reviewRepository{store}
}

func (r *reviewRepository) Create(ctx context.Context, review *aggregate.Review) (uuid.UUID, error) {
	const op = "postgres.(reviewRepository).Create"
	d := dto.FromReviewEntity(review)

	query, args, err := r.db.Builder.
		Insert(reviewTable).
		Columns(idColumn, parkingIDColumn, userIDColumn,
			ratingColumn, reviewTextColumn,
			easyAccessColumn, safeColumn, accurateListingColumn, greatHostColumn, cleanColumn,
			createdAtColumn, updatedAtColumn).
		Values(d.ID, d.ParkingID, d.UserID,
			d.Rating, d.ReviewText,
			d.EasyAccess, d.Safe, d.AccurateListing, d.GreatHost, d.Clean,
			d.CreatedAt, d.UpdatedAt).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var id uuid.UUID
	err = r.db.QueryRow(ctx, query, args...).Scan(&id)
	if err != nil {
		if pg.UniqueConstraintViolation(err) {
			return uuid.Nil, repoerrs.ErrReviewAlreadyExists
		}
		return uuid.Nil, fmt.Errorf("%s: execute query: %w", op, err)
	}

	return id, nil
}

func (r *reviewRepository) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error) {
	const op = "postgres.(reviewRepository).GetByID"
	var d dto.ReviewDTO

	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			ratingColumn, reviewTextColumn,
			easyAccessColumn, safeColumn, accurateListingColumn, greatHostColumn, cleanColumn,
			createdAtColumn, updatedAtColumn, deletedAtColumn).
		From(reviewTable).
		Where(sq.And{sq.Eq{idColumn: id}, sq.Expr(deletedAtColumn + " IS NULL")}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	err = r.db.QueryRow(ctx, query, args...).Scan(
		&d.ID, &d.ParkingID, &d.UserID,
		&d.Rating, &d.ReviewText,
		&d.EasyAccess, &d.Safe, &d.AccurateListing, &d.GreatHost, &d.Clean,
		&d.CreatedAt, &d.UpdatedAt, &d.DeletedAt)
	if err != nil {
		if pg.NoRowsFound(err) {
			return nil, repoerrs.ErrReviewNotFound
		}
		return nil, fmt.Errorf("%s: execute query: %w", op, err)
	}

	review, err := d.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("%s: convert to entity: %w", op, err)
	}
	return review, nil
}

func (r *reviewRepository) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error) {
	const op = "postgres.(reviewRepository).GetByParkingID"

	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			ratingColumn, reviewTextColumn,
			easyAccessColumn, safeColumn, accurateListingColumn, greatHostColumn, cleanColumn,
			createdAtColumn, updatedAtColumn, deletedAtColumn).
		From(reviewTable).
		Where(sq.And{sq.Eq{parkingIDColumn: parkingID}, sq.Expr(deletedAtColumn + " IS NULL")}).
		OrderBy(createdAtColumn + " desc").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()

	reviews := make([]*aggregate.Review, 0)
	for rows.Next() {
		var d dto.ReviewDTO
		err = rows.Scan(
			&d.ID, &d.ParkingID, &d.UserID,
			&d.Rating, &d.ReviewText,
			&d.EasyAccess, &d.Safe, &d.AccurateListing, &d.GreatHost, &d.Clean,
			&d.CreatedAt, &d.UpdatedAt, &d.DeletedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}

		review, toEntityErr := d.ToEntity()
		if toEntityErr != nil {
			return nil, fmt.Errorf("%s: convert to entity: %w", op, toEntityErr)
		}
		reviews = append(reviews, review)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate rows: %w", op, err)
	}

	return reviews, nil
}

func (r *reviewRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const op = "postgres.(reviewRepository).Delete"

	query, args, err := r.db.Builder.
		Update(reviewTable).
		Set(deletedAtColumn, time.Now()).
		Set(updatedAtColumn, time.Now()).
		Where(sq.And{sq.Eq{idColumn: id}, sq.Expr(deletedAtColumn + " IS NULL")}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return repoerrs.ErrReviewNotFound
	}
	return nil
}
