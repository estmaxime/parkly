package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/find-parking/internal/transport/http/oapi"
)

// SearchParkings implements GET /v1/search/parkings.
func (h *Handler) SearchParkings(
	ctx context.Context,
	request oapi.SearchParkingsRequestObject,
) (oapi.SearchParkingsResponseObject, error) {
	items, err := h.search.Search(ctx, searchQuery(request.Params))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.SearchParkings200JSONResponse(searchResults(items)), nil
}
