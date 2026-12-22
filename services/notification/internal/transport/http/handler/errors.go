package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"

	"github.com/estmaxime/parkly/services/notification/internal/service/errs"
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

	switch {
	case errors.Is(err, errs.ErrorInvalidInput):
		return httpserver.Mapped{Status: http.StatusBadRequest, Detail: appErr.Message}, true
	case errors.Is(err, errs.ErrorConstraintViolation), errors.Is(err, errs.ErrorReferencedRowMissing):
		return httpserver.Mapped{Status: http.StatusConflict, Detail: appErr.Message}, true
	default:
		return httpserver.Mapped{}, false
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
