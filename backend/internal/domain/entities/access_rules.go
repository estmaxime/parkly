package entities

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"time"
)

type AccessRuleOpt func(*AccessRules) error

func WithEntryInstructions(instructions string) AccessRuleOpt {
	return func(ar *AccessRules) error {
		ar.EntryInstructions = &instructions
		return nil
	}
}

func WithOvernightRemovalTime(removalTime time.Time) AccessRuleOpt {
	return func(ar *AccessRules) error {
		ar.OvernightRemovalTime = &removalTime
		return nil
	}
}

func WithCallBeforeArrivalMinutes(minutes int) AccessRuleOpt {
	return func(ar *AccessRules) error {
		ar.CallBeforeArrivalMinutes = &minutes
		return nil
	}
}

func WithEntryCode(code string) AccessRuleOpt {
	return func(ar *AccessRules) error {
		ar.EntryCode = &code
		return nil
	}
}

type AccessRules struct {
	EntryInstructions         *string
	NoOvernightParking        bool
	OvernightRemovalTime      *time.Time
	RequiresCallBeforeArrival bool
	CallBeforeArrivalMinutes  *int
	RequiresEntryCode         bool
	EntryCode                 *string
}

func NewAccessRules(
	noOvernightParking bool,
	requiresCallBeforeArrival bool,
	requiresEntryCode bool,
	opts ...AccessRuleOpt,
) (*AccessRules, error) {
	const op = "entities.NewAccessRules"
	rules := &AccessRules{
		NoOvernightParking:        noOvernightParking,
		RequiresCallBeforeArrival: requiresCallBeforeArrival,
		RequiresEntryCode:         requiresEntryCode,
	}

	for _, opt := range opts {
		if err := opt(rules); err != nil {
			return nil, err
		}
	}

	if err := rules.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return rules, nil
}

func (r *AccessRules) UpdateEntryInstructions(instructions string) {
	r.EntryInstructions = &instructions
}

func (r *AccessRules) UpdateOvernightRemovalTime(removalTime time.Time) {
	r.NoOvernightParking = false
	r.OvernightRemovalTime = &removalTime
}

func (r *AccessRules) UpdateCallBeforeArrivalMinutes(minutes int) {
	r.RequiresCallBeforeArrival = true
	r.CallBeforeArrivalMinutes = &minutes
}

func (r *AccessRules) UpdateEntryCode(code string) {
	r.RequiresEntryCode = true
	r.EntryCode = &code
}

func (r *AccessRules) ClearOvernightParking() {
	r.NoOvernightParking = false
	r.OvernightRemovalTime = nil
}

func (r *AccessRules) ClearCallBeforeArrivalRequirement() {
	r.RequiresCallBeforeArrival = false
	r.CallBeforeArrivalMinutes = nil
}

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
