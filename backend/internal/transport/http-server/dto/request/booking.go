package request

type CreateBooking struct {
	ParkingID  string  `json:"parking_id"  validate:"required,uuid4"`
	UserID     string  `json:"user_id"     validate:"required,uuid4"`
	StartTime  string  `json:"start_time"  validate:"required"`
	EndTime    string  `json:"end_time"    validate:"required"`
	TotalPrice float64 `json:"total_price" validate:"required,gte=0"`
}

type ChangeBookingStatus struct {
	Status string `json:"status" validate:"required,oneof=pending active completed cancelled"`
}

type GetBookingsByUser struct {
	Limit  uint64 `json:"limit" query:"limit"`
	Offset uint64 `json:"offset" query:"offset"`
}

type GetBookingsByParking struct {
	Limit  uint64 `json:"limit" query:"limit"`
	Offset uint64 `json:"offset" query:"offset"`
}

type GetAllBookings struct {
	Limit  uint64 `json:"limit" query:"limit"`
	Offset uint64 `json:"offset" query:"offset"`
}
