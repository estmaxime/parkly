package errs

import "errors"

// message errors
var (
	ErrEmptyMessageContent   = errors.New("message content cannot be empty")
	ErrMessageContentTooLong = errors.New("message content exceeds maximum length of 4000 characters")
)
