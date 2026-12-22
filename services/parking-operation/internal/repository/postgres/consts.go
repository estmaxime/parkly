// Package postgres holds the Postgres repositories of listings, their photos
// and their reviews.
package postgres

// Shared columns.
const (
	idColumn        = "id"
	parkingIDColumn = "parking_id"
	userIDColumn    = "user_id"
	createdAtColumn = "created_at"
	updatedAtColumn = "updated_at"
	deletedAtColumn = "deleted_at"
)

// Listings.
const (
	parkingTable  = "parkings"
	ownerIDColumn = "owner_id"
)

// Photos.
const (
	photoTable        = "photos"
	parkingPhotoTable = "parking_photos"
)

// Reviews.
const (
	reviewTable           = "reviews"
	ratingColumn          = "rating"
	reviewTextColumn      = "review_text"
	easyAccessColumn      = "easy_access"
	safeColumn            = "safe"
	accurateListingColumn = "accurate_listing"
	greatHostColumn       = "great_host"
	cleanColumn           = "clean"
)

// parkingColumns are the columns of parkings, in the order of dto.Parking.Values.
func parkingColumns() []string {
	return []string{
		"id", "owner_id", "title", "description", "address", "latitude", "longitude",
		"spot_type", "max_vehicle_size", "hourly_rate", "daily_rate", "minimum_booking_duration_hours",
		"entry_instructions", "no_overnight_parking", "overnight_removal_time",
		"requires_call_before_arrival", "call_before_arrival_minutes", "requires_entry_code", "entry_code",
		"created_at", "updated_at",
	}
}

// photoColumns are the columns of photos, in the order the repository inserts them.
func photoColumns() []string {
	return []string{"id", "storage_key", "content_type", "created_at"}
}

// parkingPhotoColumns are the columns of parking_photos, in the order the repository inserts them.
func parkingPhotoColumns() []string {
	return []string{"id", "parking_id", "photo_id", "is_cover", "sort_order"}
}

// reviewColumns are the columns of reviews, in the order of dto.Review.ScanDest.
func reviewColumns() []string {
	return []string{
		idColumn, parkingIDColumn, userIDColumn, ratingColumn, reviewTextColumn,
		easyAccessColumn, safeColumn, accurateListingColumn, greatHostColumn, cleanColumn,
		createdAtColumn, updatedAtColumn,
	}
}
