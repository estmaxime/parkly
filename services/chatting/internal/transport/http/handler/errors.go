package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"

	"github.com/estmaxime/parkly/services/chatting/internal/service/errs"
)

// errNoCaller means an operation that needs a signed-in user ran without one:
// its JWTAuth middleware is missing.
var errNoCaller = errors.New("no signed-in user in the request context")

// MapError is the httpserver.ErrorMapper of this service: it turns service
// errors into a status and the message shown to the client. Errors it doesn't
// know, internal ones included, become 500.
func MapError(err error) (httpserver.Mapped, bool) {
	if errors.Is(err, errNoCaller) {
		return httpserver.Mapped{Status: http.StatusUnauthorized, Detail: "Sign in to do this."}, true
	}

	var appErr *errs.AppError
	if !errors.As(err, &appErr) {
		return httpserver.Mapped{}, false
	}

	status, ok := statusOf(err)
	if !ok {
		return httpserver.Mapped{}, false
	}

	return httpserver.Mapped{Status: status, Detail: appErr.Message}, true
}

// statusOf returns the status of a service sentinel, ported from the
// monolith's mapError, plus 503 for a service this one depends on.
func statusOf(err error) (int, bool) {
	switch {
	case errors.Is(err, errs.ErrorInvalidInput),
		errors.Is(err, errs.ErrorEmptyContent),
		errors.Is(err, errs.ErrorContentTooLong),
		errors.Is(err, errs.ErrorSelfConversation):
		return http.StatusBadRequest, true
	case errors.Is(err, errs.ErrorNotParticipant),
		errors.Is(err, errs.ErrorNotMessageSender):
		return http.StatusForbidden, true
	case errors.Is(err, errs.ErrorUserNotFound),
		errors.Is(err, errs.ErrorConversationNotFound),
		errors.Is(err, errs.ErrorMessageNotFound):
		return http.StatusNotFound, true
	case errors.Is(err, errs.ErrorClientMessageIDReused),
		errors.Is(err, errs.ErrorConstraintViolation),
		errors.Is(err, errs.ErrorReferencedRowMissing):
		return http.StatusConflict, true
	case errors.Is(err, errs.ErrorDependencyUnavailable):
		return http.StatusServiceUnavailable, true
	default:
		return 0, false
	}
}

// callerID returns the signed-in user that JWTAuth stored in ctx.
func callerID(ctx context.Context) (uuid.UUID, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return uuid.Nil, errNoCaller
	}

	return userID, nil
}
