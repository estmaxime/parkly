package api_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/grpc/grpctest"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"

	"github.com/estmaxime/parkly/services/find-parking/internal/api"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/errs"
)

// fakeBookingPayment answers with ids for a window that starts at start, or with err.
type fakeBookingPayment struct {
	bookingpaymentv1.UnimplementedBookingPaymentServiceServer

	start time.Time
	ids   []string
	err   error
}

func (f fakeBookingPayment) GetBookedParkingIds(
	_ context.Context, req *bookingpaymentv1.GetBookedParkingIdsRequest,
) (*bookingpaymentv1.GetBookedParkingIdsResponse, error) {
	if f.err != nil || !req.GetStartTime().AsTime().Equal(f.start) || !req.GetEndTime().AsTime().Equal(f.start.Add(time.Hour)) {
		return nil, f.err
	}

	return &bookingpaymentv1.GetBookedParkingIdsResponse{ParkingIds: f.ids}, nil
}

func TestBookedParkingIDs(t *testing.T) {
	t.Parallel()

	booked := uuid.New()

	for name, tt := range map[string]struct {
		ids       []string
		err, want error
		wantIDs   []uuid.UUID
	}{
		"booked":        {ids: []string{booked.String()}, err: nil, want: nil, wantIDs: []uuid.UUID{booked}},
		"none":          {ids: nil, err: nil, want: nil, wantIDs: nil},
		"unavailable":   {ids: nil, err: status.Error(codes.Unavailable, "no"), want: errs.ErrorDependencyUnavailable, wantIDs: nil},
		"not allowed":   {ids: nil, err: status.Error(codes.PermissionDenied, "no"), want: errs.ErrorInternal, wantIDs: nil},
		"broken answer": {ids: []string{"42"}, err: nil, want: errs.ErrorInternal, wantIDs: nil},
	} {
		start := time.Date(2026, 12, 24, 9, 0, 0, 123456000, time.UTC)
		client := api.NewBookingPaymentClient(grpctest.Fake(t, auth.ServiceBookingPayment, auth.ServiceFindParking,
			&bookingpaymentv1.BookingPaymentService_ServiceDesc, fakeBookingPayment{
				UnimplementedBookingPaymentServiceServer: bookingpaymentv1.UnimplementedBookingPaymentServiceServer{},
				start:                                    start, ids: tt.ids, err: tt.err,
			}))

		ids, err := client.BookedParkingIDs(t.Context(), start, start.Add(time.Hour))
		if !slices.Equal(ids, tt.wantIDs) || !errors.Is(err, tt.want) {
			t.Errorf("%s: got %v, %v; want %v, %v", name, ids, err, tt.wantIDs, tt.want)
		}
	}
}
