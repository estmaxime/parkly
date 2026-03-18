package entities

type ParkingPerks struct {
	EasyAccess      bool
	Safe            bool
	AccurateListing bool
	GreatHost       bool
	Clean           bool
}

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
