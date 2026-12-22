package postgres

import (
	"errors"
	"regexp"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v3"

	"github.com/estmaxime/parkly/internal/domain/entity"
)

// Two events for one payment can be applied at the same time, so the update itself has to check that the
// payment isn't settled yet.
func TestPaymentRepository_ChangeUnsettledStatus(t *testing.T) {
	t.Parallel()

	for name, updated := range map[string]int64{"pending or failed": 1, "settled meanwhile": 0} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db, mock := newMockDB(t)
			defer mock.Close()

			id := uuid.New()
			mock.ExpectExec("^"+regexp.QuoteMeta("UPDATE parking_sessions SET status = $1 WHERE id = $2 AND status IN ($3,$4)")+"$").
				WithArgs("failed", id.String(), "pending", "failed").
				WillReturnResult(pgxmock.NewResult("UPDATE", updated))

			if err := NewPaymentRepository(db).ChangeUnsettledStatus(t.Context(), id, entity.PaymentStatusFailed); err != nil {
				t.Fatalf("ChangeUnsettledStatus: %v", err)
			}
		})
	}

	t.Run("database error", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		defer mock.Close()

		mock.ExpectExec("UPDATE parking_sessions").WithArgs(anyArgs(4)...).WillReturnError(pgx.ErrTxClosed)

		err := NewPaymentRepository(db).ChangeUnsettledStatus(t.Context(), uuid.New(), entity.PaymentStatusPaid)
		if !errors.Is(err, pgx.ErrTxClosed) {
			t.Fatalf("expected the database error, got %v", err)
		}
	})
}
