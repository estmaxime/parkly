package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/oapi"
)

// CreateBooking implements POST /v1/bookings.
func (h *Handler) CreateBooking(
	ctx context.Context, request oapi.CreateBookingRequestObject,
) (oapi.CreateBookingResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	body := request.Body

	info, err := h.bookings.CreateBooking(ctx, userID, body.ParkingId, body.StartTime, body.EndTime)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.CreateBooking201JSONResponse(toBooking(info)), nil
}

// ListParkingBookings implements GET /v1/bookings?parking_id=.
func (h *Handler) ListParkingBookings(
	ctx context.Context, request oapi.ListParkingBookingsRequestObject,
) (oapi.ListParkingBookingsResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	params := request.Params

	infos, err := h.bookings.ListParkingBookings(ctx, params.ParkingId, c, page(params.Limit, params.Offset))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.ListParkingBookings200JSONResponse(toBookingList(infos)), nil
}

// ListMyBookings implements GET /v1/bookings/mine.
func (h *Handler) ListMyBookings(
	ctx context.Context, request oapi.ListMyBookingsRequestObject,
) (oapi.ListMyBookingsResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	infos, err := h.bookings.ListMyBookings(ctx, userID, page(request.Params.Limit, request.Params.Offset))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.ListMyBookings200JSONResponse(toBookingList(infos)), nil
}

// GetBooking implements GET /v1/bookings/{booking_id}.
func (h *Handler) GetBooking(
	ctx context.Context, request oapi.GetBookingRequestObject,
) (oapi.GetBookingResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	info, err := h.bookings.GetBooking(ctx, request.BookingId, c)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.GetBooking200JSONResponse(toBooking(info)), nil
}

// DeleteBooking implements DELETE /v1/bookings/{booking_id}.
func (h *Handler) DeleteBooking(
	ctx context.Context, request oapi.DeleteBookingRequestObject,
) (oapi.DeleteBookingResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	err = h.bookings.DeleteBooking(ctx, request.BookingId, c)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.DeleteBooking204Response{}, nil
}

// CancelBooking implements POST /v1/bookings/{booking_id}/cancel.
func (h *Handler) CancelBooking(
	ctx context.Context, request oapi.CancelBookingRequestObject,
) (oapi.CancelBookingResponseObject, error) {
	booking, err := h.changeStatus(ctx, request.BookingId, service.BookingActionCancel)
	if err != nil {
		return nil, err
	}

	return oapi.CancelBooking200JSONResponse{BookingAfterStatusChangeJSONResponse: booking}, nil
}

// ConfirmBooking implements POST /v1/bookings/{booking_id}/confirm.
func (h *Handler) ConfirmBooking(
	ctx context.Context, request oapi.ConfirmBookingRequestObject,
) (oapi.ConfirmBookingResponseObject, error) {
	booking, err := h.changeStatus(ctx, request.BookingId, service.BookingActionConfirm)
	if err != nil {
		return nil, err
	}

	return oapi.ConfirmBooking200JSONResponse{BookingAfterStatusChangeJSONResponse: booking}, nil
}

// RejectBooking implements POST /v1/bookings/{booking_id}/reject.
func (h *Handler) RejectBooking(
	ctx context.Context, request oapi.RejectBookingRequestObject,
) (oapi.RejectBookingResponseObject, error) {
	booking, err := h.changeStatus(ctx, request.BookingId, service.BookingActionReject)
	if err != nil {
		return nil, err
	}

	return oapi.RejectBooking200JSONResponse{BookingAfterStatusChangeJSONResponse: booking}, nil
}

// CompleteBooking implements POST /v1/bookings/{booking_id}/complete.
func (h *Handler) CompleteBooking(
	ctx context.Context, request oapi.CompleteBookingRequestObject,
) (oapi.CompleteBookingResponseObject, error) {
	booking, err := h.changeStatus(ctx, request.BookingId, service.BookingActionComplete)
	if err != nil {
		return nil, err
	}

	return oapi.CompleteBooking200JSONResponse{BookingAfterStatusChangeJSONResponse: booking}, nil
}

// changeStatus runs one of the four status actions for the caller.
func (h *Handler) changeStatus(
	ctx context.Context, bookingID oapi.BookingID, action service.BookingAction,
) (oapi.BookingAfterStatusChangeJSONResponse, error) {
	c, err := caller(ctx)
	if err != nil {
		return oapi.BookingAfterStatusChangeJSONResponse{}, err
	}

	info, err := h.bookings.ChangeBookingStatus(ctx, bookingID, action, c)
	if err != nil {
		return oapi.BookingAfterStatusChangeJSONResponse{}, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.BookingAfterStatusChangeJSONResponse(toBooking(info)), nil
}
