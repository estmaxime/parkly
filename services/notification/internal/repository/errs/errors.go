package errs

import "errors"

var (
	ErrParkingNotFound             = errors.New("parking not found")
	ErrParkingPhotoNotFound        = errors.New("parking photo not found")
	ErrBookingNotFound             = errors.New("booking not found")
	ErrBookingSlotTaken            = errors.New("booking slot already taken")
	ErrUserNotFound                = errors.New("user not found")
	ErrEmailAlreadyExists          = errors.New("email already exists")
	ErrUserNotFoundByRefreshToken  = errors.New("user not found by refresh token")
	ErrUserNotFoundByOAuthProvider = errors.New("user not found by OAuth provider")
	ErrInvalidUserRole             = errors.New("invalid user role")
	ErrPhotoNotFound               = errors.New("photo not found")
	ErrReviewAlreadyExists         = errors.New("review already exists for this user and parking")
	ErrReviewNotFound              = errors.New("review not found")
	ErrPhotoAlreadyExists          = errors.New("photo already exists for this parking listing with the same sort order")
	ErrPaymentNotFound             = errors.New("payment not found")
	ErrStripeEventNotFound         = errors.New("stripe event not found")
	ErrConversationNotFound        = errors.New("conversation not found")
	ErrMessageNotFound             = errors.New("message not found")

	ErrConstraintViolation = errors.New("database constraint violation")
	ErrForeignKeyMissing   = errors.New("referenced row does not exist")
	ErrInvalidInput        = errors.New("invalid input for database operation")
)
