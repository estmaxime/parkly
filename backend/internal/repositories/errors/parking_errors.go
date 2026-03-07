package errors

import (
	"fmt"

	"github.com/google/uuid"
)

type ParkingNotFoundError struct {
	ID uuid.UUID
}

func (e *ParkingNotFoundError) Error() string {
	return fmt.Sprintf("parking %s not found", e.ID)
}

func NewParkingNotFoundError(id uuid.UUID) *ParkingNotFoundError {
	return &ParkingNotFoundError{ID: id}
}
