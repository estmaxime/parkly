package server_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/grpc/grpctest"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/grpc/handler"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/grpc/server"
	grpcmocks "github.com/estmaxime/parkly/services/booking-payment/mocks/grpc"
)

var errDB = errors.New("connection refused 10.0.0.7")

// newClient serves the real gRPC API over a mocked service and returns a client
// that calls it as caller.
func newClient(
	t *testing.T, caller auth.Service,
) (bookingpaymentv1.BookingPaymentServiceClient, *grpcmocks.MockActiveBookingService) {
	t.Helper()

	bookings := grpcmocks.NewMockActiveBookingService(gomock.NewController(t))
	signer, verifier := grpctest.Keys(t, auth.ServiceBookingPayment, caller)

	srv, err := server.New(sharedgrpc.ServerConfig{Host: "127.0.0.1", Port: "0"}, zap.NewNop(), verifier, handler.New(bookings))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	conn := grpctest.Connect(t, srv, auth.ServiceBookingPayment, signer)

	return bookingpaymentv1.NewBookingPaymentServiceClient(conn), bookings
}

func TestHasActiveBooking(t *testing.T) {
	t.Parallel()

	client, bookings := newClient(t, auth.ServiceParkingOperation)
	userID, parkingID := uuid.New(), uuid.New()
	req := &bookingpaymentv1.HasActiveBookingRequest{UserId: userID.String(), ParkingId: parkingID.String()}

	bookings.EXPECT().HasActiveBooking(gomock.Any(), userID, parkingID).Return(true, nil)

	if resp, err := client.HasActiveBooking(t.Context(), req); err != nil || !resp.GetActive() {
		t.Errorf("HasActiveBooking = %v, %v", resp.GetActive(), err)
	}

	bookings.EXPECT().HasActiveBooking(gomock.Any(), userID, parkingID).Return(false, errs.ErrInternal("unexpected", errDB))

	if _, err := client.HasActiveBooking(t.Context(), req); status.Code(err) != codes.Internal ||
		status.Convert(err).Message() != "internal error" {
		t.Errorf("got %v, want Internal without the cause", err)
	}
}

func TestGetBookedParkingIds(t *testing.T) {
	t.Parallel()

	client, bookings := newClient(t, auth.ServiceFindParking)
	start := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	want := []uuid.UUID{uuid.New(), uuid.New()}

	bookings.EXPECT().BookedParkingIDs(gomock.Any(), start, start.Add(time.Hour)).Return(want, nil)

	resp, err := client.GetBookedParkingIds(t.Context(), &bookingpaymentv1.GetBookedParkingIdsRequest{
		StartTime: timestamppb.New(start), EndTime: timestamppb.New(start.Add(time.Hour)),
	})
	if err != nil || !slices.Equal(resp.GetParkingIds(), []string{want[0].String(), want[1].String()}) {
		t.Errorf("GetBookedParkingIds = %v, %v", resp.GetParkingIds(), err)
	}

	for name, req := range map[string]*bookingpaymentv1.GetBookedParkingIdsRequest{
		"no end":           {StartTime: timestamppb.New(start), EndTime: nil},
		"no start":         {StartTime: nil, EndTime: timestamppb.New(start)},
		"end before start": {StartTime: timestamppb.New(start), EndTime: timestamppb.New(start.Add(-time.Second))},
	} {
		if _, err := client.GetBookedParkingIds(t.Context(), req); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%s: got %v, want InvalidArgument", name, err)
		}
	}
}

// TestAccess pins who may call what, as bookpay_service.proto says.
func TestAccess(t *testing.T) {
	t.Parallel()

	// An allowed call gets as far as the empty request: InvalidArgument.
	const allowed, denied = codes.InvalidArgument, codes.PermissionDenied

	for caller, want := range map[auth.Service][2]codes.Code{
		auth.ServiceParkingOperation: {allowed, denied},
		auth.ServiceFindParking:      {denied, allowed},
		auth.ServiceUser:             {denied, denied},
		auth.ServiceChatting:         {denied, denied},
		auth.ServiceBookingPayment:   {denied, denied},
	} {
		client, _ := newClient(t, caller)

		_, activeErr := client.HasActiveBooking(t.Context(), &bookingpaymentv1.HasActiveBookingRequest{UserId: "", ParkingId: ""})
		_, bookedErr := client.GetBookedParkingIds(t.Context(),
			&bookingpaymentv1.GetBookedParkingIdsRequest{StartTime: nil, EndTime: nil})

		if got := [2]codes.Code{status.Code(activeErr), status.Code(bookedErr)}; got != want {
			t.Errorf("%s: HasActiveBooking, GetBookedParkingIds = %v, want %v", caller, got, want)
		}
	}
}
