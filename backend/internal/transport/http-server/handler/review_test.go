package handler_test

import (
	"net/http"
	"testing"

	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func validHandlerReview(t *testing.T, parkingID, userID uuid.UUID) *aggregate.Review {
	t.Helper()
	description := "very convenient"
	review, err := aggregate.NewReview(
		entity.ParkingID(parkingID),
		entity.UserID(userID),
		&description,
		5,
		*entity.NewParkingPerks(true, false, true, true, false),
	)
	require.NoError(t, err)
	return review
}

func newReviewMock(t *testing.T) *mocks.MockReviewService {
	t.Helper()
	return mocks.NewMockReviewService(gomock.NewController(t))
}

func TestReviewHandler_CreateReview(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newReviewMock(t)
		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/reviews", `{"parking_id":"`+uuid.New().String()+`","rating":5}`)

		require.NoError(t, h.CreateReview(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		svc := newReviewMock(t)
		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/reviews", `{}`)
		withAuth(c, uuid.New(), string(entity.UserRoleRegular))

		require.NoError(t, h.CreateReview(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid parking id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newReviewMock(t)
		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/reviews", `{"parking_id":"bad","rating":5}`)
		withAuth(c, uuid.New(), string(entity.UserRoleRegular))

		require.NoError(t, h.CreateReview(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 201", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		userID := uuid.New()
		reviewID := uuid.New()
		reviewText := "Great host"

		svc := newReviewMock(t)
		svc.EXPECT().
			CreateReview(gomock.Any(), gomock.Cond(func(r *aggregate.Review) bool {
				return r.ParkingID.UUID() == parkingID &&
					r.UserID.UUID() == userID &&
					r.Rating == 5 &&
					r.Description != nil && *r.Description == reviewText &&
					r.Perks.EasyAccess && r.Perks.Safe && r.Perks.AccurateListing &&
					!r.Perks.GreatHost && r.Perks.Clean
			})).
			Return(reviewID, nil)

		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(
			e,
			http.MethodPost,
			"/reviews",
			`{"parking_id":"`+parkingID.String()+`","rating":5,"review_text":"`+reviewText+`","easy_access":true,"safe":true,"accurate_listing":true,"great_host":false,"clean":true}`,
		)
		withAuth(c, userID, string(entity.UserRoleRegular))

		require.NoError(t, h.CreateReview(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Contains(t, rec.Body.String(), reviewID.String())
	})

	t.Run("service conflict returns 409", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()

		svc := newReviewMock(t)
		svc.EXPECT().
			CreateReview(gomock.Any(), gomock.Any()).
			Return(uuid.Nil, apperrs.ErrReviewAlreadyExists("duplicate review", nil))

		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/reviews", `{"parking_id":"`+parkingID.String()+`","rating":5}`)
		withAuth(c, uuid.New(), string(entity.UserRoleRegular))

		require.NoError(t, h.CreateReview(c))
		assert.Equal(t, http.StatusConflict, rec.Code)
	})
}

func TestReviewHandler_GetReviewByID(t *testing.T) {
	t.Parallel()

	t.Run("invalid id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newReviewMock(t)
		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/reviews/bad", "")
		c.SetParamNames("id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.GetReviewByID(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		review := validHandlerReview(t, uuid.New(), uuid.New())

		svc := newReviewMock(t)
		svc.EXPECT().GetReviewByID(gomock.Any(), review.ID.UUID()).Return(review, nil)

		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/reviews/"+review.ID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(review.ID.String())

		require.NoError(t, h.GetReviewByID(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		reviewID := uuid.New()

		svc := newReviewMock(t)
		svc.EXPECT().
			GetReviewByID(gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrReviewNotFound("not found"))

		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/reviews/"+reviewID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(reviewID.String())

		require.NoError(t, h.GetReviewByID(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestReviewHandler_GetReviewsByParkingID(t *testing.T) {
	t.Parallel()

	t.Run("invalid parking id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newReviewMock(t)
		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/reviews/parking/bad", "")
		c.SetParamNames("parking_id")
		c.SetParamValues("bad-id")

		require.NoError(t, h.GetReviewsByParkingID(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		reviews := []*aggregate.Review{
			validHandlerReview(t, parkingID, uuid.New()),
			validHandlerReview(t, parkingID, uuid.New()),
		}

		svc := newReviewMock(t)
		svc.EXPECT().GetReviewsByParkingID(gomock.Any(), parkingID).Return(reviews, nil)

		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/reviews/parking/"+parkingID.String(), "")
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.GetReviewsByParkingID(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestReviewHandler_DeleteReview(t *testing.T) {
	t.Parallel()

	t.Run("invalid review id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newReviewMock(t)
		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/reviews/bad", "")
		c.SetParamNames("id")
		c.SetParamValues("bad-id")

		require.NoError(t, h.DeleteReview(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		reviewID := uuid.New()

		svc := newReviewMock(t)
		svc.EXPECT().DeleteReview(gomock.Any(), reviewID).Return(nil)

		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/reviews/"+reviewID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(reviewID.String())

		require.NoError(t, h.DeleteReview(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		reviewID := uuid.New()

		svc := newReviewMock(t)
		svc.EXPECT().
			DeleteReview(gomock.Any(), gomock.Any()).
			Return(apperrs.ErrReviewNotFound("not found"))

		h := handler.NewReviewHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/reviews/"+reviewID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(reviewID.String())

		require.NoError(t, h.DeleteReview(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}
