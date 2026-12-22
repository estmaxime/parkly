package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/oapi"
)

// CountParkings returns how many listings exist. Admin only (spec tag).
func (h *Handler) CountParkings(
	ctx context.Context, _ oapi.CountParkingsRequestObject,
) (oapi.CountParkingsResponseObject, error) {
	count, err := h.listings.CountParkings(ctx)
	if err != nil {
		return nil, err
	}

	return oapi.CountParkings200JSONResponse{Count: count}, nil
}

// AdminDeleteParking deletes any listing. Admin only (spec tag).
func (h *Handler) AdminDeleteParking(
	ctx context.Context,
	request oapi.AdminDeleteParkingRequestObject,
) (oapi.AdminDeleteParkingResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.listings.DeleteParking(ctx, c, request.ParkingId); err != nil {
		return nil, err
	}

	return oapi.AdminDeleteParking204Response{}, nil
}
