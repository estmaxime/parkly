package request

type CreatePayment struct {
	BookingID string `json:"booking_id" validate:"required,uuid"`
	// Currency may be left out; any other value than the server's currency (EUR) is rejected.
	Currency string `json:"currency" validate:"omitempty,len=3"`
	// AmountCents and ParkingID are still accepted so older app versions keep working, but they
	// are ignored: the amount and the parking come from the booking.
	AmountCents int64  `json:"amount_cents"`
	ParkingID   string `json:"parking_id"`
}

type GetPayment struct {
	ID string `param:"id" validate:"required,uuid"`
}
