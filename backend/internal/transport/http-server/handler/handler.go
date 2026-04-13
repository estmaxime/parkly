package handler

import (
	"errors"
	"net/http"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func handleError(c echo.Context, err error, l *zap.Logger) error {
	l.Debug("Error encountered", zap.Error(err))
	status, message, svcErr, clientErr := mapError(err)
	if l != nil {
		if status >= http.StatusInternalServerError {
			l.Error("http handler error", zap.Error(svcErr), zap.Int("status", status), zap.String("message", message))
		} else {
			l.Warn("http handler error", zap.Error(svcErr), zap.Int("status", status), zap.String("message", message))
		}
	}
	return c.JSON(status, response.NewErrorResponse(clientErr, message))
}

func mapError(err error) (int, string, error, error) {
	var appErr *errs.AppError
	if !errors.As(err, &appErr) {
		msg := "internal server error"
		return http.StatusInternalServerError, msg, err, errors.New(msg)
	}

	// Use the human-readable Message field for the client-visible response body.
	message := appErr.Message
	if message == "" {
		message = "request failed"
	}

	// clientErr surfaces the sentinel error text as the "error" field — acts as a machine-readable error code.
	clientErr := ensureClientErr(appErr.Err, appErr.ServiceErr, message)

	// Use errors.Is on the original err so the full error chain is traversed.
	// This is more robust than unwrapping one level and comparing directly.
	switch {
	case errors.Is(err, errs.ErrorWrongPassword):
		return http.StatusUnauthorized, message, appErr.ServiceErr, clientErr
	case errors.Is(err, errs.ErrorUserNotFound),
		errors.Is(err, errs.ErrorParkingNotFound),
		errors.Is(err, errs.ErrorParkingPhotoNotFound),
		errors.Is(err, errs.ErrorBookingNotFound),
		errors.Is(err, errs.ErrorReviewNotFound),
		errors.Is(err, errs.ErrorPhotoNotFound),
		errors.Is(err, errs.ErrorPaymentNotFound),
		errors.Is(err, errs.ErrorConversationNotFound),
		errors.Is(err, errs.ErrorMessageNotFound),
		errors.Is(err, errs.ErrorAvatarNotFound):
		return http.StatusNotFound, message, appErr.ServiceErr, clientErr
	case errors.Is(err, errs.ErrorEmailAlreadyExists),
		errors.Is(err, errs.ErrorReviewAlreadyExists),
		errors.Is(err, errs.ErrorPhotoAlreadyExists):
		return http.StatusConflict, message, appErr.ServiceErr, clientErr
	case errors.Is(err, errs.ErrorNotOwner),
		errors.Is(err, errs.ErrorNotParticipant),
		errors.Is(err, errs.ErrorNotMessageSender):
		return http.StatusForbidden, message, appErr.ServiceErr, clientErr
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
		errors.Is(err, errs.ErrorContentTooLong):
		return http.StatusBadRequest, message, appErr.ServiceErr, clientErr
	default:
		// ErrorInternal and any unrecognised sentinel: always 500.
		return http.StatusInternalServerError, message, appErr.ServiceErr, clientErr
	}
}

func ensureClientErr(candidates ...any) error {
	for _, candidate := range candidates {
		switch v := candidate.(type) {
		case error:
			if v != nil {
				return v
			}
		case string:
			if v != "" {
				return errors.New(v)
			}
		}
	}
	return errors.New("internal server error")
}
