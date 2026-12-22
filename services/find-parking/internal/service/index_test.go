package service_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	repoerrs "github.com/estmaxime/parkly/services/find-parking/internal/repository/errs"
	"github.com/estmaxime/parkly/services/find-parking/internal/service"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/find-parking/mocks/repository"
)

func TestIndexService(t *testing.T) {
	t.Parallel()

	id := uuid.New()

	for name, tc := range map[string]struct {
		repoErr error
		want    error
	}{
		"saved":          {repoErr: nil, want: nil},
		"refused values": {repoErr: fmt.Errorf("save: %w", repoerrs.ErrInvalidInput), want: errs.ErrorInvalidInput},
		"database down":  {repoErr: errors.New("connection refused"), want: errs.ErrorInternal},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			repo := repomocks.NewMockIndexRepository(gomock.NewController(t))
			svc := service.NewIndexService(repo)
			listing, rating := dto.Listing{ID: id, Title: "Garage"}, dto.Rating{Average: 4.5, Count: 2}

			repo.EXPECT().SaveListing(gomock.Any(), listing).Return(tc.repoErr)
			repo.EXPECT().DeleteListing(gomock.Any(), id).Return(tc.repoErr)
			repo.EXPECT().SaveRating(gomock.Any(), id, rating).Return(tc.repoErr)
			repo.EXPECT().SaveBookingCount(gomock.Any(), id, 3).Return(tc.repoErr)

			for what, err := range map[string]error{
				"SaveListing":      svc.SaveListing(t.Context(), listing),
				"DeleteListing":    svc.DeleteListing(t.Context(), id),
				"SaveRating":       svc.SaveRating(t.Context(), id, rating),
				"SaveBookingCount": svc.SaveBookingCount(t.Context(), id, 3),
			} {
				if !errors.Is(err, tc.want) {
					t.Errorf("%s() = %v, want %v", what, err, tc.want)
				}
			}
		})
	}
}
