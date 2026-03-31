package dto

type ParkingStats struct {
	ParkingID     string
	RatingAvg     float64
	RatingCount   int
	TotalBookings int
}

func NewParkingStats(parkingID string, ratingAvg float64, ratingCount int, totalBookings int) *ParkingStats {
	return &ParkingStats{
		ParkingID:     parkingID,
		RatingAvg:     ratingAvg,
		RatingCount:   ratingCount,
		TotalBookings: totalBookings,
	}
}
