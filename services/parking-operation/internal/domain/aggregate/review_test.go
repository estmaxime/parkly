package aggregate_test

import (
	"errors"
	"testing"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

func TestReview_NewReview(t *testing.T) {
	t.Parallel()
	description := "great"
	perks := *entity.NewParkingPerks(true, true, true, false, true)
	testCases := []struct {
		name    string
		rating  int
		wantErr error
	}{
		{name: "valid", rating: 5},
		{name: "too low", rating: 0, wantErr: errs.ErrInvalidRating},
		{name: "too high", rating: 6, wantErr: errs.ErrInvalidRating},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			review, err := aggregate.NewReview(entity.NewParkingID(), entity.NewUserID(), &description, testCase.rating, perks)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if testCase.wantErr == nil && (review.Description == nil || *review.Description != description) {
				t.Fatalf("expected review description")
			}
		})
	}
}
