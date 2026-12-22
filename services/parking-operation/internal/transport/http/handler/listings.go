package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/oapi"
)

// CreateParking creates a listing owned by the caller.
func (h *Handler) CreateParking(
	ctx context.Context, request oapi.CreateParkingRequestObject,
) (oapi.CreateParkingResponseObject, error) {
	ownerID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	parking, err := h.listings.CreateListing(ctx, ownerID, toCreateListingInput(request.Body))
	if err != nil {
		return nil, err
	}

	return oapi.CreateParking201JSONResponse(toParking(parking)), nil
}

// ListMyParkings returns one page of the caller's listings, newest first.
func (h *Handler) ListMyParkings(
	ctx context.Context, request oapi.ListMyParkingsRequestObject,
) (oapi.ListMyParkingsResponseObject, error) {
	ownerID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	limit, offset := pageLimit(request.Params.Limit), pageOffset(request.Params.Offset)

	parkings, err := h.listings.ListOwnerParkings(ctx, ownerID, limit, offset)
	if err != nil {
		return nil, err
	}

	items := make([]oapi.Parking, 0, len(parkings))
	for _, p := range parkings {
		items = append(items, toParking(p))
	}

	return oapi.ListMyParkings200JSONResponse{Items: items}, nil
}

// GetParking returns a listing. The token is optional: the entry code is
// only filled in for callers the service lets see it.
func (h *Handler) GetParking(ctx context.Context, request oapi.GetParkingRequestObject) (oapi.GetParkingResponseObject, error) {
	parking, err := h.listings.GetParking(ctx, request.ParkingId, optionalCaller(ctx))
	if err != nil {
		return nil, err
	}

	return oapi.GetParking200JSONResponse(toParking(parking)), nil
}

// UpdateParking applies a partial change to a listing and returns it.
func (h *Handler) UpdateParking(
	ctx context.Context, request oapi.UpdateParkingRequestObject,
) (oapi.UpdateParkingResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	parking, err := h.listings.UpdateParking(ctx, c, request.ParkingId, toUpdateListingInput(request.Body))
	if err != nil {
		return nil, err
	}

	return oapi.UpdateParking200JSONResponse(toParking(parking)), nil
}

// DeleteParking soft-deletes a listing.
func (h *Handler) DeleteParking(
	ctx context.Context, request oapi.DeleteParkingRequestObject,
) (oapi.DeleteParkingResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.listings.DeleteParking(ctx, c, request.ParkingId); err != nil {
		return nil, err
	}

	return oapi.DeleteParking204Response{}, nil
}
