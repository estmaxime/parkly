// Package errs holds the service's errors: AppError and the sentinels the
// handler maps to HTTP statuses (see transport/http/handler/errors.go).
package errs

import "errors"

// Sentinels the handler maps to HTTP statuses.
var (
	ErrorInvalidInput          = errors.New("invalid input")
	ErrorEmptyContent          = errors.New("message content cannot be empty")
	ErrorContentTooLong        = errors.New("message content is too long")
	ErrorSelfConversation      = errors.New("cannot start a conversation with yourself")
	ErrorUserNotFound          = errors.New("user not found")
	ErrorConversationNotFound  = errors.New("conversation not found")
	ErrorMessageNotFound       = errors.New("message not found")
	ErrorNotParticipant        = errors.New("user is not a participant in this conversation")
	ErrorNotMessageSender      = errors.New("user is not the sender of this message")
	ErrorClientMessageIDReused = errors.New("client message id was already used for a different message")
	ErrorConstraintViolation   = errors.New("database constraint violation")
	ErrorReferencedRowMissing  = errors.New("referenced record does not exist")
	ErrorDependencyUnavailable = errors.New("a service this one depends on is unavailable")
	ErrorInternal              = errors.New("internal server error")
)
