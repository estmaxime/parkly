package handlers

import (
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
	return nil
}

func (h *ReviewHandler) GetReviewByID(c echo.Context) error {
	return nil
}

func (h *ReviewHandler) GetReviewsByParkingID(c echo.Context) error {
	return nil
}

func (h *ReviewHandler) DeleteReview(c echo.Context) error {
	return nil
}
