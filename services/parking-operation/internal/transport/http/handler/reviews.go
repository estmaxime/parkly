package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/oapi"
)

// ListParkingReviews returns one page of a listing's reviews, newest first.
func (h *Handler) ListParkingReviews(
	ctx context.Context,
	request oapi.ListParkingReviewsRequestObject,
) (oapi.ListParkingReviewsResponseObject, error) {
	limit, offset := pageLimit(request.Params.Limit), pageOffset(request.Params.Offset)

	reviews, err := h.reviews.ListParkingReviews(ctx, request.ParkingId, limit, offset)
	if err != nil {
		return nil, err
	}

	items := make([]oapi.Review, 0, len(reviews))
	for _, r := range reviews {
		items = append(items, toReview(r))
	}

	return oapi.ListParkingReviews200JSONResponse{Items: items}, nil
}

// CreateReview stores the caller's review of a listing.
func (h *Handler) CreateReview(
	ctx context.Context, request oapi.CreateReviewRequestObject,
) (oapi.CreateReviewResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	review, err := h.reviews.CreateReview(ctx, userID, request.ParkingId, toCreateReviewInput(request.Body))
	if err != nil {
		return nil, err
	}

	return oapi.CreateReview201JSONResponse(toReview(review)), nil
}

// GetReview returns one review.
func (h *Handler) GetReview(ctx context.Context, request oapi.GetReviewRequestObject) (oapi.GetReviewResponseObject, error) {
	review, err := h.reviews.GetReview(ctx, request.ReviewId)
	if err != nil {
		return nil, err
	}

	return oapi.GetReview200JSONResponse(toReview(review)), nil
}

// DeleteReview deletes a review; only its author or an admin may.
func (h *Handler) DeleteReview(
	ctx context.Context, request oapi.DeleteReviewRequestObject,
) (oapi.DeleteReviewResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.reviews.DeleteReview(ctx, c, request.ReviewId); err != nil {
		return nil, err
	}

	return oapi.DeleteReview204Response{}, nil
}
