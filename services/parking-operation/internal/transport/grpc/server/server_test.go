package server_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/grpc/grpctest"

	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/grpc/handler"
	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/grpc/server"
	grpcmocks "github.com/estmaxime/parkly/services/parking-operation/mocks/grpc"
)

// newClient serves the real gRPC API over a mocked service and returns a client
// that calls it as caller.
func newClient(
	t *testing.T, caller auth.Service,
) (parkingoperationv1.ParkingOperationServiceClient, *grpcmocks.MockListingService) {
	t.Helper()

	listings := grpcmocks.NewMockListingService(gomock.NewController(t))
	signer, verifier := grpctest.Keys(t, auth.ServiceParkingOperation, caller)

	srv, err := server.New(sharedgrpc.ServerConfig{Host: "127.0.0.1", Port: "0"}, zap.NewNop(), verifier, handler.New(listings))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	conn := grpctest.Connect(t, srv, auth.ServiceParkingOperation, signer)

	return parkingoperationv1.NewParkingOperationServiceClient(conn), listings
}

func ptr[T any](v T) *T { return &v }

func listing() *aggregate.Parking {
	return &aggregate.Parking{
		ID: entity.NewParkingID(), OwnerID: entity.UserID(uuid.New()), Title: "Garage", Description: nil,
		Location: &entity.Location{Address: "1 Main St", Latitude: 48.1486, Longitude: 17.1077},
		SpotType: entity.SpotTypeGarage, MaxVehicleSize: "",
		// 1.15 * 100 is 114.99999999999999 in floating point.
		Rate:  entity.ParkingRate{HourlyRate: ptr(1.15), DailyRate: nil, MinimumBookingDurationHours: 2},
		Rules: &entity.AccessRules{EntryCode: ptr("1234#")}, CreatedAt: time.Time{}, UpdatedAt: time.Time{},
	}
}

func TestGetParking(t *testing.T) {
	t.Parallel()

	full := listing()
	bare := listing()
	bare.Location, bare.Rules = nil, nil

	tests := []struct {
		name string
		in   *aggregate.Parking
		want *parkingoperationv1.Parking
	}{
		{
			name: "every field", in: full,
			want: &parkingoperationv1.Parking{
				Id: full.ID.String(), OwnerId: full.OwnerID.String(), Title: "Garage",
				Location: &parkingoperationv1.Location{Address: "1 Main St", Latitude: 48.1486, Longitude: 17.1077},
				Rate: &parkingoperationv1.ParkingRate{
					HourlyRateCents: ptr(int64(115)), DailyRateCents: nil, MinimumBookingDurationHours: 2,
				},
				EntryCode: ptr("1234#"),
			},
		},
		{
			name: "no location and no entry code stay unset", in: bare,
			want: &parkingoperationv1.Parking{
				Id: bare.ID.String(), OwnerId: bare.OwnerID.String(), Title: "Garage", Location: nil,
				Rate: &parkingoperationv1.ParkingRate{
					HourlyRateCents: ptr(int64(115)), DailyRateCents: nil, MinimumBookingDurationHours: 2,
				},
				EntryCode: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, listings := newClient(t, auth.ServiceBookingPayment)
			listings.EXPECT().GetListingForService(gomock.Any(), tt.in.ID.UUID()).Return(tt.in, nil)

			resp, err := client.GetParking(t.Context(), &parkingoperationv1.GetParkingRequest{ParkingId: tt.in.ID.String()})
			if err != nil {
				t.Fatalf("GetParking: %v", err)
			}

			if !proto.Equal(resp.GetParking(), tt.want) {
				t.Errorf("got %v, want %v", resp.GetParking(), tt.want)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	t.Parallel()

	booking, listings := newClient(t, auth.ServiceBookingPayment)
	listings.EXPECT().GetListingForService(gomock.Any(), gomock.Any()).Return(nil, errs.ErrParkingNotFound("no such parking"))

	_, err := booking.GetParking(t.Context(), &parkingoperationv1.GetParkingRequest{ParkingId: uuid.NewString()})
	if status.Code(err) != codes.NotFound {
		t.Errorf("unknown listing: got %v, want NotFound", err)
	}

	_, err = booking.GetParking(t.Context(), &parkingoperationv1.GetParkingRequest{ParkingId: "42"})
	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("bad id: got %v, want InvalidArgument", err)
	}
}

// TestAccess pins who may call what, as parkop_service.proto says.
func TestAccess(t *testing.T) {
	t.Parallel()

	// An allowed call gets as far as the empty id: InvalidArgument.
	const allowed, denied = codes.InvalidArgument, codes.PermissionDenied

	for caller, want := range map[auth.Service]codes.Code{
		auth.ServiceBookingPayment:   allowed,
		auth.ServiceUser:             denied,
		auth.ServiceChatting:         denied,
		auth.ServiceFindParking:      denied,
		auth.ServiceParkingOperation: denied,
	} {
		client, _ := newClient(t, caller)

		_, err := client.GetParking(t.Context(), &parkingoperationv1.GetParkingRequest{ParkingId: ""})
		if got := status.Code(err); got != want {
			t.Errorf("%s: GetParking = %v, want %v", caller, got, want)
		}
	}
}
