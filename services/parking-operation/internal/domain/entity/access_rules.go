package entity

import (
	"fmt"
	"time"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

// AccessRules says how drivers get in and when they must leave.
type AccessRules struct {
	EntryInstructions         *string
	NoOvernightParking        bool
	OvernightRemovalTime      *time.Time
	RequiresCallBeforeArrival bool
	CallBeforeArrivalMinutes  *int
	RequiresEntryCode         bool
	EntryCode                 *string
}

// NewAccessRules returns rules whose requirements come with the values they need.
func NewAccessRules(
	noOvernightParking bool,
	requiresCallBeforeArrival bool,
	requiresEntryCode bool,
	entryInstructions *string,
	callBeforeArrivalMinutes *int,
	entryCode *string,
	overnightRemovalTime *time.Time,
) (*AccessRules, error) {
	const op = "entities.NewAccessRules"

	rules := &AccessRules{
		NoOvernightParking:        noOvernightParking,
		RequiresCallBeforeArrival: requiresCallBeforeArrival,
		RequiresEntryCode:         requiresEntryCode,
		EntryInstructions:         entryInstructions,
		CallBeforeArrivalMinutes:  callBeforeArrivalMinutes,
		EntryCode:                 entryCode,
		OvernightRemovalTime:      overnightRemovalTime,
	}

	if err := rules.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return rules, nil
}

// UpdateEntryInstructions sets the entry instructions.
func (r *AccessRules) UpdateEntryInstructions(instructions string) {
	r.EntryInstructions = &instructions
}

// UpdateOvernightRemovalTime forbids overnight parking and sets the removal time.
func (r *AccessRules) UpdateOvernightRemovalTime(removalTime time.Time) {
	r.NoOvernightParking = false
	r.OvernightRemovalTime = &removalTime
}

// UpdateCallBeforeArrivalMinutes requires a call that many minutes before arrival.
func (r *AccessRules) UpdateCallBeforeArrivalMinutes(minutes int) {
	r.RequiresCallBeforeArrival = true
	r.CallBeforeArrivalMinutes = &minutes
}

// UpdateEntryCode requires the entry code and sets it.
func (r *AccessRules) UpdateEntryCode(code string) {
	r.RequiresEntryCode = true
	r.EntryCode = &code
}

// ClearOvernightParking allows overnight parking again.
func (r *AccessRules) ClearOvernightParking() {
	r.NoOvernightParking = false
	r.OvernightRemovalTime = nil
}

// ClearCallBeforeArrivalRequirement drops the call before arrival.
func (r *AccessRules) ClearCallBeforeArrivalRequirement() {
	r.RequiresCallBeforeArrival = false
	r.CallBeforeArrivalMinutes = nil
}

// ClearEntryCodeRequirement drops the entry code.
func (r *AccessRules) ClearEntryCodeRequirement() {
	r.RequiresEntryCode = false
	r.EntryCode = nil
}

func (r *AccessRules) validate() error {
	if r.NoOvernightParking && r.OvernightRemovalTime == nil {
		return errs.ErrOvernightRemovalTimeRequired
	}

	if r.RequiresCallBeforeArrival && r.CallBeforeArrivalMinutes == nil {
		return errs.ErrCallBeforeArrivalMinutesRequired
	}

	if r.RequiresEntryCode && r.EntryCode == nil {
		return errs.ErrEntryCodeRequired
	}

	return nil
}
