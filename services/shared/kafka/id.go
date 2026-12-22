package kafka

import (
	"fmt"

	"github.com/google/uuid"
)

// ParseID parses the id in an event's field. An event with a bad one can never be
// handled, so the error is Permanent.
func ParseID(field, value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, Permanent(fmt.Errorf("%s: %w", field, err))
	}

	return id, nil
}
