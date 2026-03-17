package errs

import "errors"

var (
	// client errs

	ErrorMaxPhotosReached      = errors.New("maximum number of photos reached for this parking listing")
	ErrorParkingPhotoNotFound  = errors.New("parking photo not found")
	ErrorParkingNotFound       = errors.New("parking listing not found")
	ErrorPhotoNotBelonging     = errors.New("photo does not belong to the specified parking listing")
	ErrorNotOwner              = errors.New("user is not the owner of this parking listing")
	ErrorPriceNotPositive      = errors.New("price must be a positive value")
	ErrorMissingRequiredFields = errors.New("missing required fields for parking listing")
	ErrorEntryCodeRequired     = errors.New("entry code is required for this parking listing")
	ErrorWrongPassword         = errors.New("wrong password provided by user")
	ErrorUserNotFound          = errors.New("user not found")

	// server errs

	ErrorInternal = errors.New("internal server error")
)
