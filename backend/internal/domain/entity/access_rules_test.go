package entity_test

import (
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
func timePtr(t time.Time) *time.Time { return &t }

func TestNewAccessRules(t *testing.T) {
	t.Parallel()

	removalTime := time.Now()
	callMinutes := 15
	code := "ABC123"

	tests := []struct {
		name                      string
		noOvernightParking        bool
		requiresCallBeforeArrival bool
		requiresEntryCode         bool
		entryInstructions         *string
		callBeforeArrivalMinutes  *int
		entryCode                 *string
		overnightRemovalTime      *time.Time
		wantErr                   error
	}{
		{
			name: "no constraints",
		},
		{
			name:               "no overnight with removal time",
			noOvernightParking: true,
			overnightRemovalTime: timePtr(removalTime),
		},
		{
			name:                      "call before arrival with minutes",
			requiresCallBeforeArrival: true,
			callBeforeArrivalMinutes:  &callMinutes,
		},
		{
			name:              "entry code required with code",
			requiresEntryCode: true,
			entryCode:         &code,
		},
		{
			name:               "no overnight without removal time",
			noOvernightParking: true,
			wantErr:            errs.ErrOvernightRemovalTimeRequired,
		},
		{
			name:                      "call before arrival without minutes",
			requiresCallBeforeArrival: true,
			wantErr:                   errs.ErrCallBeforeArrivalMinutesRequired,
		},
		{
			name:              "entry code required without code",
			requiresEntryCode: true,
			wantErr:           errs.ErrEntryCodeRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rules, err := entity.NewAccessRules(
				tt.noOvernightParking,
				tt.requiresCallBeforeArrival,
				tt.requiresEntryCode,
				tt.entryInstructions,
				tt.callBeforeArrivalMinutes,
				tt.entryCode,
				tt.overnightRemovalTime,
			)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, rules)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, rules)
		})
	}
}

func TestAccessRules_UpdateMethods(t *testing.T) {
	t.Parallel()

	t.Run("UpdateEntryInstructions", func(t *testing.T) {
		t.Parallel()
		rules, _ := entity.NewAccessRules(false, false, false, nil, nil, nil, nil)
		rules.UpdateEntryInstructions("Ring the bell")
		assert.Equal(t, strPtr("Ring the bell"), rules.EntryInstructions)
	})

	t.Run("UpdateEntryCode sets required flag", func(t *testing.T) {
		t.Parallel()
		rules, _ := entity.NewAccessRules(false, false, false, nil, nil, nil, nil)
		rules.UpdateEntryCode("GATE42")
		assert.True(t, rules.RequiresEntryCode)
		assert.Equal(t, strPtr("GATE42"), rules.EntryCode)
	})

	t.Run("UpdateCallBeforeArrivalMinutes sets required flag", func(t *testing.T) {
		t.Parallel()
		rules, _ := entity.NewAccessRules(false, false, false, nil, nil, nil, nil)
		rules.UpdateCallBeforeArrivalMinutes(30)
		assert.True(t, rules.RequiresCallBeforeArrival)
		assert.Equal(t, intPtr(30), rules.CallBeforeArrivalMinutes)
	})

	t.Run("ClearEntryCodeRequirement", func(t *testing.T) {
		t.Parallel()
		code := "XYZ"
		rules, _ := entity.NewAccessRules(false, false, true, nil, nil, &code, nil)
		rules.ClearEntryCodeRequirement()
		assert.False(t, rules.RequiresEntryCode)
		assert.Nil(t, rules.EntryCode)
	})

	t.Run("ClearCallBeforeArrivalRequirement", func(t *testing.T) {
		t.Parallel()
		mins := 10
		rules, _ := entity.NewAccessRules(false, true, false, nil, &mins, nil, nil)
		rules.ClearCallBeforeArrivalRequirement()
		assert.False(t, rules.RequiresCallBeforeArrival)
		assert.Nil(t, rules.CallBeforeArrivalMinutes)
	})

	t.Run("ClearOvernightParking", func(t *testing.T) {
		t.Parallel()
		rt := time.Now()
		rules, _ := entity.NewAccessRules(true, false, false, nil, nil, nil, &rt)
		rules.ClearOvernightParking()
		assert.False(t, rules.NoOvernightParking)
		assert.Nil(t, rules.OvernightRemovalTime)
	})
}
