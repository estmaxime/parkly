package dto

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestParkingPhotoToEntityPreservesParkingPhotoID(t *testing.T) {
	t.Parallel()

	parkingPhotoID := uuid.New()
	parkingID := uuid.New()
	photoID := uuid.New()

	dto := &ParkingPhoto{
		ID:        parkingPhotoID,
		ParkingID: parkingID,
		Photo: Photo{
			ID:          photoID,
			StorageKey:  "parkings/test/photo.png",
			ContentType: "image/png",
			CreatedAt:   time.Now().UTC(),
		},
		IsCover:   true,
		SortOrder: 1,
	}

	entity, err := dto.ToEntity()
	require.NoError(t, err)
	require.Equal(t, parkingPhotoID, entity.ID)
	require.Equal(t, photoID, entity.Photo.ID)
}
