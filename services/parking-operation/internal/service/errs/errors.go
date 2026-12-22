package errs

// ErrValidationFailed is a request the domain rules reject; msg is shown to the client.
func ErrValidationFailed(msg string, err error) *AppError {
	return NewAppError(msg, ErrorValidationFailed, err)
}

// ErrInvalidInput is a write the database rejects as invalid.
func ErrInvalidInput(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidInput, err)
}

// ErrInvalidParkingPricing is a pricing the domain rejects.
func ErrInvalidParkingPricing(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidParkingPricing, err)
}

// ErrInvalidOvernightRemovalTime is an overnight removal time that isn't HH:MM.
func ErrInvalidOvernightRemovalTime(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidParkingOvernightRemovalTime, err)
}

// ErrInvalidLocation is a location the domain rejects.
func ErrInvalidLocation(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidLocation, err)
}

// ErrInvalidVehicleSize is an unknown vehicle size.
func ErrInvalidVehicleSize(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidVehicleSize, err)
}

// ErrInvalidSpotType is an unknown spot type.
func ErrInvalidSpotType(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidSpotType, err)
}

// ErrPhotoNotBelonging is a photo id sent for a listing it isn't attached to.
func ErrPhotoNotBelonging(msg string) *AppError {
	return NewAppError(msg, ErrorPhotoNotBelonging, nil)
}

// ErrNotOwner is a caller who is neither the resource's owner nor an admin.
func ErrNotOwner(msg string) *AppError {
	return NewAppError(msg, ErrorNotOwner, nil)
}

// ErrOwnerNotFound is a new listing whose owner's account no longer exists.
func ErrOwnerNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorOwnerNotFound, nil)
}

// ErrParkingNotFound is a listing that doesn't exist or is deleted.
func ErrParkingNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorParkingNotFound, nil)
}

// ErrParkingPhotoNotFound is a photo that isn't attached to the listing.
func ErrParkingPhotoNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorParkingPhotoNotFound, nil)
}

// ErrReviewNotFound is a review that doesn't exist or is deleted.
func ErrReviewNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorReviewNotFound, nil)
}

// ErrMaxPhotosReached is an upload that would give a listing more photos than allowed.
func ErrMaxPhotosReached(msg string) *AppError {
	return NewAppError(msg, ErrorMaxPhotosReached, nil)
}

// ErrReviewAlreadyExists is a second review of a listing by the same user.
func ErrReviewAlreadyExists(msg string, err error) *AppError {
	return NewAppError(msg, ErrorReviewAlreadyExists, err)
}

// ErrPhotoAlreadyExists is a photo id that is already confirmed.
func ErrPhotoAlreadyExists(msg string, err error) *AppError {
	return NewAppError(msg, ErrorPhotoAlreadyExists, err)
}

// ErrConstraintViolation is a write that conflicts with stored data.
func ErrConstraintViolation(msg string, err error) *AppError {
	return NewAppError(msg, ErrorConstraintViolation, err)
}

// ErrReferencedRowMissing is a write that points at a row that doesn't exist.
func ErrReferencedRowMissing(msg string, err error) *AppError {
	return NewAppError(msg, ErrorReferencedRowMissing, err)
}

// ErrConcurrentUpdate is a write that lost to another request: reload and try again.
func ErrConcurrentUpdate(msg string, err error) *AppError {
	return NewAppError(msg, ErrorConcurrentUpdate, err)
}

// ErrDependencyUnavailable is a call to another service that can't be made; err is the cause.
func ErrDependencyUnavailable(msg string, err error) *AppError {
	return NewAppError(msg, ErrorDependencyUnavailable, err)
}

// ErrInternal is an unexpected failure; err is the cause, which is logged and never shown.
func ErrInternal(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInternal, err)
}
