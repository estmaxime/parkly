package entity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

func TestAccessRules_NewAccessRulesValidation(t *testing.T) {
	t.Parallel()

	entryCode := "1234"
	minutes := 15
	removalTime := time.Date(2026, 1, 1, 22, 30, 0, 0, time.UTC)
	testCases := []struct {
		name                      string
		noOvernightParking        bool
		overnightRemovalTime      *time.Time
		requiresCallBeforeArrival bool
		callBeforeArrivalMinutes  *int
		requiresEntryCode         bool
		entryCode                 *string
		wantErr                   error
	}{
		{
			name:                      "valid",
			noOvernightParking:        true,
			overnightRemovalTime:      &removalTime,
			requiresCallBeforeArrival: true,
			callBeforeArrivalMinutes:  &minutes,
			requiresEntryCode:         true,
			entryCode:                 &entryCode,
		},
		{name: "missing overnight time", noOvernightParking: true, wantErr: errs.ErrOvernightRemovalTimeRequired},
		{name: "missing call minutes", requiresCallBeforeArrival: true, wantErr: errs.ErrCallBeforeArrivalMinutesRequired},
		{name: "missing entry code", requiresEntryCode: true, wantErr: errs.ErrEntryCodeRequired},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			rules, err := entity.NewAccessRules(
				testCase.noOvernightParking,
				testCase.requiresCallBeforeArrival,
				testCase.requiresEntryCode,
				nil,
				testCase.callBeforeArrivalMinutes,
				testCase.entryCode,
				testCase.overnightRemovalTime,
			)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}

			if testCase.wantErr == nil && rules.EntryCode == nil {
				t.Fatalf("expected entry code")
			}
		})
	}
}

func TestAccessRules_UpdateAndClear(t *testing.T) {
	t.Parallel()

	rules := &entity.AccessRules{}
	removalTime := time.Date(2026, 1, 1, 22, 30, 0, 0, time.UTC)

	rules.UpdateEntryInstructions("use side gate")
	rules.UpdateOvernightRemovalTime(removalTime)
	rules.UpdateCallBeforeArrivalMinutes(10)
	rules.UpdateEntryCode("1234")

	if rules.EntryInstructions == nil || rules.OvernightRemovalTime == nil || rules.CallBeforeArrivalMinutes == nil || rules.EntryCode == nil {
		t.Fatalf("expected all update fields to be set: %+v", rules)
	}

	if !rules.RequiresCallBeforeArrival || !rules.RequiresEntryCode || rules.NoOvernightParking {
		t.Fatalf("unexpected rule flags after update: %+v", rules)
	}

	rules.ClearOvernightParking()
	rules.ClearCallBeforeArrivalRequirement()
	rules.ClearEntryCodeRequirement()

	if rules.OvernightRemovalTime != nil || rules.CallBeforeArrivalMinutes != nil || rules.EntryCode != nil {
		t.Fatalf("expected clear helpers to unset optional values: %+v", rules)
	}
}
