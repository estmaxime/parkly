package handler

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/estmaxime/parkly/services/user/internal/service/errs"
)

// MapError is the interceptors.ErrorMapper of this service: it turns service
// errors into the status the calling service gets. Errors it doesn't know,
// internal ones included, become INTERNAL.
func MapError(err error) (*status.Status, bool) {
	var appErr *errs.AppError
	if !errors.As(err, &appErr) {
		return nil, false
	}

	if errors.Is(err, errs.ErrorUserNotFound) {
		return status.New(codes.NotFound, appErr.Message), true
	}

	return nil, false
}
