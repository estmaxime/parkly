package errs

import "errors"

var (
	// client errs
	ErrorValidationFailed                   = errors.New("validation failed")
	ErrorMaxPhotosReached                   = errors.New("maximum number of photos reached for this parking listing")
	ErrorParkingPhotoNotFound               = errors.New("parking photo not found")
	ErrorParkingNotFound                    = errors.New("parking listing not found")
	ErrorPhotoNotBelonging                  = errors.New("photo does not belong to the specified parking listing")
	ErrorNotOwner                           = errors.New("user is not the owner of this parking listing")
	ErrorPriceNotPositive                   = errors.New("price must be a positive value")
	ErrorMissingRequiredFields              = errors.New("missing required fields for parking listing")
	ErrorEntryCodeRequired                  = errors.New("entry code is required for this parking listing")
	ErrorWrongPassword                      = errors.New("wrong password provided by user")
	ErrorUserNotFound                       = errors.New("user not found")
	ErrorEmailAlreadyExists                 = errors.New("email already exists")
	ErrorInvalidEmail                       = errors.New("invalid email format")
	ErrorLowPasswordLength                  = errors.New("password must be at least 8 characters long")
	ErrorCommonPassword                     = errors.New("password is too common")
	ErrorInvalidRefreshToken                = errors.New("invalid refresh token")
	ErrorBookingNotFound                    = errors.New("booking not found")
	ErrorInvalidParkingPricing              = errors.New("invalid parking pricing details")
	ErrorInvalidParkingOvernightRemovalTime = errors.New("invalid overnight removal time for parking listing")
	ErrorInvalidLocation                    = errors.New("invalid location coordinates for parking listing")
	ErrorInvalidVehicleSize                 = errors.New("invalid vehicle size for parking listing")
	ErrorInvalidSpotType                    = errors.New("invalid spot type for parking listing")
	ErrorInvalidUserRole                    = errors.New("invalid user role provided")
	ErrorAvatarNotFound                     = errors.New("avatar not found")
	ErrorEmptyParkingRate                   = errors.New("parking rate cannot be empty")
	ErrorReviewAlreadyExists                = errors.New("review already exists")
	ErrorPhotoAlreadyExists                 = errors.New("photo already exists")
	ErrorReviewNotFound                     = errors.New("review not found")
	ErrorPhotoNotFound                      = errors.New("photo not found")

	// server errs

	ErrorInternal = errors.New("internal server error")
)
