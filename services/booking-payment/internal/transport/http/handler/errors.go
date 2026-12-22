package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"

	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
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

	status := statusOf(err)
	if status == 0 {
		return httpserver.Mapped{}, false
	}

	return httpserver.Mapped{Status: status, Detail: appErr.Message}, true
}

// statusOf returns the status of a service sentinel, or 0 for an internal error.
func statusOf(err error) int {
	switch {
	case errors.Is(err, errs.ErrorBookingNotFound),
		errors.Is(err, errs.ErrorParkingNotFound),
		errors.Is(err, errs.ErrorPaymentNotFound):
		return http.StatusNotFound
	case errors.Is(err, errs.ErrorBookingSlotTaken),
		errors.Is(err, errs.ErrorStatusChangeNotAllowed),
		errors.Is(err, errs.ErrorBookingPaid),
		errors.Is(err, errs.ErrorBookingNotPayable),
		errors.Is(err, errs.ErrorConcurrentUpdate),
		errors.Is(err, errs.ErrorConstraintViolation),
		errors.Is(err, errs.ErrorReferencedRowMissing):
		return http.StatusConflict
	case errors.Is(err, errs.ErrorNotOwner):
		return http.StatusForbidden
	case errors.Is(err, errs.ErrorValidationFailed),
		errors.Is(err, errs.ErrorInvalidInput),
		errors.Is(err, errs.ErrorInvalidParkingPricing):
		return http.StatusBadRequest
	case errors.Is(err, errs.ErrorDependencyUnavailable):
		return http.StatusServiceUnavailable
	default:
		return 0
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

// caller returns the signed-in user and whether they are an admin.
func caller(ctx context.Context) (dto.Caller, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return dto.Caller{}, err
	}

	role, _ := auth.RoleFromContext(ctx)

	return dto.Caller{ID: userID, Admin: role == auth.RoleAdmin}, nil
}
