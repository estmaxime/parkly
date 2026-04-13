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

	root := appErr.Unwrap()

	// Use the human-readable Message field for the client-visible response body.
	message := appErr.Message
	if message == "" {
		message = "request failed"
	}

	// clientErr surfaces the sentinel error text as the "error" field — acts as a machine-readable error code.
	clientErr := ensureClientErr(appErr.Err, root, message)

	switch {
	case errors.Is(root, errs.ErrorWrongPassword):
		return http.StatusUnauthorized, message, appErr.ServiceErr, clientErr
	case errors.Is(root, errs.ErrorUserNotFound),
		errors.Is(root, errs.ErrorParkingNotFound),
		errors.Is(root, errs.ErrorParkingPhotoNotFound),
		errors.Is(root, errs.ErrorBookingNotFound),
		errors.Is(root, errs.ErrorReviewNotFound),
		errors.Is(root, errs.ErrorPhotoNotFound),
		errors.Is(root, errs.ErrorPaymentNotFound),
		errors.Is(root, errs.ErrorConversationNotFound),
		errors.Is(root, errs.ErrorMessageNotFound),
		errors.Is(root, errs.ErrorAvatarNotFound):
		return http.StatusNotFound, message, appErr.ServiceErr, clientErr
	case errors.Is(root, errs.ErrorEmailAlreadyExists),
		errors.Is(root, errs.ErrorReviewAlreadyExists),
		errors.Is(root, errs.ErrorPhotoAlreadyExists):
		return http.StatusConflict, message, appErr.ServiceErr, clientErr
	case errors.Is(root, errs.ErrorNotOwner),
		errors.Is(root, errs.ErrorNotParticipant),
		errors.Is(root, errs.ErrorNotMessageSender):
		return http.StatusForbidden, message, appErr.ServiceErr, clientErr
	case errors.Is(root, errs.ErrorValidationFailed),
		errors.Is(root, errs.ErrorMaxPhotosReached),
		errors.Is(root, errs.ErrorPhotoNotBelonging),
		errors.Is(root, errs.ErrorPriceNotPositive),
		errors.Is(root, errs.ErrorMissingRequiredFields),
		errors.Is(root, errs.ErrorEntryCodeRequired),
		errors.Is(root, errs.ErrorInvalidRefreshToken),
		errors.Is(root, errs.ErrorInvalidEmail),
		errors.Is(root, errs.ErrorLowPasswordLength),
		errors.Is(root, errs.ErrorCommonPassword),
		errors.Is(root, errs.ErrorInvalidParkingPricing),
		errors.Is(root, errs.ErrorInvalidParkingOvernightRemovalTime),
		errors.Is(root, errs.ErrorInvalidLocation),
		errors.Is(root, errs.ErrorInvalidVehicleSize),
		errors.Is(root, errs.ErrorInvalidSpotType),
		errors.Is(root, errs.ErrorInvalidUserRole),
		errors.Is(root, errs.ErrorEmptyParkingRate),
		errors.Is(root, errs.ErrorSelfConversation),
		errors.Is(root, errs.ErrorEmptyContent),
		errors.Is(root, errs.ErrorContentTooLong):
		return http.StatusBadRequest, message, appErr.ServiceErr, clientErr
	default:
		// ErrorInternal and any unrecognised sentinel: always 500, but surface
		// the AppError's Message so the caller gets a meaningful description
		// instead of a generic "internal server error".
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
