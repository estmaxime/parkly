package aggregate_test

import (
	"testing"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewParkingPhoto(t *testing.T) {
	t.Parallel()

	parkingID := entity.NewParkingID()

	validPhoto := func(t *testing.T) *entity.Photo {
		t.Helper()
		p, err := entity.NewPhoto("image/jpeg", "photos/test.jpg")
		require.NoError(t, err)
		return p
	}

	tests := []struct {
		name      string
		photo     func(*testing.T) *entity.Photo
		sortOrder int
		isCover   bool
		wantErr   error
	}{
		{
			name:      "success cover photo",
			photo:     validPhoto,
			sortOrder: 0,
			isCover:   true,
		},
		{
			name:      "success non-cover photo",
			photo:     validPhoto,
			sortOrder: 3,
			isCover:   false,
		},
		{
			name:      "nil photo returns error",
			photo:     func(_ *testing.T) *entity.Photo { return nil },
			sortOrder: 0,
			wantErr:   errs.ErrInvalidImage,
		},
		{
			name:      "negative sort order returns error",
			photo:     validPhoto,
			sortOrder: -1,
			wantErr:   errs.ErrInvalidSortOrder,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			photo := tt.photo(t)
			pp, err := aggregate.NewParkingPhoto(parkingID, photo, tt.isCover, tt.sortOrder)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, pp)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, pp)
			assert.Equal(t, parkingID, pp.ParkingID)
			assert.Equal(t, tt.isCover, pp.IsCover)
			assert.Equal(t, tt.sortOrder, pp.SortOrder)
			assert.NotEmpty(t, pp.ID)
		})
	}
}
