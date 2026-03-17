package errs

import "errors"

var (
	ErrUserNotFound                    = errors.New("user not found")
	ErrUserExists                      = errors.New("user already exists")
	ErrRefusedToCommunicateWithUsersDB = errors.New("refused to communicate with users database")
)
