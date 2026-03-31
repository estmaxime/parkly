package handler

import (
	"net/http"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// TODO

type ReviewService interface {
}

type ReviewHandler struct {
	service ReviewService
	l       *zap.Logger
}

func NewReviewHandler(service ReviewService, logger *zap.Logger) *ReviewHandler {
	return &ReviewHandler{
		service: service,
		l:       logger,
	}
}

// CreateReview godoc
//
//	@Summary		Create review
//	@Description	Creates a review for a parking listing (not implemented yet).
//	@Tags			Reviews
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Success		501	{object}	response.APIErrorResponse	"Not implemented"
//	@Router			/reviews [post]
func (h *ReviewHandler) CreateReview(c echo.Context) error {
	loggerWithUsecase(h.l, "CreateReview").Warn("endpoint not implemented")
	return c.JSON(http.StatusNotImplemented, response.NewErrorResponse(nil, "create review endpoint is not implemented yet"))
}

// GetReviewByID godoc
//
//	@Summary		Get review by ID
//	@Description	Returns a review by ID (not implemented yet).
//	@Tags			Reviews
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string	true	"Review ID (UUID)"
//	@Success		501	{object}	response.APIErrorResponse	"Not implemented"
//	@Router			/reviews/{id} [get]
func (h *ReviewHandler) GetReviewByID(c echo.Context) error {
	loggerWithUsecase(h.l, "GetReviewByID").Warn("endpoint not implemented")
	return c.JSON(http.StatusNotImplemented, response.NewErrorResponse(nil, "get review by id endpoint is not implemented yet"))
}

// GetReviewsByParkingID godoc
//
//	@Summary		List parking reviews
//	@Description	Returns reviews for parking ID (not implemented yet).
//	@Tags			Reviews
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string	true	"Parking ID (UUID)"
//	@Success		501			{object}	response.APIErrorResponse	"Not implemented"
//	@Router			/reviews/parking/{parking_id} [get]
func (h *ReviewHandler) GetReviewsByParkingID(c echo.Context) error {
	loggerWithUsecase(h.l, "GetReviewsByParkingID").Warn("endpoint not implemented")
	return c.JSON(http.StatusNotImplemented, response.NewErrorResponse(nil, "get reviews by parking endpoint is not implemented yet"))
}

// DeleteReview godoc
//
//	@Summary		Delete review
//	@Description	Deletes a review by ID (not implemented yet).
//	@Tags			Reviews
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string	true	"Review ID (UUID)"
//	@Success		501	{object}	response.APIErrorResponse	"Not implemented"
//	@Router			/reviews/{id} [delete]
func (h *ReviewHandler) DeleteReview(c echo.Context) error {
	loggerWithUsecase(h.l, "DeleteReview").Warn("endpoint not implemented")
	return c.JSON(http.StatusNotImplemented, response.NewErrorResponse(nil, "delete review endpoint is not implemented yet"))
}
