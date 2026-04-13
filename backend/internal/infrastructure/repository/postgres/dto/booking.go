package dto

import (
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type BookingFilter struct {
	Status    *entity.BookingStatus
	StartTime *time.Time
	EndTime   *time.Time
	UserID    *entity.UserID
	ParkingID *entity.ParkingID
}

func NewBookingFilter(status *entity.BookingStatus,
	startTime, endTime *time.Time,
	userID *entity.UserID, parkingID *entity.ParkingID) (*BookingFilter, error) {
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
	ID         uuid.UUID
	ParkingID  uuid.UUID
	UserID     uuid.UUID
	Status     string
	StartTime  time.Time
	EndTime    time.Time
	TotalPrice float64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func FromBookingEntity(b *aggregate.Booking) *BookingDTO {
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

func (dto *BookingDTO) ToEntity() (*aggregate.Booking, error) {
	bookingID := entity.BookingID(dto.ID)

	parkingID := entity.ParkingID(dto.ParkingID)

	userID := entity.UserID(dto.UserID)

	status := entity.BookingStatus(dto.Status)

	return &aggregate.Booking{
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
