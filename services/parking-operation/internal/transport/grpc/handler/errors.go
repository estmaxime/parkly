package handler

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
)

// MapError is the interceptors.ErrorMapper of this service: it turns service
// errors into the status the calling service gets. Errors it doesn't know,
// internal ones included, become INTERNAL.
func MapError(err error) (*status.Status, bool) {
	var appErr *errs.AppError
	if !errors.As(err, &appErr) {
		return nil, false
	}

	switch {
	case errors.Is(err, errs.ErrorParkingNotFound):
		return status.New(codes.NotFound, appErr.Message), true
	case errors.Is(err, errs.ErrorDependencyUnavailable):
		return status.New(codes.Unavailable, appErr.Message), true
	default:
		return nil, false
	}
}
