package handlers

import (
	"errors"
	"net/http"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func handleError(c echo.Context, err error, l *zap.Logger) error {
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
		return http.StatusInternalServerError, "internal server error", err, nil
	}

	root := appErr.Unwrap()
	message := appErr.Error() // surface sentinel/domain message from AppError.Err()
	if message == "" {
		message = "request failed"
	}

	switch {
	case errors.Is(root, errs.ErrorWrongPassword):
		return http.StatusUnauthorized, message, appErr.ServiceErr, appErr.Err
	case errors.Is(root, errs.ErrorUserNotFound), errors.Is(root, errs.ErrorParkingNotFound), errors.Is(root, errs.ErrorParkingPhotoNotFound), errors.Is(root, errs.ErrorBookingNotFound):
		return http.StatusNotFound, message, appErr.ServiceErr, appErr.Err
	case errors.Is(root, errs.ErrorEmailAlreadyExists):
		return http.StatusConflict, message, appErr.ServiceErr, appErr.Err
	case errors.Is(root, errs.ErrorNotOwner):
		return http.StatusForbidden, message, appErr.ServiceErr, appErr.Err
	case errors.Is(root, errs.ErrorValidationFailed),
		errors.Is(root, errs.ErrorMaxPhotosReached),
		errors.Is(root, errs.ErrorPhotoNotBelonging),
		errors.Is(root, errs.ErrorPriceNotPositive),
		errors.Is(root, errs.ErrorMissingRequiredFields),
		errors.Is(root, errs.ErrorEntryCodeRequired),
		errors.Is(root, errs.ErrorInvalidRefreshToken),
		errors.Is(root, errs.ErrorInvalidEmail),
		errors.Is(root, errs.ErrorLowPasswordLength),
		errors.Is(root, errs.ErrorCommonPassword):
		return http.StatusBadRequest, message, appErr.ServiceErr, appErr.Err
	default:
		return http.StatusInternalServerError, "internal server error", appErr.ServiceErr, appErr.Err
	}
}
