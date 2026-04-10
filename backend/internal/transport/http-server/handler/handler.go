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
	message := appErr.Error()
	if message == "" {
		message = "request failed"
	}

	// ServiceErr is internal-only; never expose it directly to clients.
	clientErr := ensureClientErr(appErr.Err, root, message)

	switch {
	case errors.Is(root, errs.ErrorWrongPassword):
		return http.StatusUnauthorized, message, appErr.ServiceErr, clientErr
	case errors.Is(root, errs.ErrorUserNotFound), errors.Is(root, errs.ErrorParkingNotFound), errors.Is(root, errs.ErrorParkingPhotoNotFound), errors.Is(root, errs.ErrorBookingNotFound), errors.Is(root, errs.ErrorReviewNotFound):
		return http.StatusNotFound, message, appErr.ServiceErr, clientErr
	case errors.Is(root, errs.ErrorEmailAlreadyExists), errors.Is(root, errs.ErrorReviewAlreadyExists):
		return http.StatusConflict, message, appErr.ServiceErr, clientErr
	case errors.Is(root, errs.ErrorNotOwner):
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
		errors.Is(root, errs.ErrorTitleRequired),
		errors.Is(root, errs.ErrorAddressRequired),
		errors.Is(root, errs.ErrorAtLeastOneRateRequired),
		errors.Is(root, errs.ErrorFailedToParseMultipartForm),
		errors.Is(root, errs.ErrorModeMustBeListOrMap),
		errors.Is(root, errs.ErrorLatLngMustBeProvidedTogether),
		errors.Is(root, errs.ErrorLatMustBeInRange),
		errors.Is(root, errs.ErrorLngMustBeInRange),
		errors.Is(root, errs.ErrorRadiusMustBeNonNegative),
		errors.Is(root, errs.ErrorLatLngRequiredWhenRadiusProvided),
		errors.Is(root, errs.ErrorPriceMinLTEPriceMax),
		errors.Is(root, errs.ErrorMapModeListOnlyParams),
		errors.Is(root, errs.ErrorSwLatAndNeLatMustBeInRange),
		errors.Is(root, errs.ErrorSwLngAndNeLngMustBeInRange),
		errors.Is(root, errs.ErrorSwLatMustBeLessThanNeLat),
		errors.Is(root, errs.ErrorSwLngAndNeLngMustDiffer),
		errors.Is(root, errs.ErrorZoomOutOfRange),
		errors.Is(root, errs.ErrorStartAndEndMustBeProvidedTogether),
		errors.Is(root, errs.ErrorStartAtMustBeRFC3339),
		errors.Is(root, errs.ErrorEndAtMustBeRFC3339),
		errors.Is(root, errs.ErrorStartAtMustBeBeforeEndAt),
		errors.Is(root, errs.ErrorFieldIsRequired),
		errors.Is(root, errs.ErrorFieldMustBeNumber),
		errors.Is(root, errs.ErrorFieldMustBeInteger),
		errors.Is(root, errs.ErrorInvalidUserRole):
		return http.StatusBadRequest, message, appErr.ServiceErr, clientErr
	default:
		msg := "internal server error"
		return http.StatusInternalServerError, msg, appErr.ServiceErr, errors.New(msg)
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
