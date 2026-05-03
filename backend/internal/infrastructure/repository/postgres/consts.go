package postgres

// Shared
const (
	idColumn        = "id"
	createdAtColumn = "created_at"
	updatedAtColumn = "updated_at"
	deletedAtColumn = "deleted_at"
	expiresAtColumn = "expires_at"
	userIDColumn    = "user_id"
)

// Review domain
const (
	reviewTable       = "reviews"
	ratingColumn      = "rating"
	descriptionColumn = "description"
	perksColumn       = "perks"
)

// Booking domain
const (
	bookingTable     = "bookings"
	parkingIDColumn  = "parking_id"
	startTimeColumn  = "start_time"
	endTimeColumn    = "end_time"
	statusColumn     = "status"
	totalPriceColumn = "total_price"
)

// User domain
const (
	userTable       = "users"
	firstNameColumn = "first_name"
	lastNameColumn  = "last_name"
	passwordColumn  = "password"
	emailColumn     = "email"
	photoIDColumn   = "photo_id"
	roleColumn      = "role"

	sessionTable    = "sessions"
	tokenHashColumn = "token_hash"
	deviceIDColumn  = "device_id"
	revokedColumn   = "revoked"
)

// OAuth
const (
	oauthTable           = "oauth_providers"
	providerColumn       = "provider"
	providerUserIDColumn = "provider_user_id"
)

// Push notifications
const (
	pushTokenTable      = "push_tokens"
	tokenColumn         = "token"
	platformColumn      = "platform"
	appVersionColumn    = "app_version"
	enabledColumn       = "enabled"
	lastSeenAtColumn    = "last_seen_at"
	lastSuccessAtColumn = "last_success_at"
	lastFailureAtColumn = "last_failure_at"
	failureCountColumn  = "failure_count"
)

// ParkingPhoto domain
const parkingPhotoTable = "parking_photos"

var parkingPhotoColumns = []string{"id", "parking_id", "photo_id", "is_cover", "sort_order"}

// Photo domain
const (
	photoTable        = "photos"
	storageKeyColumn  = "storage_key"
	contentTypeColumn = "content_type"
)

var photoColumns = []string{
	"id",
	"storage_key",
	"content_type",
	"created_at",
}

// Review domain
const (
	reviewTextColumn      = "review_text"
	easyAccessColumn      = "easy_access"
	safeColumn            = "safe"
	accurateListingColumn = "accurate_listing"
	greatHostColumn       = "great_host"
	cleanColumn           = "clean"
)

// Chat domain
const (
	conversationTable    = "conversations"
	user1IDColumn        = "user1_id"
	user2IDColumn        = "user2_id"
	deletedAtUser1Column = "deleted_at_user1"
	deletedAtUser2Column = "deleted_at_user2"
	messageTable         = "messages"
	senderIDColumn       = "sender_id"
	contentColumn        = "content"
	sentAtColumn         = "sent_at"
	isEditedColumn       = "is_edited"
	editedAtColumn       = "edited_at"
	conversationIDColumn = "conversation_id"
)

// Parking domain
const parkingTable = "parkings"

var parkingColumns = []string{
	"id",
	"owner_id",
	"title",
	"description",
	"address",
	"latitude",
	"longitude",
	"spot_type",
	"max_vehicle_size",
	"hourly_rate",
	"daily_rate",
	"minimum_booking_duration_hours",
	"entry_instructions",
	"no_overnight_parking",
	"overnight_removal_time",
	"requires_call_before_arrival",
	"call_before_arrival_minutes",
	"requires_entry_code",
	"entry_code",
	"created_at",
	"updated_at",
}

var exploreParkingColumns = []string{
	"id",
	"title",
	"address",
	"latitude",
	"longitude",
	"hourly_rate",
	"daily_rate",
	"minimum_booking_duration_hours",
}
