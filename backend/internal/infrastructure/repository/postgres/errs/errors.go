package errs

import "errors"

var (
	ErrParkingNotFound        = errors.New("parking not found")
	ErrParkingPhotoNotFound   = errors.New("parking photo not found")
	ErrUserNotFound           = errors.New("user not found")
	ErrUserExists             = errors.New("user already exists")
	ErrRefusedDBCommunication = errors.New("refused to communicate with database")
)
