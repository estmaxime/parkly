package request

type CreateBooking struct {
	ParkingID  string  `json:"parking_id"  validate:"required,uuid4"`
	UserID     string  `json:"user_id"     validate:"required,uuid4"`
	StartTime  string  `json:"start_time"  validate:"required,datetime=2006-01-02 15:04:05"`
	EndTime    string  `json:"end_time"    validate:"required,datetime=2006-01-02 15:04:05"`
	TotalPrice float64 `json:"total_price" validate:"required,gte=0"`
}

type GetBooking struct {
	ID string `param:"id" validate:"required,uuid"`
}

type GetBookingsByUser struct {
	UserID string `param:"user_id" validate:"required,uuid"`
	Limit  uint64 `query:"limit"   validate:"omitempty,gte=1"`
	Offset uint64 `query:"offset"  validate:"omitempty,gte=0"`
}

type GetBookingsByParking struct {
	ParkingID string `param:"parking_id" validate:"required,uuid"`
	Limit     uint64 `query:"limit"      validate:"omitempty,gte=1"`
	Offset    uint64 `query:"offset"     validate:"omitempty,gte=0"`
}

type GetAllBookings struct {
	Limit  uint64 `query:"limit"  validate:"omitempty,gte=1"`
	Offset uint64 `query:"offset" validate:"omitempty,gte=0"`
}

type DeleteBooking struct {
	ID string `param:"id" validate:"required,uuid"`
}

type CancelBooking struct {
	ID string `param:"id" validate:"required,uuid"`
}

type ChangeBookingStatus struct {
	ID     string `param:"id"    validate:"required,uuid"`
	Status string `json:"status" validate:"required,oneof=pending active completed cancelled"`
}
