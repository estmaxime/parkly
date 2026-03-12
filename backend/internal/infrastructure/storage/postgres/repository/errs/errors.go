package errs

import "errors"

var (
	ErrPhotoNotFound   = errors.New("photo not found")
	ErrParkingNotFound = errors.New("parking not found")
)
