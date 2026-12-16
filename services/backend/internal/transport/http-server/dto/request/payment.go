package request

type CreatePayment struct {
	AmountCents int64  `json:"amount_cents" validate:"required,gt=0"`
	BookingID   string `json:"booking_id"    validate:"omitempty,uuid"`
	Currency    string `json:"currency"     validate:"required,len=3"`
	ParkingID   string `json:"parking_id"   validate:"omitempty,uuid"`
}

type GetPayment struct {
	ID string `param:"id" validate:"required,uuid"`
}
