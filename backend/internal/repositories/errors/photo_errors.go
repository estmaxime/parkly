package errors

import (
	"fmt"

	"github.com/google/uuid"
)

type ParkingPhotoNotFoundError struct {
	ID uuid.UUID
}

func (e *ParkingPhotoNotFoundError) Error() string {
	return fmt.Sprintf("parking photo %s not found", e.ID)
}

func NewParkingPhotoNotFoundError(id uuid.UUID) *ParkingPhotoNotFoundError {
	return &ParkingPhotoNotFoundError{ID: id}
}
