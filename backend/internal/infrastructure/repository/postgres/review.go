package postgres

import (
	"context"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	pg "github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type reviewRepository struct {
	db *pg.DB
}

func NewReviewRepository(store *pg.DB) *reviewRepository {
	return &reviewRepository{store}
}

func (r *reviewRepository) Create(ctx context.Context, review *aggregates.Review) (uuid.UUID, error) {
	return uuid.Nil, nil
}

func (r *reviewRepository) GetByID(ctx context.Context, id uuid.UUID) (*aggregates.Review, error) {
	return nil, nil
}

func (r *reviewRepository) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.Review, error) {
	return nil, nil
}

func (r *reviewRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}
