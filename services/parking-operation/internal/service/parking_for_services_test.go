package service_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	repoerrs "github.com/estmaxime/parkly/services/parking-operation/internal/repository/errs"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
)

// booking-payment calls this, so it must get the entry code without
// booking-payment being asked back: the mock has no expectation for that.
func TestGetListingForService(t *testing.T) {
	t.Parallel()

	svc, d := newParkingService(t)
	stored := storedParking(uuid.New())
	d.cache.EXPECT().GetParkingByID(gomock.Any(), stored.ID.UUID()).Return(&dto.Parking{Parking: stored, Stats: nil, PhotoIDs: nil}, nil)

	got, err := svc.GetListingForService(t.Context(), stored.ID.UUID())
	if err != nil || got.Rules.EntryCode == nil {
		t.Fatalf("got %+v, %v; want the listing with its entry code", got, err)
	}

	unknown := uuid.New()
	d.cache.EXPECT().GetParkingByID(gomock.Any(), unknown).Return(nil, errCacheMiss)
	d.repo.EXPECT().GetParkingByID(gomock.Any(), unknown).Return(nil, repoerrs.ErrParkingNotFound)

	if _, err := svc.GetListingForService(t.Context(), unknown); !errors.Is(err, errs.ErrorParkingNotFound) {
		t.Errorf("unknown listing: got %v", err)
	}
}
