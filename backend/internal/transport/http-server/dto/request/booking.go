package request

type CreateBooking struct {
	ParkingID  string  `json:"parking_id"  validate:"required,uuid4"`
	UserID     string  `json:"user_id"     validate:"required,uuid4"`
	StartTime  string  `json:"start_time"  validate:"required,datetime=2006-01-02 15:04:05"`
	EndTime    string  `json:"end_time"    validate:"required,datetime=2006-01-02 15:04:05"`
	TotalPrice float64 `json:"total_price" validate:"required,gte=0"`
}

type ChangeBookingStatus struct {
	Status string `json:"status" validate:"required,oneof=pending active completed cancelled"`
}

type GetBookingsByUser struct {
	Limit  uint64 `json:"limit"`
	Offset uint64 `json:"offset"`
}

type GetBookingsByParking struct {
	Limit  uint64 `json:"limit"`
	Offset uint64 `json:"offset"`
}

type GetAllBookings struct {
	Limit  uint64 `json:"limit"`
	Offset uint64 `json:"offset"`
}
