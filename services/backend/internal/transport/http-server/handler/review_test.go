package handler

import (
	"context"
	"net/http"
	"testing"

	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/mocks/handler"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestReviewHandlerCreateReview(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	parkingID := uuid.New()
	reviewID := uuid.New()
	testCases := []struct {
		name       string
		body       string
		authUserID *uuid.UUID
		setup      func(*handlermocks.MockReviewService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "missing authentication",
			body:       `{"parking_id":"` + parkingID.String() + `","rating":5}`,
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing authentication",
		},
		{
			name:       "zero rating validation",
			body:       `{"parking_id":"` + parkingID.String() + `","rating":0}`,
			authUserID: &userID,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name:       "service conflict",
			body:       `{"parking_id":"` + parkingID.String() + `","rating":5,"review_text":"great","easy_access":true}`,
			authUserID: &userID,
			setup: func(svc *handlermocks.MockReviewService) {
				svc.EXPECT().
					CreateReview(gomock.Any(), gomock.Any()).
					Return(uuid.Nil, apperrs.ErrReviewAlreadyExists("review exists", nil))
			},
			wantStatus: http.StatusConflict,
			wantMsg:    "review exists",
		},
		{
			name:       "success",
			body:       `{"parking_id":"` + parkingID.String() + `","rating":5,"review_text":"great","easy_access":true,"safe":true}`,
			authUserID: &userID,
			setup: func(svc *handlermocks.MockReviewService) {
				svc.EXPECT().
					CreateReview(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, review *aggregate.Review) (uuid.UUID, error) {
						if review.UserID.UUID() != userID || review.ParkingID.UUID() != parkingID || review.Rating != 5 || review.Description == nil || *review.Description != "great" {
							t.Fatalf("unexpected review payload: %#v", review)
						}
						if !review.Perks.EasyAccess || !review.Perks.Safe {
							t.Fatalf("expected perks to be mapped, got %#v", review.Perks)
						}
						return reviewID, nil
					})
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "review created",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockReviewService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, http.MethodPost, "/reviews", testCase.body)
			if testCase.authUserID != nil {
				withUser(c, *testCase.authUserID, "regular")
			}
			h := NewReviewHandler(svc, zap.NewNop())
			if err := h.CreateReview(c); err != nil {
				t.Fatalf("CreateReview: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestReviewHandlerReadAndDelete(t *testing.T) {
	t.Parallel()
	reviewID := uuid.New()
	parkingID := uuid.New()
	userID := uuid.New()
	text := "solid"
	perks := entity.NewParkingPerks(true, false, true, false, true)
	review, err := aggregate.NewReview(entity.ParkingID(parkingID), entity.UserID(userID), &text, 4, *perks)
	if err != nil {
		t.Fatalf("create review fixture: %v", err)
	}
	review.ID = entity.ReviewID(reviewID)

	testCases := []struct {
		name       string
		id         string
		run        func(h *ReviewHandler, c echo.Context) error
		paramName  string
		setup      func(*handlermocks.MockReviewService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "get invalid id",
			id:         "bad-id",
			run:        (*ReviewHandler).GetReviewByID,
			paramName:  "id",
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
		{
			name:      "get not found",
			id:        reviewID.String(),
			run:       (*ReviewHandler).GetReviewByID,
			paramName: "id",
			setup: func(svc *handlermocks.MockReviewService) {
				svc.EXPECT().
					GetReviewByID(gomock.Any(), reviewID).
					Return(nil, apperrs.ErrReviewNotFound("review missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "review missing",
		},
		{
			name:      "get success",
			id:        reviewID.String(),
			run:       (*ReviewHandler).GetReviewByID,
			paramName: "id",
			setup: func(svc *handlermocks.MockReviewService) {
				svc.EXPECT().
					GetReviewByID(gomock.Any(), reviewID).
					Return(review, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "review fetched",
		},
		{
			name:      "list by parking success",
			id:        parkingID.String(),
			run:       (*ReviewHandler).GetReviewsByParkingID,
			paramName: "parking_id",
			setup: func(svc *handlermocks.MockReviewService) {
				svc.EXPECT().
					GetReviewsByParkingID(gomock.Any(), parkingID).
					Return([]*aggregate.Review{review}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "reviews fetched",
		},
		{
			name:      "list by parking service error",
			id:        parkingID.String(),
			run:       (*ReviewHandler).GetReviewsByParkingID,
			paramName: "parking_id",
			setup: func(svc *handlermocks.MockReviewService) {
				svc.EXPECT().
					GetReviewsByParkingID(gomock.Any(), parkingID).
					Return(nil, apperrs.ErrParkingNotFound("parking missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "parking missing",
		},
		{
			name:      "delete success",
			id:        reviewID.String(),
			run:       (*ReviewHandler).DeleteReview,
			paramName: "id",
			setup: func(svc *handlermocks.MockReviewService) {
				svc.EXPECT().
					DeleteReview(gomock.Any(), reviewID).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "review deleted",
		},
		{
			name:      "delete service error",
			id:        reviewID.String(),
			run:       (*ReviewHandler).DeleteReview,
			paramName: "id",
			setup: func(svc *handlermocks.MockReviewService) {
				svc.EXPECT().
					DeleteReview(gomock.Any(), reviewID).
					Return(apperrs.ErrReviewNotFound("review missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "review missing",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockReviewService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, http.MethodGet, "/reviews/"+testCase.id, "")
			setPathParam(c, testCase.paramName, testCase.id)
			h := NewReviewHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}
