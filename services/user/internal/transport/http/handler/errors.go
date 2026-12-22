package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"

	"github.com/estmaxime/parkly/services/user/internal/service/errs"
)

// errNoCaller means an operation that needs a signed-in user ran without one:
// its JWTAuth middleware is missing.
var errNoCaller = errors.New("no signed-in user in the request context")

// MapError is the httpserver.ErrorMapper of this service: it turns service
// errors into a status and the message shown to the client. Errors it doesn't
// know, internal ones included, become 500.
func MapError(err error) (httpserver.Mapped, bool) {
	switch {
	case errors.Is(err, errNoCaller):
		return httpserver.Mapped{Status: http.StatusUnauthorized, Detail: "Sign in to do this."}, true
	case errors.Is(err, http.ErrNotMultipart), errors.Is(err, http.ErrMissingBoundary):
		// The generated uploadMyAvatar handler returns these before it calls ours.
		return httpserver.Mapped{Status: http.StatusBadRequest, Detail: "Send the image as multipart/form-data."}, true
	}

	var appErr *errs.AppError
	if !errors.As(err, &appErr) {
		return httpserver.Mapped{}, false
	}

	status, ok := appErrorStatus(err)
	if !ok {
		return httpserver.Mapped{}, false
	}

	return httpserver.Mapped{Status: status, Detail: appErr.Message}, true
}

// appErrorStatus returns the status of a service error's sentinel. Internal
// errors have none, so they stay 500.
func appErrorStatus(err error) (int, bool) {
	switch {
	case errors.Is(err, errs.ErrorValidationFailed), errors.Is(err, errs.ErrorInvalidInput):
		return http.StatusBadRequest, true
	case errors.Is(err, errs.ErrorWrongPassword),
		errors.Is(err, errs.ErrorInvalidRefreshToken),
		errors.Is(err, errs.ErrorUnauthenticated):
		return http.StatusUnauthorized, true
	case errors.Is(err, errs.ErrorUserNotFound), errors.Is(err, errs.ErrorAvatarNotFound):
		return http.StatusNotFound, true
	case errors.Is(err, errs.ErrorEmailAlreadyExists),
		errors.Is(err, errs.ErrorConstraintViolation),
		errors.Is(err, errs.ErrorReferencedRowMissing):
		return http.StatusConflict, true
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
