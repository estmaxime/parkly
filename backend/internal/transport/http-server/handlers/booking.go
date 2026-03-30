package handlers

import (
	"context"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"net/http"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type BookingService interface {
	CreateBooking(ctx context.Context, parkingID, userID uuid.UUID, startTime, endTime time.Time, totalPrice float64) (*aggregates.Booking, error)
	GetBookingByID(ctx context.Context, bookingID uuid.UUID) (*aggregates.Booking, error)
	GetBookingsByUserID(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregates.Booking, error)
	GetAllBookings(ctx context.Context, filter *appdto.BookingFilter, limit, offset uint64) ([]*aggregates.Booking, error)
	DeleteBooking(ctx context.Context, bookingID uuid.UUID) error
	ChangeBookingStatus(ctx context.Context, bookingID uuid.UUID, status string) error
}

type BookingHandler struct {
	service BookingService
	l       *zap.Logger
}

func NewBookingHandler(service BookingService, l *zap.Logger) *BookingHandler {
	return &BookingHandler{service: service, l: l}
}

func (h *BookingHandler) CreateBooking(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateBooking")

	var req request.CreateBooking
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid create booking request")
	}
	if err := c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid create booking request")
	}

	parkingID, err := uuid.Parse(req.ParkingID)
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return badRequest(c, logging, err, "invalid user_id")
	}
	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		return badRequest(c, logging, err, "invalid start_time, expected RFC3339")
	}
	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		return badRequest(c, logging, err, "invalid end_time, expected RFC3339")
	}

	booking, err := h.service.CreateBooking(c.Request().Context(), parkingID, userID, startTime, endTime, req.TotalPrice)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("booking created", zap.String("booking_id", booking.ID.String()))
	return c.JSON(http.StatusCreated, response.NewOkResponse("booking created", response.BookingFromEntity(booking)))
}

func (h *BookingHandler) GetBookingByID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetBookingByID")

	bookingID, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid booking id")
	}

	booking, err := h.service.GetBookingByID(c.Request().Context(), bookingID)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("booking fetched", zap.String("booking_id", bookingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("booking fetched", response.BookingFromEntity(booking)))
}

func (h *BookingHandler) GetBookingsByUserID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetBookingsByUserID")

	userID, err := parseUUIDParam(c, "user_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid user id")
	}

	var q request.GetBookingsByUser
	if err = c.Bind(&q); err != nil {
		return badRequest(c, logging, err, "invalid bookings query")
	}

	bookings, err := h.service.GetBookingsByUserID(c.Request().Context(), userID, q.Limit, q.Offset)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("user bookings fetched", zap.String("user_id", userID.String()), zap.Int("count", len(bookings)))
	return c.JSON(http.StatusOK, response.NewOkResponse("bookings fetched", response.BookingsFromEntities(bookings)))
}

func (h *BookingHandler) GetAllBookings(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetAllBookings")

	var q request.GetAllBookings
	if err := c.Bind(&q); err != nil {
		return badRequest(c, logging, err, "invalid bookings query")
	}

	bookings, err := h.service.GetAllBookings(c.Request().Context(), nil, q.Limit, q.Offset)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("all bookings fetched", zap.Int("count", len(bookings)))
	return c.JSON(http.StatusOK, response.NewOkResponse("all bookings fetched", response.BookingsFromEntities(bookings)))
}

func (h *BookingHandler) DeleteBooking(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteBooking")

	bookingID, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid booking id")
	}

	if err = h.service.DeleteBooking(c.Request().Context(), bookingID); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("booking deleted", zap.String("booking_id", bookingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("booking deleted", nil))
}

func (h *BookingHandler) CancelBooking(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CancelBooking")

	bookingID, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid booking id")
	}

	if err = h.service.ChangeBookingStatus(c.Request().Context(), bookingID, string(entities.BookingStatusCancelled)); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("booking cancelled", zap.String("booking_id", bookingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("booking cancelled", nil))
}

func (h *BookingHandler) ChangeBookingStatus(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ChangeBookingStatus")

	bookingID, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid booking id")
	}

	var req request.ChangeBookingStatus
	if err = c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid booking status request")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid booking status request")
	}

	if err = h.service.ChangeBookingStatus(c.Request().Context(), bookingID, req.Status); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("booking status changed", zap.String("booking_id", bookingID.String()), zap.String("status", req.Status))
	return c.JSON(http.StatusOK, response.NewOkResponse("booking status changed", nil))
}
