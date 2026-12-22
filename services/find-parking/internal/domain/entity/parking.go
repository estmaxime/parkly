// Package entity holds the value objects a search result is made of. The
// listing itself (its aggregate and every rule about it) stays in
// parking-operation: find-parking only reads its own copy of the fields search
// shows, filters and sorts on, which parking-operation validated before
// publishing them.
package entity

// Location is where a listing is.
type Location struct {
	Address   string
	Latitude  float64
	Longitude float64
}

// ParkingRate is a listing's pricing. At least one of HourlyRate and
// DailyRate is set.
type ParkingRate struct {
	HourlyRate                  *float64
	DailyRate                   *float64
	MinimumBookingDurationHours int
}

// ParkingPerks are a listing's review tags, from the review aggregate
// parking-operation publishes. All false while there are no reviews.
type ParkingPerks struct {
	EasyAccess      bool
	Safe            bool
	AccurateListing bool
	GreatHost       bool
	Clean           bool
}
