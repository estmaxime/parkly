package errs

import "errors"

var (
	ErrMaxPhotosReached      = errors.New("maximum number of photos reached for this parking listing")
	ErrParkingPhotoNotFound  = errors.New("parking photo not found")
	ErrParkingNotFound       = errors.New("parking listing not found")
	ErrPhotoNotBelonging     = errors.New("photo does not belong to the specified parking listing")
	ErrNotOwner              = errors.New("user is not the owner of this parking listing")
	ErrPriceNotPositive      = errors.New("price must be a positive value")
	ErrMissingRequiredFields = errors.New("missing required fields for parking listing")
	ErrEntryCodeRequired     = errors.New("entry code is required for this parking listing")
	ErrWrongPassword         = errors.New("wrong password provided by user")
)
