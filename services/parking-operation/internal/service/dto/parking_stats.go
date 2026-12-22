package dto

// ParkingStats is what a listing's reviews and bookings add up to.
type ParkingStats struct {
	// RatingAvg is nil while the listing has no reviews.
	RatingAvg     *float64
	RatingCount   int
	TotalBookings int
}
