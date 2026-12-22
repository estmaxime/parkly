// Package service is find-parking's service layer: search over the index of
// published listings.
package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"

	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/errs"
)

// SearchRepository reads the search index.
type SearchRepository interface {
	// Search returns one page of the listings that match q, leaving out those in excluded.
	Search(ctx context.Context, q dto.SearchQuery, excluded []uuid.UUID) ([]dto.ParkingSummary, error)
}

// BookingPaymentService is the booking-payment service, which owns bookings.
type BookingPaymentService interface {
	// BookedParkingIDs returns the listings with an active booking that overlaps
	// [start, end), or, when start equals end, that covers that moment.
	BookedParkingIDs(ctx context.Context, start, end time.Time) ([]uuid.UUID, error)
}

// SearchService finds listings near a point.
type SearchService struct {
	repo           SearchRepository
	bookingPayment BookingPaymentService
	searches       observability.Counter
	l              *zap.Logger
}

// NewSearchService returns a SearchService; a nil logger discards logs.
func NewSearchService(repo SearchRepository, bookingPayment BookingPaymentService, l *zap.Logger) *SearchService {
	if l == nil {
		l = zap.NewNop()
	}

	return &SearchService{
		repo:           repo,
		bookingPayment: bookingPayment,
		searches:       observability.NewCounter("parkly.searches", "Number of searches, by whether they found a listing."),
		l:              l,
	}
}

// Search returns one page of the listings that match q. Listings booked during
// q's time window are left out, and without a window, those booked right now.
//
// A window needs booking-payment: when it can't answer, the search fails with
// ErrorDependencyUnavailable. Without a window, leaving out the listings booked
// right now is best effort: when booking-payment can't answer, they stay in
// the results and the failure is logged.
func (s *SearchService) Search(ctx context.Context, q dto.SearchQuery) ([]dto.ParkingSummary, error) {
	excluded, err := s.bookedParkings(ctx, q.StartTime, q.EndTime)
	if err != nil {
		return nil, err
	}

	items, err := s.repo.Search(ctx, q, excluded)
	if err != nil {
		return nil, errs.ErrInternal("an unexpected error occurred while searching", err)
	}

	// Later pages belong to the same search, and the last one is often empty.
	if q.Offset == 0 {
		s.searches.Add(ctx, attribute.Bool("found", len(items) > 0))
	}

	return items, nil
}

// bookedParkings returns the listings to leave out of a search with the
// window [start, end), or with no window when both are nil.
func (s *SearchService) bookedParkings(ctx context.Context, start, end *time.Time) ([]uuid.UUID, error) {
	switch {
	case start == nil && end == nil:
		now := time.Now()

		ids, err := s.bookingPayment.BookedParkingIDs(ctx, now, now)
		if err != nil {
			s.logger(ctx).Warn("listings booked right now are not left out of the search", zap.Error(err))

			return nil, nil
		}

		return ids, nil
	case start == nil || end == nil:
		return nil, errs.ErrInvalidInput("Send start_time and end_time together, or neither.", nil)
	case !end.After(*start):
		return nil, errs.ErrInvalidInput("end_time must be after start_time.", nil)
	}

	ids, err := s.bookingPayment.BookedParkingIDs(ctx, *start, *end)
	if err != nil {
		return nil, errs.EnsureAppError("an unexpected error occurred while checking availability", err)
	}

	return ids, nil
}

// logger returns the request's logger, or the service's own outside a request.
func (s *SearchService) logger(ctx context.Context) *zap.Logger {
	if l, ok := logger.FromCtx(ctx); ok {
		return l
	}

	return s.l
}
