package errs

import "errors"

var (
	ErrMaxPhotosReached  = errors.New("maximum of 5 photos per listing")
	ErrPhotoNotFound     = errors.New("photo not found")
	ErrPhotoNotBelonging = errors.New("photo does not belong to this listing")
)

var (
	ErrNotOwner              = errors.New("caller is not the owner of this listing")
	ErrPriceNotPositive      = errors.New("price must be greater than zero")
	ErrMissingRequiredFields = errors.New("title, location, at least one photo and pricing are required before publishing")
	ErrEntryCodeRequired     = errors.New("entry code is required when requiresEntryCode is enabled")
)
