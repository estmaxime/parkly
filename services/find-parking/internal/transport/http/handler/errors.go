package handler

import (
	"errors"
	"net/http"

	"github.com/estmaxime/parkly/services/shared/httpserver"

	"github.com/estmaxime/parkly/services/find-parking/internal/service/errs"
)

// MapError is the httpserver.ErrorMapper of this service: it turns service
// errors into a status and the message shown to the client. Errors it doesn't
// know, internal ones included, become 500.
func MapError(err error) (httpserver.Mapped, bool) {
	var appErr *errs.AppError
	if !errors.As(err, &appErr) {
		return httpserver.Mapped{}, false
	}

	switch {
	case errors.Is(err, errs.ErrorInvalidInput):
		return httpserver.Mapped{Status: http.StatusBadRequest, Detail: appErr.Message}, true
	case errors.Is(err, errs.ErrorDependencyUnavailable):
		return httpserver.Mapped{Status: http.StatusServiceUnavailable, Detail: appErr.Message}, true
	default:
		return httpserver.Mapped{}, false
	}
}
