package entity

// ParkingPerks are the tags a review gives a listing.
type ParkingPerks struct {
	EasyAccess      bool
	Safe            bool
	AccurateListing bool
	GreatHost       bool
	Clean           bool
}

// NewParkingPerks returns the tags.
func NewParkingPerks(
	easyAccess bool,
	safe bool,
	accurateListing bool,
	greatHost bool,
	clean bool,
) *ParkingPerks {
	return &ParkingPerks{
		EasyAccess:      easyAccess,
		Safe:            safe,
		AccurateListing: accurateListing,
		GreatHost:       greatHost,
		Clean:           clean,
	}
}
