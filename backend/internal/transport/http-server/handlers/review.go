package handlers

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

func (h *ReviewHandler) CreateReview(c echo.Context) error {
	loggerWithUsecase(h.l, "CreateReview").Warn("endpoint not implemented")
	return c.JSON(http.StatusNotImplemented, response.NewErrorResponse(nil, "create review endpoint is not implemented yet"))
}

func (h *ReviewHandler) GetReviewByID(c echo.Context) error {
	loggerWithUsecase(h.l, "GetReviewByID").Warn("endpoint not implemented")
	return c.JSON(http.StatusNotImplemented, response.NewErrorResponse(nil, "get review by id endpoint is not implemented yet"))
}

func (h *ReviewHandler) GetReviewsByParkingID(c echo.Context) error {
	loggerWithUsecase(h.l, "GetReviewsByParkingID").Warn("endpoint not implemented")
	return c.JSON(http.StatusNotImplemented, response.NewErrorResponse(nil, "get reviews by parking endpoint is not implemented yet"))
}

func (h *ReviewHandler) DeleteReview(c echo.Context) error {
	loggerWithUsecase(h.l, "DeleteReview").Warn("endpoint not implemented")
	return c.JSON(http.StatusNotImplemented, response.NewErrorResponse(nil, "delete review endpoint is not implemented yet"))
}
