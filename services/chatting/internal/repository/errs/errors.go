// Package errs holds the sentinels the repositories return; the service layer
// translates them with errs.MapRepoError.
package errs

import (
	"errors"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"
)

var (
	// ErrConversationNotFound is a conversation that doesn't exist.
	ErrConversationNotFound = errors.New("conversation not found")
	// ErrMessageNotFound is a message that doesn't exist, is deleted, or isn't in the state an update needs.
	ErrMessageNotFound = errors.New("message not found")
	// ErrCursorNotFound is a paging cursor that isn't a message of the conversation.
	ErrCursorNotFound = errors.New("cursor message not found in conversation")
	// ErrClientMessageIDTaken is a client_message_id the sender used for a message that is now deleted.
	ErrClientMessageIDTaken = errors.New("client message id already used")

	// ErrConstraintViolation is a unique or exclusion constraint the write broke (from postgres.TranslatePostgresErr).
	ErrConstraintViolation = postgres.ErrConstraintViolation
	// ErrForeignKeyMissing is a foreign key to a row that doesn't exist (from postgres.TranslatePostgresErr).
	ErrForeignKeyMissing = postgres.ErrForeignKeyMissing
	// ErrInvalidInput is a check or not-null constraint the write broke (from postgres.TranslatePostgresErr).
	ErrInvalidInput = postgres.ErrInvalidInput
)
