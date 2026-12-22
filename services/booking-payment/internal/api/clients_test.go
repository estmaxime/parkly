package api_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/grpc/grpctest"

	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"
	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/booking-payment/internal/api"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
)

var errNo = status.Error(codes.PermissionDenied, "no")

func ptr[T any](v T) *T { return &v }

type fakeParkingOperation struct {
	parkingoperationv1.UnimplementedParkingOperationServiceServer

	parking *parkingoperationv1.Parking
	err     error
}

func (f fakeParkingOperation) GetParking(
	context.Context, *parkingoperationv1.GetParkingRequest,
) (*parkingoperationv1.GetParkingResponse, error) {
	if f.err != nil {
		return nil, f.err
	}

	return &parkingoperationv1.GetParkingResponse{Parking: f.parking}, nil
}

func parkingClient(t *testing.T, parking *parkingoperationv1.Parking, err error) *api.ParkingOperationClient {
	t.Helper()

	return api.NewParkingOperationClient(grpctest.Fake(t, auth.ServiceParkingOperation, auth.ServiceBookingPayment,
		&parkingoperationv1.ParkingOperationService_ServiceDesc, fakeParkingOperation{
			UnimplementedParkingOperationServiceServer: parkingoperationv1.UnimplementedParkingOperationServiceServer{},
			parking: parking, err: err,
		}))
}

func TestParkingOperationClient_GetParking(t *testing.T) {
	t.Parallel()

	id, ownerID := uuid.New(), uuid.New()

	tests := []struct {
		name string
		in   *parkingoperationv1.Parking
		want *dto.Parking
	}{
		{
			name: "every field",
			in: &parkingoperationv1.Parking{
				Id: id.String(), OwnerId: ownerID.String(), Title: "Garage",
				Location: &parkingoperationv1.Location{Address: "1 Main St", Latitude: 48.1486, Longitude: 17.1077},
				Rate: &parkingoperationv1.ParkingRate{
					HourlyRateCents: ptr(int64(115)), DailyRateCents: ptr(int64(0)), MinimumBookingDurationHours: 2,
				},
				EntryCode: ptr("1234#"),
			},
			want: &dto.Parking{
				ID: id, OwnerID: ownerID, Title: "Garage",
				Location:  &dto.ParkingLocation{Address: "1 Main St", Latitude: 48.1486, Longitude: 17.1077},
				Rate:      dto.ParkingRate{HourlyRate: ptr(1.15), DailyRate: ptr(0.0), MinimumBookingDurationHours: 2},
				EntryCode: ptr("1234#"),
			},
		},
		{
			name: "unset fields stay nil",
			in: &parkingoperationv1.Parking{
				Id: id.String(), OwnerId: ownerID.String(), Title: "Garage", Location: nil,
				Rate:      &parkingoperationv1.ParkingRate{HourlyRateCents: nil, DailyRateCents: nil, MinimumBookingDurationHours: 1},
				EntryCode: nil,
			},
			want: &dto.Parking{
				ID: id, OwnerID: ownerID, Title: "Garage", Location: nil,
				Rate: dto.ParkingRate{HourlyRate: nil, DailyRate: nil, MinimumBookingDurationHours: 1}, EntryCode: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := parkingClient(t, tt.in, nil).GetParking(t.Context(), id)
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetParking = %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}
}

func TestParkingOperationClient_Errors(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct {
		err  error
		want error
	}{
		"unknown listing": {err: status.Error(codes.NotFound, "no"), want: errs.ErrorParkingNotFound},
		"unavailable":     {err: status.Error(codes.Unavailable, "no"), want: errs.ErrorDependencyUnavailable},
		"not allowed":     {err: errNo, want: errs.ErrorInternal},
		"broken answer":   {err: nil, want: errs.ErrorInternal}, // no listing in it
	} {
		if _, err := parkingClient(t, nil, tt.err).GetParking(t.Context(), uuid.New()); !errors.Is(err, tt.want) {
			t.Errorf("%s: got %v, want %v", name, err, tt.want)
		}
	}
}

type fakeUsers struct {
	userv1.UnimplementedUserServiceServer

	err error
}

func (f fakeUsers) GetEmail(context.Context, *userv1.GetEmailRequest) (*userv1.GetEmailResponse, error) {
	if f.err != nil {
		return nil, f.err
	}

	return &userv1.GetEmailResponse{Email: "ada@example.com"}, nil
}

func TestUserClient_GetEmail(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct {
		err, want error
		email     string
	}{
		"known":       {err: nil, want: nil, email: "ada@example.com"},
		"unavailable": {err: status.Error(codes.Unavailable, "no"), want: errs.ErrorDependencyUnavailable, email: ""},
		"not allowed": {err: errNo, want: errs.ErrorInternal, email: ""},
	} {
		client := api.NewUserClient(grpctest.Fake(t, auth.ServiceUser, auth.ServiceBookingPayment, &userv1.UserService_ServiceDesc,
			fakeUsers{UnimplementedUserServiceServer: userv1.UnimplementedUserServiceServer{}, err: tt.err}))

		if email, err := client.GetEmail(t.Context(), uuid.New()); email != tt.email || !errors.Is(err, tt.want) {
			t.Errorf("%s: got %q, %v; want %q, %v", name, email, err, tt.email, tt.want)
		}
	}
}
