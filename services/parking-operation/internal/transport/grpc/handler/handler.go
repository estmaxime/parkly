// Package handler implements the parking-operation service's gRPC API, the
// generated parkingoperationv1.ParkingOperationServiceServer, on top of the
// service layer.
package handler

import (
	"context"

	"github.com/google/uuid"

	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/protoconv"
)

// ListingService reads listings for other services.
type ListingService interface {
	GetListingForService(ctx context.Context, parkingID uuid.UUID) (*aggregate.Parking, error)
}

// Handler answers other services' questions about listings.
type Handler struct {
	parkingoperationv1.UnimplementedParkingOperationServiceServer

	listings ListingService
}

var _ parkingoperationv1.ParkingOperationServiceServer = (*Handler)(nil)

// New returns a Handler that reads listings from listings.
func New(listings ListingService) *Handler {
	return &Handler{
		UnimplementedParkingOperationServiceServer: parkingoperationv1.UnimplementedParkingOperationServiceServer{},
		listings: listings,
	}
}

// GetParking returns a listing, its entry code included.
func (h *Handler) GetParking(
	ctx context.Context, req *parkingoperationv1.GetParkingRequest,
) (*parkingoperationv1.GetParkingResponse, error) {
	id, err := sharedgrpc.ParseID("parking_id", req.GetParkingId())
	if err != nil {
		return nil, err
	}

	listing, err := h.listings.GetListingForService(ctx, id)
	if err != nil {
		return nil, err
	}

	return &parkingoperationv1.GetParkingResponse{Parking: parkingToProto(listing)}, nil
}

func parkingToProto(p *aggregate.Parking) *parkingoperationv1.Parking {
	out := &parkingoperationv1.Parking{
		Id:        p.ID.String(),
		OwnerId:   p.OwnerID.String(),
		Title:     p.Title,
		Location:  protoconv.Location(p.Location),
		Rate:      protoconv.Rate(p.Rate),
		EntryCode: nil,
	}

	if p.Rules != nil {
		out.EntryCode = p.Rules.EntryCode
	}

	return out
}
