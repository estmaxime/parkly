package handler

import (
	"context"
	"net/http"
	"time"

	appdto "github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/request"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/response"
	"github.com/estmaxime/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type BookingService interface {
	CreateBooking(ctx context.Context, parkingID, userID uuid.UUID, startTime, endTime time.Time) (*appdto.BookingInfo, error)
	GetBookingByID(ctx context.Context, bookingID, callerID uuid.UUID) (*appdto.BookingInfo, error)
	GetBookingsByUserID(ctx context.Context, userID, callerID uuid.UUID, limit, offset uint64) ([]*appdto.BookingInfo, error)
	GetBookingsByParkingID(ctx context.Context, parkingID uuid.UUID, callerID uuid.UUID, callerRole string, limit, offset uint64) ([]*appdto.BookingInfo, error)
	GetAllBookings(ctx context.Context, filter *appdto.BookingFilter, limit, offset uint64) ([]*appdto.BookingInfo, error)
	DeleteBooking(ctx context.Context, bookingID uuid.UUID, callerID uuid.UUID, callerRole string) error
	ChangeBookingStatus(ctx context.Context, bookingID uuid.UUID, status string, callerID uuid.UUID, callerRole string) error
}

type BookingHandler struct {
	service BookingService
	l       *zap.Logger
}

func NewBookingHandler(service BookingService, l *zap.Logger) *BookingHandler {
	return &BookingHandler{service: service, l: l}
}

// CreateBooking godoc
//
//	@Summary		Create booking
//	@Description	Creates a pending booking for a parking spot.
//	@Description	The price is computed from the listing's rates; total_price in the request is ignored.
//	@Description	A booking shorter than the listing's minimum duration is rejected with 400.
//	@Tags			Bookings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			request	body		request.CreateBooking		true	"Create booking payload"
//	@Success		201		{object}	response.Response{attached=response.Booking}	"Created"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		404		{object}	response.APIErrorResponse	"Parking not found"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/bookings [post]
func (h *BookingHandler) CreateBooking(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateBooking")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	var req request.CreateBooking
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid create booking request")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}

	parkingID, err := uuid.Parse(req.ParkingID)
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		return badRequest(c, logging, err, "invalid start_time, expected RFC3339 format")
	}

	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		return badRequest(c, logging, err, "invalid end_time, expected RFC3339 format")
	}

	info, err := h.service.CreateBooking(c.Request().Context(), parkingID, userID, startTime, endTime)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("booking created", zap.String("booking_id", info.Booking.ID.String()))
	return c.JSON(http.StatusCreated, response.NewOkResponse("booking created", response.BookingFromInfo(info)))
}

// GetBookingByID godoc
//
//	@Summary		Get booking by ID
//	@Description	Returns booking details by booking ID, including parking coordinates.
//	@Description	The parking entry code is included only for the driver who made the booking, and only while it is active.
//	@Tags			Bookings
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string					true	"Booking ID (UUID)"
//	@Success		200	{object}	response.Response{attached=response.Booking}	"Booking fetched"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403	{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/bookings/{id} [get]
func (h *BookingHandler) GetBookingByID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetBookingByID")

	callerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}
	callerRole, _ := utils.GetUserRole(c.Request().Context())

	var req request.GetBooking
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid booking id")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	bookingID, _ := uuid.Parse(req.ID)

	info, err := h.service.GetBookingByID(c.Request().Context(), bookingID, callerID)
	if err != nil {
		return handleError(c, err, logging)
	}

	if callerRole != string(entity.AdminRole) && info.Booking.UserID.UUID() != callerID {
		return forbiddenNotOwner(c, logging, "you do not own this booking")
	}

	logging.Info("booking fetched", zap.String("booking_id", bookingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("booking fetched", response.BookingFromInfo(info)))
}

// GetBookingsByUserID godoc
//
//	@Summary		List user bookings
//	@Description	Returns paginated bookings for a user, including parking coordinates.
//	@Description	The parking entry code is included only for the driver who made the booking, and only while it is active.
//	@Tags			Bookings
//	@Produce		json
//	@Security		parkly_access
//	@Param			user_id	path		string					true	"User ID (UUID)"
//	@Param			limit	query		integer					false	"Page size"
//	@Param			offset	query		integer					false	"Page offset"
//	@Success		200		{object}	response.Response{attached=[]response.Booking}	"Bookings fetched"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403		{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/bookings/user/{user_id} [get]
func (h *BookingHandler) GetBookingsByUserID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetBookingsByUserID")

	callerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}
	callerRole, _ := utils.GetUserRole(c.Request().Context())

	var req request.GetBookingsByUser
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	userID, _ := uuid.Parse(req.UserID)

	if callerRole != string(entity.AdminRole) && callerID != userID {
		return forbiddenNotOwner(c, logging, "you can only list your own bookings")
	}

	limit := req.Limit
	if limit == 0 {
		limit = 20
	}

	infos, err := h.service.GetBookingsByUserID(c.Request().Context(), userID, callerID, limit, req.Offset)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("user bookings fetched", zap.String("user_id", req.UserID), zap.Int("count", len(infos)))
	return c.JSON(http.StatusOK, response.NewOkResponse("bookings fetched", response.BookingsFromInfos(infos)))
}

// GetBookingsByParkingID godoc
//
//	@Summary		List bookings by parking
//	@Description	Returns paginated bookings for a specific parking listing (parking owner or admin only).
//	@Tags			Bookings
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			limit		query		integer					false	"Page size"
//	@Param			offset		query		integer					false	"Page offset"
//	@Success		200			{object}	response.Response{attached=[]response.Booking}	"Bookings fetched"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/bookings/parking/{parking_id} [get]
func (h *BookingHandler) GetBookingsByParkingID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetBookingsByParkingID")

	callerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}
	callerRole, _ := utils.GetUserRole(c.Request().Context())

	var req request.GetBookingsByParking
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)

	limit := req.Limit
	if limit == 0 {
		limit = 20
	}

	infos, err := h.service.GetBookingsByParkingID(c.Request().Context(), parkingID, callerID, callerRole, limit, req.Offset)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("parking bookings fetched", zap.String("parking_id", req.ParkingID), zap.Int("count", len(infos)))
	return c.JSON(http.StatusOK, response.NewOkResponse("bookings fetched", response.BookingsFromInfos(infos)))
}

// GetAllBookings godoc
//
//	@Summary		List all bookings (admin)
//	@Description	Returns paginated bookings across all users, including parking coordinates. Entry codes are not included.
//	@Tags			Bookings
//	@Produce		json
//	@Security		parkly_access
//	@Param			limit	query		integer					false	"Page size"
//	@Param			offset	query		integer					false	"Page offset"
//	@Success		200		{object}	response.Response{attached=[]response.Booking}	"All bookings fetched"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403		{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/admin/bookings [get]
func (h *BookingHandler) GetAllBookings(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetAllBookings")

	var q request.GetAllBookings
	if err := c.Bind(&q); err != nil {
		return badRequest(c, logging, err, "invalid query params")
	}
	if err := c.Validate(&q); err != nil {
		return validationError(c, logging, err)
	}

	limit := q.Limit
	if limit == 0 {
		limit = 50
	}

	infos, err := h.service.GetAllBookings(c.Request().Context(), nil, limit, q.Offset)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("all bookings fetched", zap.Int("count", len(infos)))
	return c.JSON(http.StatusOK, response.NewOkResponse("all bookings fetched", response.BookingsFromInfos(infos)))
}

// DeleteBooking godoc
//
//	@Summary		Delete booking
//	@Description	Deletes booking by ID. Only the booking owner or admin may delete.
//	@Tags			Bookings
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string					true	"Booking ID (UUID)"
//	@Success		200	{object}	response.Response		"Booking deleted"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403	{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/bookings/{id} [delete]
func (h *BookingHandler) DeleteBooking(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteBooking")

	callerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}
	callerRole, _ := utils.GetUserRole(c.Request().Context())

	var req request.DeleteBooking
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid booking id")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	bookingID, _ := uuid.Parse(req.ID)

	if err := h.service.DeleteBooking(c.Request().Context(), bookingID, callerID, callerRole); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("booking deleted", zap.String("booking_id", bookingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("booking deleted", nil))
}

// CancelBooking godoc
//
//	@Summary		Cancel booking
//	@Description	Cancels booking by setting status to cancelled. Only the booking owner or admin may cancel.
//	@Tags			Bookings
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string					true	"Booking ID (UUID)"
//	@Success		200	{object}	response.Response		"Booking cancelled"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403	{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/bookings/{id}/cancel [patch]
func (h *BookingHandler) CancelBooking(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CancelBooking")

	callerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}
	callerRole, _ := utils.GetUserRole(c.Request().Context())

	var req request.CancelBooking
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid booking id")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	bookingID, _ := uuid.Parse(req.ID)

	if err := h.service.ChangeBookingStatus(c.Request().Context(), bookingID, string(entity.BookingStatusCancelled), callerID, callerRole); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("booking cancelled", zap.String("booking_id", bookingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("booking cancelled", nil))
}

// ChangeBookingStatus godoc
//
//	@Summary		Change booking status
//	@Description	Updates booking status. Cancelling requires booking ownership; confirming/rejecting requires parking ownership; completing requires admin.
//	@Tags			Bookings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			id		path		string						true	"Booking ID (UUID)"
//	@Param			request	body		request.ChangeBookingStatus	true	"Change status payload"
//	@Success		200		{object}	response.Response			"Booking status changed"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403		{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404		{object}	response.APIErrorResponse	"Not found"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/bookings/{id}/status [patch]
func (h *BookingHandler) ChangeBookingStatus(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ChangeBookingStatus")

	callerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}
	callerRole, _ := utils.GetUserRole(c.Request().Context())

	var req request.ChangeBookingStatus
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid booking status request")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	bookingID, _ := uuid.Parse(req.ID)

	if err := h.service.ChangeBookingStatus(c.Request().Context(), bookingID, req.Status, callerID, callerRole); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("booking status changed", zap.String("booking_id", req.ID), zap.String("status", req.Status))
	return c.JSON(http.StatusOK, response.NewOkResponse("booking status changed", nil))
}
