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
	CreateReview(ctx context.Context, parkingID, userID uuid.UUID, rating int, reviewText *string, perks entity.ParkingPerks) (*aggregate.Review, error)
	GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error)
	GetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error)
	DeleteReview(ctx context.Context, reviewID, requestingUserID uuid.UUID, requestingUserRole string) error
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
//	@Description	Creates a review for a parking listing. The reviewer is taken from the JWT token.
//	@Tags			Reviews
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			request	body		request.CreateReview		true	"Create review payload"
//	@Success		201		{object}	response.Response			"review created"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		409		{object}	response.APIErrorResponse	"Review already exists"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/reviews [post]
func (h *ReviewHandler) CreateReview(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateReview")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "unauthorized"))
	}

	var req request.CreateReview
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid create review request")
	}
	if err := c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid create review request")
	}

	parkingID, err := uuid.Parse(req.ParkingID)
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	perks := entity.ParkingPerks{
		EasyAccess:      req.EasyAccess,
		Safe:            req.Safe,
		AccurateListing: req.AccurateListing,
		GreatHost:       req.GreatHost,
		Clean:           req.Clean,
	}

	review, err := h.service.CreateReview(c.Request().Context(), parkingID, userID, req.Rating, req.ReviewText, perks)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("review created", zap.String("review_id", review.ID.String()))
	return c.JSON(http.StatusCreated, response.NewOkResponse("review created", response.ReviewFromEntity(review)))
}

// GetReviewByID godoc
//
//	@Summary		Get review by ID
//	@Description	Returns a review by its ID.
//	@Tags			Reviews
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string						true	"Review ID (UUID)"
//	@Success		200	{object}	response.Response			"review fetched"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/reviews/{id} [get]
func (h *ReviewHandler) GetReviewByID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetReviewByID")

	reviewID, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid review id")
	}

	review, err := h.service.GetReviewByID(c.Request().Context(), reviewID)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("review fetched", zap.String("review_id", reviewID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("review fetched", response.ReviewFromEntity(review)))
}

// GetReviewsByParkingID godoc
//
//	@Summary		List parking reviews
//	@Description	Returns all reviews for the given parking ID.
//	@Tags			Reviews
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string						true	"Parking ID (UUID)"
//	@Success		200			{object}	response.Response			"reviews fetched"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/reviews/parking/{parking_id} [get]
func (h *ReviewHandler) GetReviewsByParkingID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetReviewsByParkingID")

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	reviews, err := h.service.GetReviewsByParkingID(c.Request().Context(), parkingID)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("reviews fetched", zap.String("parking_id", parkingID.String()), zap.Int("count", len(reviews)))
	return c.JSON(http.StatusOK, response.NewOkResponse("reviews fetched", response.ReviewsFromEntities(reviews)))
}

// DeleteReview godoc
//
//	@Summary		Delete review
//	@Description	Soft-deletes a review by ID. Only the review author or an admin may delete it.
//	@Tags			Reviews
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string						true	"Review ID (UUID)"
//	@Success		200	{object}	response.Response			"review deleted"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403	{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/reviews/{id} [delete]
func (h *ReviewHandler) DeleteReview(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteReview")

	reviewID, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid review id")
	}

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "unauthorized"))
	}
	userRole, _ := utils.GetUserRole(c.Request().Context())

	if err = h.service.DeleteReview(c.Request().Context(), reviewID, userID, userRole); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("review deleted", zap.String("review_id", reviewID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("review deleted", nil))
}
