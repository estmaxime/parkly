package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/shared/auth"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/parking-operation/internal/repository/errs"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/parking-operation/mocks/repository"
)

type reviewDeps struct {
	events      *repomocks.MockEventPublisher
	repo        *repomocks.MockReviewRepository
	cache       *repomocks.MockReviewCache
	invalidator *repomocks.MockParkingInvalidatorCache
	parkings    *repomocks.MockParkingReader
}

func newReviewService(t *testing.T) (*service.ReviewService, reviewDeps) {
	t.Helper()

	ctrl := gomock.NewController(t)
	d := reviewDeps{
		events:      repomocks.NewMockEventPublisher(ctrl),
		repo:        repomocks.NewMockReviewRepository(ctrl),
		cache:       repomocks.NewMockReviewCache(ctrl),
		invalidator: repomocks.NewMockParkingInvalidatorCache(ctrl),
		parkings:    repomocks.NewMockParkingReader(ctrl),
	}

	return service.NewReviewService(fakeTx{}, d.events, d.repo, d.cache, d.invalidator, d.parkings), d
}

// expectRating expects the listing's rating to be computed and published in the transaction.
func (d reviewDeps) expectRating(parkingID uuid.UUID) {
	rating := &dto.Rating{
		Average: 4.5, Count: 2, EasyAccess: false, Safe: true, AccurateListing: false, GreatHost: false, Clean: true,
	}
	d.repo.EXPECT().Rating(inTx(), parkingID).Return(rating, nil)
	d.events.EXPECT().ListingRatingChanged(inTx(), parkingID, rating).Return(nil)
}

func storedReview(authorID uuid.UUID) *aggregate.Review {
	return &aggregate.Review{
		ID: entity.ReviewID(uuid.New()), ParkingID: entity.ParkingID(uuid.New()), UserID: entity.UserID(authorID),
		Rating: 4, Description: nil, Perks: entity.ParkingPerks{Safe: true},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}

func TestCreateReview(t *testing.T) {
	t.Parallel()

	in := dto.CreateReviewInput{Rating: 5, Text: ptr("Great"), Perks: entity.ParkingPerks{Clean: true}}

	t.Run("stores the review and refreshes the listing's rating", func(t *testing.T) {
		t.Parallel()

		svc, d := newReviewService(t)
		userID, parkingID := uuid.New(), uuid.New()
		d.parkings.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(&dto.Parking{}, nil)
		d.repo.EXPECT().Create(inTx(), gomock.Any()).DoAndReturn(func(_ context.Context, r *aggregate.Review) error {
			if r.UserID.UUID() != userID || r.ParkingID.UUID() != parkingID || r.Rating != 5 || !r.Perks.Clean {
				t.Errorf("unexpected review %+v", r)
			}

			return nil
		})
		d.expectRating(parkingID)
		d.invalidator.EXPECT().InvalidateParking(gomock.Any(), parkingID).Return(nil)

		if _, err := svc.CreateReview(t.Context(), userID, parkingID, in); err != nil {
			t.Fatalf("CreateReview: %v", err)
		}
	})

	t.Run("missing listing is not found", func(t *testing.T) {
		t.Parallel()

		svc, d := newReviewService(t)
		d.parkings.EXPECT().GetParkingByID(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrParkingNotFound)

		_, err := svc.CreateReview(t.Context(), uuid.New(), uuid.New(), in)
		expectAppError(t, err, errs.ErrorParkingNotFound)
	})

	t.Run("second review is a conflict", func(t *testing.T) {
		t.Parallel()

		svc, d := newReviewService(t)
		d.parkings.EXPECT().GetParkingByID(gomock.Any(), gomock.Any()).Return(&dto.Parking{}, nil)
		d.repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(repoerrs.ErrReviewAlreadyExists)

		_, err := svc.CreateReview(t.Context(), uuid.New(), uuid.New(), in)
		expectAppError(t, err, errs.ErrorReviewAlreadyExists)
	})
}

func TestDeleteReview(t *testing.T) {
	t.Parallel()

	authorID := uuid.New()

	for name, tc := range map[string]struct {
		caller  service.Caller
		allowed bool
	}{
		"author":       {caller: service.Caller{UserID: authorID, Role: auth.RoleUser}, allowed: true},
		"admin":        {caller: service.Caller{UserID: uuid.New(), Role: auth.RoleAdmin}, allowed: true},
		"someone else": {caller: service.Caller{UserID: uuid.New(), Role: auth.RoleOwner}, allowed: false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			svc, d := newReviewService(t)
			r := storedReview(authorID)
			d.cache.EXPECT().GetReviewByID(gomock.Any(), r.ID.UUID()).Return(r, nil)

			if tc.allowed {
				d.repo.EXPECT().Delete(inTx(), r.ID.UUID()).Return(nil)
				d.expectRating(r.ParkingID.UUID())
				d.cache.EXPECT().DeleteReview(gomock.Any(), r.ID.UUID()).Return(nil)
				d.invalidator.EXPECT().InvalidateParking(gomock.Any(), r.ParkingID.UUID()).Return(nil)
			}

			err := svc.DeleteReview(t.Context(), tc.caller, r.ID.UUID())

			switch {
			case tc.allowed && err != nil:
				t.Fatalf("DeleteReview: %v", err)
			case !tc.allowed:
				expectAppError(t, err, errs.ErrorNotOwner)
			}
		})
	}
}

func TestListParkingReviews(t *testing.T) {
	t.Parallel()

	svc, d := newReviewService(t)
	parkingID := uuid.New()
	d.parkings.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(&dto.Parking{}, nil)
	d.repo.EXPECT().ListByParkingID(gomock.Any(), parkingID, uint64(5), uint64(10)).
		Return([]*aggregate.Review{storedReview(uuid.New())}, nil)

	got, err := svc.ListParkingReviews(t.Context(), parkingID, 5, 10)
	if err != nil || len(got) != 1 {
		t.Fatalf("ListParkingReviews: %v, %d", err, len(got))
	}
}

func TestGetReview_NotFound(t *testing.T) {
	t.Parallel()

	svc, d := newReviewService(t)
	d.cache.EXPECT().GetReviewByID(gomock.Any(), gomock.Any()).Return(nil, errCacheMiss)
	d.repo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrReviewNotFound)

	_, err := svc.GetReview(t.Context(), uuid.New())
	expectAppError(t, err, errs.ErrorReviewNotFound)
}
