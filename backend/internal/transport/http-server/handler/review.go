package handler

import (
	"context"
	"net/http"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type ReviewService interface {
	CreateReview(ctx context.Context, review *aggregate.Review) (uuid.UUID, error)
	GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error)
	GetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error)
	DeleteReview(ctx context.Context, id uuid.UUID) error
}

type ReviewHandler struct {
	service ReviewService
	l       *zap.Logger
}

func NewReviewHandler(service ReviewService, logger *zap.Logger) *ReviewHandler {
	return &ReviewHandler{
		service: service,
		l:       logger,
	}
}

// CreateReview godoc
//
//	@Summary		Create review
//	@Description	Creates a review for a parking listing.
//	@Tags			Reviews
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			request	body		request.CreateReview		true	"Review payload"
//	@Success		201		{object}	response.Response			"Review created"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		409		{object}	response.APIErrorResponse	"Review already exists"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/reviews [post]
func (h *ReviewHandler) CreateReview(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateReview")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing authentication"))
	}

	var r request.CreateReview
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding create review request")
	}
	if err := c.Validate(&r); err != nil {
		return badRequest(c, logging, err, "invalid create review request")
	}

	parkingID, err := uuid.Parse(r.ParkingID)
	if err != nil {
		return badRequest(c, logging, err, "invalid parking ID")
	}

	perks := entity.NewParkingPerks(r.EasyAccess, r.Safe, r.AccurateListing, r.GreatHost, r.Clean)
	review, err := aggregate.NewReview(
		entity.ParkingID(parkingID),
		entity.UserID(userID),
		r.ReviewText,
		r.Rating,
		*perks,
	)
	if err != nil {
		return badRequest(c, logging, err, "invalid review data")
	}

	id, err := h.service.CreateReview(c.Request().Context(), review)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("created review", zap.String("id", id.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusCreated, response.NewOkResponse("review created", map[string]string{"id": id.String()}))
}

// GetReviewByID godoc
//
//	@Summary		Get review by ID
//	@Description	Returns a review by ID.
//	@Tags			Reviews
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string					true	"Review ID (UUID)"
//	@Success		200	{object}	response.Response		"Review fetched"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404	{object}	response.APIErrorResponse	"Review not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/reviews/{id} [get]
func (h *ReviewHandler) GetReviewByID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetReviewByID")

	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid review ID")
	}

	review, err := h.service.GetReviewByID(c.Request().Context(), id)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("fetched review", zap.String("id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("review fetched", response.ReviewFromEntity(review)))
}

// GetReviewsByParkingID godoc
//
//	@Summary		List parking reviews
//	@Description	Returns all reviews for the given parking ID.
//	@Tags			Reviews
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Success		200			{object}	response.Response		"Reviews fetched"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404			{object}	response.APIErrorResponse	"Parking not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/reviews/parking/{parking_id} [get]
func (h *ReviewHandler) GetReviewsByParkingID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetReviewsByParkingID")

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking ID")
	}

	reviews, err := h.service.GetReviewsByParkingID(c.Request().Context(), parkingID)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("fetched reviews", zap.String("parking_id", parkingID.String()), zap.Int("count", len(reviews)))
	return c.JSON(http.StatusOK, response.NewOkResponse("reviews fetched", response.ReviewsFromEntities(reviews)))
}

// DeleteReview godoc
//
//	@Summary		Delete review
//	@Description	Deletes a review by ID. Only the review author may delete it.
//	@Tags			Reviews
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string					true	"Review ID (UUID)"
//	@Success		200	{object}	response.Response		"Review deleted"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404	{object}	response.APIErrorResponse	"Review not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/reviews/{id} [delete]
func (h *ReviewHandler) DeleteReview(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteReview")

	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid review ID")
	}

	if err = h.service.DeleteReview(c.Request().Context(), id); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("deleted review", zap.String("id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("review deleted", nil))
}
