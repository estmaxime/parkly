// Package api holds this service's clients of the other services, one file per
// service.
package api

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"

	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
)

// BookingPaymentClient asks booking-payment about bookings over gRPC.
type BookingPaymentClient struct {
	client bookingpaymentv1.BookingPaymentServiceClient
}

var _ service.BookingPaymentService = (*BookingPaymentClient)(nil)

// NewBookingPaymentClient returns a client on conn, a connection to booking-payment.
func NewBookingPaymentClient(conn grpc.ClientConnInterface) *BookingPaymentClient {
	return &BookingPaymentClient{client: bookingpaymentv1.NewBookingPaymentServiceClient(conn)}
}

// HasActiveBooking reports whether the driver has an active booking at the listing.
func (c *BookingPaymentClient) HasActiveBooking(ctx context.Context, userID, parkingID uuid.UUID) (bool, error) {
	resp, err := c.client.HasActiveBooking(ctx, &bookingpaymentv1.HasActiveBookingRequest{
		UserId:    userID.String(),
		ParkingId: parkingID.String(),
	})
	if err != nil {
		return false, callError("bookings can't be checked right now; try again later",
			"booking-payment: check active booking at parking "+parkingID.String(), err)
	}

	return resp.GetActive(), nil
}
