package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"

	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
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

// statusOf returns the status of a service sentinel, or 0 for an unknown one.
// It follows the monolith's mapError, except that a full photo list is 409, as
// the spec says, and an unavailable dependency is 503.
func statusOf(err error) int {
	switch {
	case isAny(err, errs.ErrorValidationFailed, errs.ErrorInvalidInput, errs.ErrorInvalidParkingPricing,
		errs.ErrorInvalidParkingOvernightRemovalTime, errs.ErrorInvalidLocation, errs.ErrorInvalidVehicleSize,
		errs.ErrorInvalidSpotType, errs.ErrorPhotoNotBelonging):
		return http.StatusBadRequest
	case errors.Is(err, errs.ErrorOwnerNotFound):
		return http.StatusUnauthorized
	case errors.Is(err, errs.ErrorNotOwner):
		return http.StatusForbidden
	case isAny(err, errs.ErrorParkingNotFound, errs.ErrorParkingPhotoNotFound, errs.ErrorReviewNotFound):
		return http.StatusNotFound
	case isAny(err, errs.ErrorMaxPhotosReached, errs.ErrorReviewAlreadyExists, errs.ErrorPhotoAlreadyExists,
		errs.ErrorConstraintViolation, errs.ErrorReferencedRowMissing, errs.ErrorConcurrentUpdate):
		return http.StatusConflict
	case errors.Is(err, errs.ErrorDependencyUnavailable):
		return http.StatusServiceUnavailable
	default:
		return 0
	}
}

func isAny(err error, targets ...error) bool {
	for _, target := range targets {
		if errors.Is(err, target) {
			return true
		}
	}

	return false
}

// callerID returns the signed-in user that JWTAuth stored in ctx.
func callerID(ctx context.Context) (uuid.UUID, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return uuid.Nil, errNoCaller
	}

	return userID, nil
}

// caller returns the signed-in user and role that JWTAuth stored in ctx.
func caller(ctx context.Context) (service.Caller, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return service.Caller{}, err
	}

	role, _ := auth.RoleFromContext(ctx)

	return service.Caller{UserID: userID, Role: role}, nil
}

// optionalCaller returns the caller OptionalJWTAuth stored in ctx, or nil
// for an anonymous request.
func optionalCaller(ctx context.Context) *service.Caller {
	c, err := caller(ctx)
	if err != nil {
		return nil
	}

	return &c
}
