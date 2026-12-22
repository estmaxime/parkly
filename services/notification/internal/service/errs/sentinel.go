package errs

import "errors"

// Sentinels the handler maps to HTTP statuses (see transport/http/handler/errors.go).
var (
	ErrorInvalidInput         = errors.New("invalid input")
	ErrorConstraintViolation  = errors.New("database constraint violation")
	ErrorReferencedRowMissing = errors.New("referenced record does not exist")
	ErrorInternal             = errors.New("internal server error")
)

// ErrorPushRejected means the push provider will never take a push, so trying again is pointless.
var ErrorPushRejected = errors.New("the push provider rejected the push")
