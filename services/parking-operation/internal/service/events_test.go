package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	repomocks "github.com/estmaxime/parkly/services/parking-operation/mocks/repository"
)

// txKey marks the context fakeTx gives, so inTx can tell it.
type txKey struct{}

// fakeTx runs a "transaction" without a database.
type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(context.WithValue(ctx, txKey{}, true))
}

// inTx matches the context of a call inside a transaction.
func inTx() gomock.Matcher {
	return gomock.Cond(func(ctx context.Context) bool { return ctx.Value(txKey{}) != nil })
}

// expectListingChanged expects the listing, read back inside the transaction, to be published
// with cover as its cover photo.
func expectListingChanged(
	t *testing.T, events *repomocks.MockEventPublisher, listing *aggregate.Parking, cover *uuid.UUID,
) {
	t.Helper()

	events.EXPECT().ListingChanged(inTx(), listing, gomock.Any()).
		DoAndReturn(func(_ context.Context, _ *aggregate.Parking, got *uuid.UUID) error {
			if (got == nil) != (cover == nil) || (got != nil && *got != *cover) {
				t.Errorf("published cover %v, want %v", got, cover)
			}

			return nil
		})
}

func withListing(p *aggregate.Parking) *dto.Parking {
	return &dto.Parking{Parking: p, Stats: nil, PhotoIDs: nil}
}
