// Package api holds this service's clients of the other services, one file per
// service. Events have no broker yet, so for now each one is only logged.
package api

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"

	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
)

// centsPerUnit turns the whole cents of the contract into dto.ParkingRate's decimals.
const centsPerUnit = 100

// ParkingOperationClient reads listings from parking-operation over gRPC.
type ParkingOperationClient struct {
	client parkingoperationv1.ParkingOperationServiceClient
}

var _ service.ParkingOperationService = (*ParkingOperationClient)(nil)

// NewParkingOperationClient returns a client on conn, a connection to parking-operation.
func NewParkingOperationClient(conn grpc.ClientConnInterface) *ParkingOperationClient {
	return &ParkingOperationClient{client: parkingoperationv1.NewParkingOperationServiceClient(conn)}
}

// GetParking returns a listing, or ErrorParkingNotFound when it doesn't exist or is deleted.
func (c *ParkingOperationClient) GetParking(ctx context.Context, parkingID uuid.UUID) (*dto.Parking, error) {
	call := "parking-operation: read parking " + parkingID.String()

	resp, err := c.client.GetParking(ctx, &parkingoperationv1.GetParkingRequest{ParkingId: parkingID.String()})
	if status.Code(err) == codes.NotFound {
		return nil, errs.ErrParkingNotFound("the parking with the specified ID does not exist")
	}

	if err != nil {
		return nil, callError("listings can't be read right now; try again later", call, err)
	}

	parking, err := parkingFromProto(resp.GetParking())
	if err != nil {
		return nil, callError("", call, err)
	}

	return parking, nil
}

func parkingFromProto(p *parkingoperationv1.Parking) (*dto.Parking, error) {
	id, err := uuid.Parse(p.GetId())
	if err != nil {
		return nil, fmt.Errorf("listing id: %w", err)
	}

	ownerID, err := uuid.Parse(p.GetOwnerId())
	if err != nil {
		return nil, fmt.Errorf("owner id: %w", err)
	}

	// The rates and the entry code are read as pointers: nil means there is none.
	parking := &dto.Parking{
		ID:       id,
		OwnerID:  ownerID,
		Title:    p.GetTitle(),
		Location: nil,
		Rate: dto.ParkingRate{
			HourlyRate:                  decimal(p.GetRate().HourlyRateCents),
			DailyRate:                   decimal(p.GetRate().DailyRateCents),
			MinimumBookingDurationHours: int(p.GetRate().GetMinimumBookingDurationHours()),
		},
		EntryCode: p.EntryCode,
	}

	if location := p.GetLocation(); location != nil {
		parking.Location = &dto.ParkingLocation{
			Address:   location.GetAddress(),
			Latitude:  location.GetLatitude(),
			Longitude: location.GetLongitude(),
		}
	}

	return parking, nil
}

// decimal returns whole cents as a decimal amount, or nil for none.
func decimal(cents *int64) *float64 {
	if cents == nil {
		return nil
	}

	amount := float64(*cents) / centsPerUnit

	return &amount
}
