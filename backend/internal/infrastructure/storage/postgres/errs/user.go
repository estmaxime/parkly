package errs

import "errors"

var (
	ErrUserNotFound                     = errors.New("postgres repository: user not found")
	ErrUserExists                       = errors.New("postgres repository: user already exists")
	ErrsRefusedToCommunicateWithUsersDB = errors.New("postgres repository: refused to communicate with users database")
)
