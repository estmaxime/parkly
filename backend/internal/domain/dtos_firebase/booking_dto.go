package dtos_firebase

import (
	"time"

	"parkly-backend/internal/domain/entities"

	"github.com/google/uuid"
)

type BookingDTO struct {
	ID                  string    `firestore:"id"`
	ParkingID           string    `firestore:"parking_id"`
	UserID              string    `firestore:"user_id"`
	Status              string    `firestore:"status"`
	StartTime           time.Time `firestore:"start_time"`
	EndTime             time.Time `firestore:"end_time"`
	GateCode            *string   `firestore:"gate_code"`
	ParkingInstructions *string   `firestore:"parking_instructions"`
	TotalPrice          float64   `firestore:"total_price"`
	CreatedAt           time.Time `firestore:"created_at"`
	UpdatedAt           time.Time `firestore:"updated_at"`
}

func BookingDTOFromEntity(b *entities.Booking) *BookingDTO {
	return &BookingDTO{
		ID:                  b.ID.String(),
		ParkingID:           b.ParkingID.String(),
		UserID:              b.UserID.String(),
		Status:              string(b.Status),
		StartTime:           b.StartTime,
		EndTime:             b.EndTime,
		GateCode:            nullStringToPtr(b.GateCode),
		ParkingInstructions: nullStringToPtr(b.ParkingInstructions),
		TotalPrice:          b.TotalPrice,
		CreatedAt:           b.CreatedAt,
		UpdatedAt:           b.UpdatedAt,
	}
}

func (d *BookingDTO) ToEntity() (*entities.Booking, error) {
	id, err := uuid.Parse(d.ID)
	if err != nil {
		return nil, err
	}
	parkingID, err := uuid.Parse(d.ParkingID)
	if err != nil {
		return nil, err
	}
	userID, err := uuid.Parse(d.UserID)
	if err != nil {
		return nil, err
	}
	return &entities.Booking{
		ID:                  id,
		ParkingID:           parkingID,
		UserID:              userID,
		Status:              entities.BookingStatus(d.Status),
		StartTime:           d.StartTime,
		EndTime:             d.EndTime,
		GateCode:            ptrToNullString(d.GateCode),
		ParkingInstructions: ptrToNullString(d.ParkingInstructions),
		TotalPrice:          d.TotalPrice,
		CreatedAt:           d.CreatedAt,
		UpdatedAt:           d.UpdatedAt,
	}, nil
}
