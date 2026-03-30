package dto

import (
	"database/sql"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
)

type BookingFilter struct {
	Status    *entities.BookingStatus `json:"omitempty,status"`
	StartTime *time.Time              `json:"omitempty,start_time"`
	EndTime   *time.Time              `json:"omitempty,end_time"`
	UserID    *entities.UserID        `json:"omitempty,user_id"`
	ParkingID *entities.ParkingID     `json:"omitempty,parking_id"`
}

func NewBookingFilter(status *entities.BookingStatus,
	startTime, endTime *time.Time,
	userID *entities.UserID, parkingID *entities.ParkingID) (*BookingFilter, error) {
	filter := &BookingFilter{
		Status:    status,
		StartTime: startTime,
		EndTime:   endTime,
		UserID:    userID,
		ParkingID: parkingID,
	}

	return filter, nil
}

func FromApplicationFilter(f *dto.BookingFilter) *BookingFilter {
	return &BookingFilter{
		Status:    f.Status,
		StartTime: f.StartTime,
		EndTime:   f.EndTime,
		UserID:    f.UserID,
		ParkingID: f.ParkingID,
	}
}

type BookingDTO struct {
	ID         uuid.UUID    `json:"id"`
	ParkingID  uuid.UUID    `json:"parking_id"`
	UserID     uuid.UUID    `json:"owner_id"`
	Status     string       `json:"status"`
	StartTime  time.Time    `json:"start_time"`
	EndTime    time.Time    `json:"end_time"`
	TotalPrice float64      `json:"total_price"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
	DeletedAt  sql.NullTime `json:"deleted_at"`
}

func FromBookingEntity(b *aggregates.Booking) *BookingDTO {
	return &BookingDTO{
		ID:         b.ID.UUID(),
		ParkingID:  b.ParkingID.UUID(),
		UserID:     b.UserID.UUID(),
		Status:     string(b.Status),
		StartTime:  b.StartTime,
		EndTime:    b.EndTime,
		TotalPrice: b.TotalPrice,
		CreatedAt:  b.CreatedAt,
		UpdatedAt:  b.UpdatedAt,
	}
}

func (dto *BookingDTO) ToEntity() (*aggregates.Booking, error) {
	bookingID := entities.BookingID(dto.ID)

	parkingID := entities.ParkingID(dto.ParkingID)

	userID := entities.UserID(dto.UserID)

	status := entities.BookingStatus(dto.Status)

	return &aggregates.Booking{
		ID:         bookingID,
		ParkingID:  parkingID,
		UserID:     userID,
		Status:     status,
		StartTime:  dto.StartTime,
		EndTime:    dto.EndTime,
		TotalPrice: dto.TotalPrice,
		CreatedAt:  dto.CreatedAt,
		UpdatedAt:  dto.UpdatedAt,
	}, nil
}
