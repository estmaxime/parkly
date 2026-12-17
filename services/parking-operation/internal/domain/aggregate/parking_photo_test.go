package aggregate_test

import (
	"errors"
	"testing"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

func TestParkingPhoto_NewParkingPhoto(t *testing.T) {
	t.Parallel()
	photo := &entity.Photo{ContentType: "image/jpeg", StorageKey: "parkings/photo.jpg"}
	testCases := []struct {
		name      string
		photo     *entity.Photo
		sortOrder int
		wantErr   error
	}{
		{name: "valid", photo: photo, sortOrder: 1},
		{name: "nil photo", sortOrder: 1, wantErr: errs.ErrInvalidImage},
		{name: "negative sort", photo: photo, sortOrder: -1, wantErr: errs.ErrInvalidSortOrder},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			parkingPhoto, err := aggregate.NewParkingPhoto(entity.NewParkingID(), testCase.photo, true, testCase.sortOrder)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if testCase.wantErr == nil && !parkingPhoto.IsCover {
				t.Fatalf("expected cover photo")
			}
		})
	}
}
