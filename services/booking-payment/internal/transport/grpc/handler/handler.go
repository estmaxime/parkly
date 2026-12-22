// Package handler implements the booking-payment service's gRPC API, the
// generated bookingpaymentv1.BookingPaymentServiceServer, on top of the service
// layer.
package handler

import (
	"context"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"
)

// ActiveBookingService answers questions about active bookings.
type ActiveBookingService interface {
	HasActiveBooking(ctx context.Context, userID, parkingID uuid.UUID) (bool, error)
	BookedParkingIDs(ctx context.Context, start, end time.Time) ([]uuid.UUID, error)
}

// Handler answers other services' questions about bookings.
type Handler struct {
	bookingpaymentv1.UnimplementedBookingPaymentServiceServer

	bookings ActiveBookingService
}

var _ bookingpaymentv1.BookingPaymentServiceServer = (*Handler)(nil)

// New returns a Handler that reads bookings from bookings.
func New(bookings ActiveBookingService) *Handler {
	return &Handler{
		UnimplementedBookingPaymentServiceServer: bookingpaymentv1.UnimplementedBookingPaymentServiceServer{},
		bookings:                                 bookings,
	}
}

// HasActiveBooking reports whether the user has an active booking at the listing.
func (h *Handler) HasActiveBooking(
	ctx context.Context, req *bookingpaymentv1.HasActiveBookingRequest,
) (*bookingpaymentv1.HasActiveBookingResponse, error) {
	userID, err := sharedgrpc.ParseID("user_id", req.GetUserId())
	if err != nil {
		return nil, err
	}

	parkingID, err := sharedgrpc.ParseID("parking_id", req.GetParkingId())
	if err != nil {
		return nil, err
	}

	active, err := h.bookings.HasActiveBooking(ctx, userID, parkingID)
	if err != nil {
		return nil, err
	}

	return &bookingpaymentv1.HasActiveBookingResponse{Active: active}, nil
}

// GetBookedParkingIds returns the listings with an active booking in the window.
func (h *Handler) GetBookedParkingIds(
	ctx context.Context, req *bookingpaymentv1.GetBookedParkingIdsRequest,
) (*bookingpaymentv1.GetBookedParkingIdsResponse, error) {
	// CheckValid also fails for a missing timestamp.
	if req.GetStartTime().CheckValid() != nil || req.GetEndTime().CheckValid() != nil {
		return nil, status.Error(codes.InvalidArgument, "start_time and end_time are required")
	}

	start, end := req.GetStartTime().AsTime(), req.GetEndTime().AsTime()
	if end.Before(start) {
		return nil, status.Error(codes.InvalidArgument, "end_time must not be before start_time")
	}

	ids, err := h.bookings.BookedParkingIDs(ctx, start, end)
	if err != nil {
		return nil, err
	}

	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}

	return &bookingpaymentv1.GetBookedParkingIdsResponse{ParkingIds: out}, nil
}
