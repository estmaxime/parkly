package errs

import "fmt"

func ErrMaxPhotosReached(msg string) *AppError {
	return NewAppError(msg, ErrorMaxPhotosReached, nil)
}

func ErrParkingPhotoNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorParkingPhotoNotFound, nil)
}

func ErrParkingNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorParkingNotFound, nil)
}

func ErrPhotoNotBelonging(msg string) *AppError {
	return NewAppError(msg, ErrorPhotoNotBelonging, nil)
}

func ErrNotOwner(msg string) *AppError {
	return NewAppError(msg, ErrorNotOwner, nil)
}

func ErrPriceNotPositive(msg string) *AppError {
	return NewAppError(msg, ErrorPriceNotPositive, nil)
}

func ErrMissingRequiredFields(msg string) *AppError {
	return NewAppError(msg, ErrorMissingRequiredFields, nil)
}

func ErrEntryCodeRequired(msg string) *AppError {
	return NewAppError(msg, ErrorEntryCodeRequired, nil)
}

func ErrWrongPassword(msg string) *AppError {
	return NewAppError(msg, ErrorWrongPassword, nil)
}

func ErrUserNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorUserNotFound, nil)
}

func ErrInternal(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInternal, err)
}

func ErrEmailAlreadyExists(msg string, err error) *AppError {
	return NewAppError(msg, ErrorEmailAlreadyExists, err)
}

func ErrInvalidEmail(err error) *AppError {
	return NewAppError("the provided email is not valid", ErrorInvalidEmail, err)
}

func ErrInvalidRefreshToken(err error) *AppError {
	return NewAppError("the provided refresh token is not valid", ErrorInvalidRefreshToken, err)
}

func ErrBookingNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorBookingNotFound, nil)
}

func ErrInvalidParkingPricing(msg string) *AppError {
	return NewAppError(msg, ErrorInvalidParkingPricing, nil)
}

func ErrInvalidOvernightRemovalTime(msg string) *AppError {
	return NewAppError(msg, ErrorInvalidParkingOvernightRemovalTime, nil)
}

func ErrInvalidLocation(msg string) *AppError {
	return NewAppError(msg, ErrorInvalidLocation, nil)
}

func ErrInvalidVehicleSize(msg string) *AppError {
	return NewAppError(msg, ErrorInvalidVehicleSize, nil)
}

func ErrInvalidSpotType(msg string) *AppError {
	return NewAppError(msg, ErrorInvalidSpotType, nil)
}

func ErrInvalidUserRole(msg string) *AppError {
	return NewAppError(msg, ErrorInvalidUserRole, nil)
}

func ErrValidationFailed(msg string) *AppError {
	return NewAppError(msg, ErrorValidationFailed, fmt.Errorf("failed validation for access rules of parking"))
}

func ErrEmptyParkingRate() *AppError {
	return NewAppError("parking rate cannot be empty", ErrorEmptyParkingRate, nil)
}

func ErrAvatarNotFound(serviceErr error) *AppError {
	return NewAppError("user's avatar not found", ErrorAvatarNotFound, serviceErr)
}

func ErrReviewAlreadyExists(msg string, err error) *AppError {
	return NewAppError(msg, ErrorReviewAlreadyExists, err)
}

func ErrPhotoAlreadyExists(msg string, err error) *AppError {
	return NewAppError(msg, ErrorPhotoAlreadyExists, err)
}

func ErrReviewNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorReviewNotFound, nil)
}

func ErrPhotoNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorPhotoNotFound, nil)
}

func ErrPaymentNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorPaymentNotFound, nil)
}

func ErrConversationNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorConversationNotFound, nil)
}

func ErrMessageNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorMessageNotFound, nil)
}

func ErrNotParticipant(msg string) *AppError {
	return NewAppError(msg, ErrorNotParticipant, nil)
}

func ErrNotMessageSender(msg string) *AppError {
	return NewAppError(msg, ErrorNotMessageSender, nil)
}

func ErrEmptyContent(msg string) *AppError {
	return NewAppError(msg, ErrorEmptyContent, nil)
}

func ErrContentTooLong(msg string) *AppError {
	return NewAppError(msg, ErrorContentTooLong, nil)
}

func ErrSelfConversation(msg string) *AppError {
	return NewAppError(msg, ErrorSelfConversation, nil)
}

func ErrStripeEventNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorStripeEventNotFound, nil)
}

func ErrBookingSlotTaken(msg string, err error) *AppError {
	return NewAppError(msg, ErrorBookingSlotTaken, err)
}

// ErrConcurrentUpdate is a 409: another request changed the resource first, so reload it and try again.
func ErrConcurrentUpdate(msg string, err error) *AppError {
	return NewAppError(msg, ErrorConcurrentUpdate, err)
}

func ErrConstraintViolation(msg string, err error) *AppError {
	return NewAppError(msg, ErrorConstraintViolation, err)
}

func ErrInvalidInput(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidInput, err)
}

func ErrReferencedRowMissing(msg string, err error) *AppError {
	return NewAppError(msg, ErrorReferencedRowMissing, err)
}

func ErrUnauthenticated(msg string) *AppError {
	return NewAppError(msg, ErrorUnauthenticated, nil)
}
