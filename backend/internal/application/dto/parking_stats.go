package dto

type ParkingStats struct {
	RatingAvg     float64
	RatingCount   int
	TotalBookings int
}

func NewParkingStats(ratingAvg float64, ratingCount int, totalBookings int) *ParkingStats {
	return &ParkingStats{
		RatingAvg:     ratingAvg,
		RatingCount:   ratingCount,
		TotalBookings: totalBookings,
	}
}
