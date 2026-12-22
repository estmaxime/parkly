package api_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/grpc/grpctest"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"
	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/parking-operation/internal/api"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
)

type errorCase struct {
	code codes.Code
	want error
}

// errorCases are the errors a client returns for a call's status.
func errorCases() []errorCase {
	return []errorCase{
		{code: codes.OK, want: nil},
		{code: codes.Unavailable, want: errs.ErrorDependencyUnavailable},
		{code: codes.PermissionDenied, want: errs.ErrorInternal},
	}
}

type fakeBookingPayment struct {
	bookingpaymentv1.UnimplementedBookingPaymentServiceServer

	userID, parkingID uuid.UUID
	code              codes.Code
}

func (f fakeBookingPayment) HasActiveBooking(
	_ context.Context, req *bookingpaymentv1.HasActiveBookingRequest,
) (*bookingpaymentv1.HasActiveBookingResponse, error) {
	if f.code != codes.OK {
		return nil, status.Error(f.code, "no")
	}

	asked := req.GetUserId() == f.userID.String() && req.GetParkingId() == f.parkingID.String()

	return &bookingpaymentv1.HasActiveBookingResponse{Active: asked}, nil
}

func TestBookingPaymentClient(t *testing.T) {
	t.Parallel()

	for _, tt := range errorCases() {
		fake := fakeBookingPayment{
			UnimplementedBookingPaymentServiceServer: bookingpaymentv1.UnimplementedBookingPaymentServiceServer{},
			userID:                                   uuid.New(), parkingID: uuid.New(), code: tt.code,
		}
		client := api.NewBookingPaymentClient(grpctest.Fake(t, auth.ServiceBookingPayment, auth.ServiceParkingOperation,
			&bookingpaymentv1.BookingPaymentService_ServiceDesc, fake))

		active, err := client.HasActiveBooking(t.Context(), fake.userID, fake.parkingID)
		if !errors.Is(err, tt.want) || active != (tt.want == nil) {
			t.Errorf("%s: got %v, %v; want error %v", tt.code, active, err, tt.want)
		}
	}
}

type fakeUsers struct {
	userv1.UnimplementedUserServiceServer

	userID uuid.UUID
	code   codes.Code
}

func (f fakeUsers) UserExists(_ context.Context, req *userv1.UserExistsRequest) (*userv1.UserExistsResponse, error) {
	if f.code != codes.OK {
		return nil, status.Error(f.code, "no")
	}

	return &userv1.UserExistsResponse{Exists: req.GetUserId() == f.userID.String()}, nil
}

func TestUserClient(t *testing.T) {
	t.Parallel()

	for _, tt := range errorCases() {
		fake := fakeUsers{UnimplementedUserServiceServer: userv1.UnimplementedUserServiceServer{}, userID: uuid.New(), code: tt.code}
		client := api.NewUserClient(grpctest.Fake(t, auth.ServiceUser, auth.ServiceParkingOperation, &userv1.UserService_ServiceDesc, fake))

		exists, err := client.UserExists(t.Context(), fake.userID)
		if !errors.Is(err, tt.want) || exists != (tt.want == nil) {
			t.Errorf("%s: got %v, %v; want error %v", tt.code, exists, err, tt.want)
		}
	}
}
