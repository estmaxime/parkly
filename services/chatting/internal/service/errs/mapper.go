package errs

import (
	"errors"

	"github.com/estmaxime/parkly/services/chatting/internal/repository/errs"
)

// MapRepoError turns a repository error into an *AppError.
func MapRepoError(err error) *AppError {
	switch {
	case errors.Is(err, errs.ErrConversationNotFound):
		return ErrConversationNotFound("the conversation does not exist")
	case errors.Is(err, errs.ErrMessageNotFound):
		return ErrMessageNotFound("the message does not exist")
	case errors.Is(err, errs.ErrCursorNotFound):
		return ErrInvalidInput("before must be the id of a message in this conversation", err)
	case errors.Is(err, errs.ErrClientMessageIDTaken):
		return ErrClientMessageIDReused("client_message_id was already used for a different message", err)
	case errors.Is(err, errs.ErrForeignKeyMissing):
		return ErrReferencedRowMissing("referenced record does not exist", err)
	case errors.Is(err, errs.ErrConstraintViolation):
		return ErrConstraintViolation("the request conflicts with stored data", err)
	case errors.Is(err, errs.ErrInvalidInput):
		return ErrInvalidInput("the request contains invalid field values", err)
	default:
		return ErrInternal("an unexpected error occurred while processing the request", err)
	}
}
