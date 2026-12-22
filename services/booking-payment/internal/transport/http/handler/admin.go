package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/oapi"
)

// AdminListBookings implements GET /v1/admin/bookings. RequireRole(admin) runs before it.
func (h *Handler) AdminListBookings(
	ctx context.Context, request oapi.AdminListBookingsRequestObject,
) (oapi.AdminListBookingsResponseObject, error) {
	params := request.Params

	infos, err := h.bookings.ListAllBookings(ctx, filter(params), page(params.Limit, params.Offset))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.AdminListBookings200JSONResponse(toBookingList(infos)), nil
}

// filter returns the admin list's filter from its query parameters.
func filter(params oapi.AdminListBookingsParams) dto.BookingFilter {
	f := dto.BookingFilter{Status: nil, UserID: nil, ParkingID: nil}
	if params.Status != nil {
		status := entity.BookingStatus(*params.Status)
		f.Status = &status
	}

	if params.UserId != nil {
		userID := entity.UserID(*params.UserId)
		f.UserID = &userID
	}

	if params.ParkingId != nil {
		parkingID := entity.ParkingID(*params.ParkingId)
		f.ParkingID = &parkingID
	}

	return f
}
