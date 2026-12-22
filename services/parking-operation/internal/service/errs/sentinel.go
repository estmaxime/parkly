package errs

import "errors"

// Sentinels the handler maps to HTTP statuses (see transport/http/handler/errors.go).

// 400: the request is well formed but the service rejects it.
var (
	// ErrorValidationFailed is a value the domain rejects.
	ErrorValidationFailed = errors.New("validation failed")
	// ErrorInvalidInput is a value a database constraint rejects.
	ErrorInvalidInput = errors.New("invalid input")
	// ErrorInvalidParkingPricing is pricing the domain rejects.
	ErrorInvalidParkingPricing = errors.New("invalid parking pricing details")
	// ErrorInvalidParkingOvernightRemovalTime is a removal time that isn't HH:MM.
	ErrorInvalidParkingOvernightRemovalTime = errors.New("invalid overnight removal time for parking listing")
	// ErrorInvalidLocation is a location the domain rejects.
	ErrorInvalidLocation = errors.New("invalid location for parking listing")
	// ErrorInvalidVehicleSize is an unknown vehicle size.
	ErrorInvalidVehicleSize = errors.New("invalid vehicle size for parking listing")
	// ErrorInvalidSpotType is an unknown spot type.
	ErrorInvalidSpotType = errors.New("invalid spot type for parking listing")
	// ErrorPhotoNotBelonging is a photo id of another listing in a listing's photo order.
	ErrorPhotoNotBelonging = errors.New("photo does not belong to the specified parking listing")
)

// 401: the access token's account is gone.
var (
	// ErrorOwnerNotFound is a new listing whose owner's account no longer exists.
	ErrorOwnerNotFound = errors.New("the listing's owner does not exist")
)

// 403: the caller may not touch the resource.
var (
	// ErrorNotOwner is a caller who is neither the resource's owner nor an admin.
	ErrorNotOwner = errors.New("user is not the owner of this resource")
)

// 404.
var (
	// ErrorParkingNotFound is a listing that doesn't exist or is deleted.
	ErrorParkingNotFound = errors.New("parking listing not found")
	// ErrorParkingPhotoNotFound is a photo that isn't attached to the listing.
	ErrorParkingPhotoNotFound = errors.New("parking photo not found")
	// ErrorReviewNotFound is a review that doesn't exist or is deleted.
	ErrorReviewNotFound = errors.New("review not found")
)

// 409: the write conflicts with stored data.
var (
	// ErrorMaxPhotosReached is a listing that would hold more than 10 photos.
	ErrorMaxPhotosReached = errors.New("maximum number of photos reached for this parking listing")
	// ErrorReviewAlreadyExists is a second review of a listing by the same user.
	ErrorReviewAlreadyExists = errors.New("review already exists")
	// ErrorPhotoAlreadyExists is a photo id that is already stored.
	ErrorPhotoAlreadyExists = errors.New("photo already exists")
	// ErrorConstraintViolation is a unique or exclusion constraint the write broke.
	ErrorConstraintViolation = errors.New("database constraint violation")
	// ErrorReferencedRowMissing is a foreign key to a row that doesn't exist.
	ErrorReferencedRowMissing = errors.New("referenced record does not exist")
	// ErrorConcurrentUpdate is a write Postgres aborted to break a deadlock; retrying works.
	ErrorConcurrentUpdate = errors.New("changed by a concurrent request")
)

// 503.
var (
	// ErrorDependencyUnavailable is another service this request needs that can't be reached.
	ErrorDependencyUnavailable = errors.New("dependency unavailable")
)

// 500.
var (
	// ErrorInternal is anything else; its cause is logged, never shown.
	ErrorInternal = errors.New("internal server error")
)
