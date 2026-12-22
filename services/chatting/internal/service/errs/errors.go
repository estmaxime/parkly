package errs

// ErrInternal is an unexpected failure; err is the cause, which is logged and never shown.
func ErrInternal(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInternal, err)
}

// ErrInvalidInput is a request the service rejects; msg is shown to the client.
func ErrInvalidInput(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidInput, err)
}

// ErrEmptyContent is message content that is empty once trimmed.
func ErrEmptyContent(msg string) *AppError {
	return NewAppError(msg, ErrorEmptyContent, nil)
}

// ErrContentTooLong is message content over the length limit.
func ErrContentTooLong(msg string) *AppError {
	return NewAppError(msg, ErrorContentTooLong, nil)
}

// ErrSelfConversation is a conversation a user tried to start with themselves.
func ErrSelfConversation(msg string) *AppError {
	return NewAppError(msg, ErrorSelfConversation, nil)
}

// ErrUserNotFound is a user the user service doesn't know.
func ErrUserNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorUserNotFound, nil)
}

// ErrConversationNotFound is a conversation that doesn't exist, or that the caller removed from their inbox.
func ErrConversationNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorConversationNotFound, nil)
}

// ErrMessageNotFound is a message that doesn't exist or is deleted.
func ErrMessageNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorMessageNotFound, nil)
}

// ErrNotParticipant is a conversation the caller doesn't take part in.
func ErrNotParticipant(msg string) *AppError {
	return NewAppError(msg, ErrorNotParticipant, nil)
}

// ErrNotMessageSender is a message only its sender may change.
func ErrNotMessageSender(msg string) *AppError {
	return NewAppError(msg, ErrorNotMessageSender, nil)
}

// ErrClientMessageIDReused is a client_message_id the sender already used for another message.
func ErrClientMessageIDReused(msg string, err error) *AppError {
	return NewAppError(msg, ErrorClientMessageIDReused, err)
}

// ErrConstraintViolation is a write that conflicts with stored data.
func ErrConstraintViolation(msg string, err error) *AppError {
	return NewAppError(msg, ErrorConstraintViolation, err)
}

// ErrReferencedRowMissing is a write that points at a row that doesn't exist.
func ErrReferencedRowMissing(msg string, err error) *AppError {
	return NewAppError(msg, ErrorReferencedRowMissing, err)
}

// ErrDependencyUnavailable is a call to another service that can't be made;
// err is the cause, which is logged and never shown.
func ErrDependencyUnavailable(msg string, err error) *AppError {
	return NewAppError(msg, ErrorDependencyUnavailable, err)
}
