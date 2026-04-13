package errs

import "errors"

// user errors
var (
	ErrInvalidUserRole   = errors.New("invalid user role")
	ErrEmptyFirstName    = errors.New("first name cannot be empty")
	ErrEmptyLastName     = errors.New("last name cannot be empty")
	ErrEmptyEmail        = errors.New("email cannot be empty")
	ErrEmptyPasswordHash = errors.New("password cannot be empty")
)

// review errors
var (
	ErrInvalidRating = errors.New("invalid rating: must be between 1 and 5")
)

// parking errors
var (
	ErrInvalidLatitude                    = errors.New("invalid latitude: must be between -90 and 90")
	ErrInvalidLongitude                   = errors.New("invalid longitude: must be between -180 and 180")
	ErrInvalidParkingTitle                = errors.New("invalid parking title")
	ErrInvalidParkingSpotType             = errors.New("invalid parking spot type")
	ErrInvalidParkingMaxVehicleSize       = errors.New("invalid parking max vehicle size")
	ErrEntryCodeRequired                  = errors.New("entry code is required for this parking listing when requires_entry_code is true")
	ErrCallBeforeArrivalMinutesRequired   = errors.New("call before arrival minutes is required when requires_call_before_arrival is true")
	ErrOvernightRemovalTimeRequired       = errors.New("overnight removal time is required when no_overnight_parking is true")
	ErrEmptyAddress                       = errors.New("address cannot be empty")
	ErrInvalidMinimumBookingDurationHours = errors.New("invalid minimum booking duration hours: must be at least 1")
	ErrInvalidParkingPricing              = errors.New("invalid parking pricing")
)

// photo errors
var (
	ErrInvalidImage           = errors.New("invalid image data: image cannot be empty")
	ErrInvalidSortOrder       = errors.New("invalid sort order")
	ErrUnsupportedContentType = errors.New("unsupported content type of image")
	ErrInvalidPublicURL       = errors.New("invalid public URL: must be a valid URL")
	ErrInvalidContentType     = errors.New("invalid content type: must be a valid MIME type")
	ErrInvalidStorageKey      = errors.New("invalid storage key")
)

// booking errors
var (
	ErrInvalidBookingTime   = errors.New("invalid booking time")
	ErrInvalidBookingPrice  = errors.New("invalid booking price")
	ErrInvalidBookingStatus = errors.New("invalid booking status")
)

// message errors
var (
	ErrEmptyMessageContent   = errors.New("message content cannot be empty")
	ErrMessageContentTooLong = errors.New("message content exceeds maximum length of 4000 characters")
)

// general errors
