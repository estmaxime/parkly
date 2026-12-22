// Package errs holds the domain's validation errors.
package errs

import "errors"

var (
	// ErrEmptyMessageContent is content that is empty once trimmed.
	ErrEmptyMessageContent = errors.New("message content cannot be empty")
	// ErrMessageContentTooLong is content over MaxContentLength characters once trimmed.
	ErrMessageContentTooLong = errors.New("message content exceeds maximum length of 4000 characters")
)
