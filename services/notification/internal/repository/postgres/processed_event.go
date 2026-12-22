package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	"github.com/estmaxime/parkly/services/notification/internal/service"
)

// ProcessedEventRepository remembers handled events in processed_events.
type ProcessedEventRepository struct {
	db *postgres.DB
}

var _ service.ProcessedEventRepository = (*ProcessedEventRepository)(nil)

// NewProcessedEventRepository returns a ProcessedEventRepository on db.
func NewProcessedEventRepository(db *postgres.DB) *ProcessedEventRepository {
	return &ProcessedEventRepository{db: db}
}

// Exists reports whether the event was handled.
func (r *ProcessedEventRepository) Exists(ctx context.Context, eventID uuid.UUID) (bool, error) {
	var exists bool

	err := r.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM processed_events WHERE event_id = $1)", eventID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("look up processed event %s: %w", eventID, err)
	}

	return exists, nil
}

// Add remembers that the event was handled. Doing it twice is fine.
func (r *ProcessedEventRepository) Add(ctx context.Context, eventID uuid.UUID) error {
	_, err := r.db.Exec(ctx, "INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT DO NOTHING", eventID)
	if err != nil {
		return fmt.Errorf("add processed event %s: %w", eventID, err)
	}

	return nil
}

// DeleteBefore forgets the events handled before t and returns how many.
func (r *ProcessedEventRepository) DeleteBefore(ctx context.Context, t time.Time) (int64, error) {
	tag, err := r.db.Exec(ctx, "DELETE FROM processed_events WHERE processed_at < $1", t)
	if err != nil {
		return 0, fmt.Errorf("delete old processed events: %w", err)
	}

	return tag.RowsAffected(), nil
}
