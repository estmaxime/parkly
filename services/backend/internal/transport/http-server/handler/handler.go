package handler

import (
	"errors"
	"net/http"

	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/response"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

const genericInternalMessage = "internal server error"

func handleError(c echo.Context, err error, l *zap.Logger) error {
	l.Debug("Error encountered", zap.Error(err))
	status, message, svcErr, clientErr := mapError(err)
	if l != nil {
		if status >= http.StatusInternalServerError {
			l.Error("http handler error", zap.Error(svcErr), zap.Int("status", status), zap.String("message", message))
		} else {
			l.Warn("request http handler error", zap.Error(svcErr), zap.Int("status", status), zap.String("message", message))
		}
	}
	return c.JSON(status, response.NewErrorResponse(clientErr, message))
}

func mapError(err error) (int, string, error, error) {
	var appErr *errs.AppError
	if !errors.As(err, &appErr) {
		return http.StatusInternalServerError,
			genericInternalMessage,
			err,
			errs.ErrorInternal
	}

	// Use the human-readable Message field for the client-visible response body.
	message := appErr.Message
	if message == "" {
		message = "request failed"
	}

	switch {
	case errors.Is(err, errs.ErrorUnauthenticated):
		return http.StatusUnauthorized, message, appErr.ServiceErr, appErr.Err
	case errors.Is(err, errs.ErrorWrongPassword):
		return http.StatusUnauthorized, message, appErr.ServiceErr, appErr.Err
	case errors.Is(err, errs.ErrorUserNotFound),
		errors.Is(err, errs.ErrorParkingNotFound),
		errors.Is(err, errs.ErrorParkingPhotoNotFound),
		errors.Is(err, errs.ErrorBookingNotFound),
		errors.Is(err, errs.ErrorReviewNotFound),
		errors.Is(err, errs.ErrorPhotoNotFound),
		errors.Is(err, errs.ErrorPaymentNotFound),
		errors.Is(err, errs.ErrorStripeEventNotFound),
		errors.Is(err, errs.ErrorConversationNotFound),
		errors.Is(err, errs.ErrorMessageNotFound),
		errors.Is(err, errs.ErrorAvatarNotFound):
		return http.StatusNotFound, message, appErr.ServiceErr, appErr.Err
	case errors.Is(err, errs.ErrorEmailAlreadyExists),
		errors.Is(err, errs.ErrorReviewAlreadyExists),
		errors.Is(err, errs.ErrorPhotoAlreadyExists),
		errors.Is(err, errs.ErrorBookingSlotTaken),
		errors.Is(err, errs.ErrorConcurrentUpdate),
		errors.Is(err, errs.ErrorConstraintViolation),
		errors.Is(err, errs.ErrorReferencedRowMissing):
		return http.StatusConflict, message, appErr.ServiceErr, appErr.Err
	case errors.Is(err, errs.ErrorNotOwner),
		errors.Is(err, errs.ErrorNotParticipant),
		errors.Is(err, errs.ErrorNotMessageSender):
		return http.StatusForbidden, message, appErr.ServiceErr, appErr.Err
	case errors.Is(err, errs.ErrorValidationFailed),
		errors.Is(err, errs.ErrorMaxPhotosReached),
		errors.Is(err, errs.ErrorPhotoNotBelonging),
		errors.Is(err, errs.ErrorPriceNotPositive),
		errors.Is(err, errs.ErrorMissingRequiredFields),
		errors.Is(err, errs.ErrorEntryCodeRequired),
		errors.Is(err, errs.ErrorInvalidRefreshToken),
		errors.Is(err, errs.ErrorInvalidEmail),
		errors.Is(err, errs.ErrorLowPasswordLength),
		errors.Is(err, errs.ErrorCommonPassword),
		errors.Is(err, errs.ErrorInvalidParkingPricing),
		errors.Is(err, errs.ErrorInvalidParkingOvernightRemovalTime),
		errors.Is(err, errs.ErrorInvalidLocation),
		errors.Is(err, errs.ErrorInvalidVehicleSize),
		errors.Is(err, errs.ErrorInvalidSpotType),
		errors.Is(err, errs.ErrorInvalidUserRole),
		errors.Is(err, errs.ErrorEmptyParkingRate),
		errors.Is(err, errs.ErrorSelfConversation),
		errors.Is(err, errs.ErrorEmptyContent),
		errors.Is(err, errs.ErrorContentTooLong),
		errors.Is(err, errs.ErrorInvalidInput):
		return http.StatusBadRequest, message, appErr.ServiceErr, appErr.Err
	default:
		return http.StatusInternalServerError,
			genericInternalMessage,
			appErr.ServiceErr,
			errs.ErrorInternal
	}
}
