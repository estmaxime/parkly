// Package handler implements the find-parking API, the generated
// oapi.StrictServerInterface, on top of the service layer.
package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
	"github.com/estmaxime/parkly/services/find-parking/internal/transport/http/oapi"
)

// SearchService finds listings near a point.
type SearchService interface {
	Search(ctx context.Context, q dto.SearchQuery) ([]dto.ParkingSummary, error)
}

// Handler serves every operation of api/openapi.yaml.
type Handler struct {
	search SearchService
}

var _ oapi.StrictServerInterface = (*Handler)(nil)

// New returns a Handler backed by search.
func New(search SearchService) *Handler {
	return &Handler{search: search}
}
