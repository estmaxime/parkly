package aggregate_test

import (
	"testing"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewReview(t *testing.T) {
	t.Parallel()

	perks := entity.NewParkingPerks(true, false, true, false, true)

	tests := []struct {
		name    string
		rating  int
		wantErr error
	}{
		{name: "rating 1", rating: 1},
		{name: "rating 3", rating: 3},
		{name: "rating 5", rating: 5},
		{name: "rating 0", rating: 0, wantErr: errs.ErrInvalidRating},
		{name: "rating 6", rating: 6, wantErr: errs.ErrInvalidRating},
		{name: "rating negative", rating: -1, wantErr: errs.ErrInvalidRating},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			desc := "Great spot"
			r, err := aggregate.NewReview(
				entity.NewParkingID(),
				entity.NewUserID(),
				&desc,
				tt.rating,
				*perks,
			)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, r)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, r)
			assert.Equal(t, tt.rating, r.Rating)
			assert.NotEmpty(t, r.ID)
		})
	}
}

func TestNewReview_NilDescription(t *testing.T) {
	t.Parallel()
	perks := entity.NewParkingPerks(false, false, false, false, false)
	r, err := aggregate.NewReview(entity.NewParkingID(), entity.NewUserID(), nil, 4, *perks)
	require.NoError(t, err)
	assert.Nil(t, r.Description)
}
