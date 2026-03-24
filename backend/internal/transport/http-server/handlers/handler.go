package handlers

import (
	"errors"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"net/http"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// TODO: remake error handling in handlers

func handleError(c echo.Context, err error, l *zap.Logger) error {
	status, message := mapError(err)
	if status >= http.StatusInternalServerError && l != nil {
		l.Error("http handler error", zap.Error(err))
	}
	return c.JSON(status, response.NewErrorResponse(err, message))
}

func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, errs.ErrorParkingPhotoNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, errs.ErrorParkingNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, errs.ErrorNotOwner):
		return http.StatusForbidden, err.Error()
	case errors.Is(err, errs.ErrorMaxPhotosReached):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrorPhotoNotBelonging):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrorPriceNotPositive):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrorMissingRequiredFields):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrorEntryCodeRequired):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}
