// Package api holds this service's clients of the other services, one file per
// service.
package api

import (
	"context"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"

	"github.com/estmaxime/parkly/services/find-parking/internal/service"
)

const (
	unavailableMessage = "Searching by time window is unavailable right now. " +
		"Search without start_time and end_time, or try again later."
	bookedParkingsCall = "booking-payment: read booked parkings"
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

// BookedParkingIDs returns the listings with an active booking that overlaps
// [start, end), or, when start equals end, that covers that moment.
func (c *BookingPaymentClient) BookedParkingIDs(ctx context.Context, start, end time.Time) ([]uuid.UUID, error) {
	resp, err := c.client.GetBookedParkingIds(ctx, &bookingpaymentv1.GetBookedParkingIdsRequest{
		StartTime: timestamppb.New(start),
		EndTime:   timestamppb.New(end),
	})
	if err != nil {
		return nil, callError(unavailableMessage, bookedParkingsCall, err)
	}

	ids := make([]uuid.UUID, len(resp.GetParkingIds()))

	for i, raw := range resp.GetParkingIds() {
		if ids[i], err = uuid.Parse(raw); err != nil {
			return nil, callError("", bookedParkingsCall, err)
		}
	}

	return ids, nil
}
