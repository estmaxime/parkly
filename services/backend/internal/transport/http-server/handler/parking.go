package handler

import (
	"context"
	"net/http"

	"github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/request"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/response"
	"github.com/estmaxime/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type ParkingService interface {
	CreateListing(ctx context.Context, ownerID uuid.UUID, in dto.CreateListingInput) (*aggregate.Parking, error)
	ExploreList(ctx context.Context, f *dto.ExploreParkingFilter, limit uint64, offset uint64) ([]*dto.ExploreParking, error)
	ListSpots(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.ExploreParking, error)
	ListSpotsDetails(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.Parking, error)
	CountParkings(ctx context.Context) (int64, error)
	GetSpot(ctx context.Context, parkingID uuid.UUID) (*dto.Parking, error)
	UpdateSpotDetails(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdateDetailsInput) error
	UpdateLocation(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.LocationInput) error
	UpdatePricing(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdatePricingInput) error
	UpdateRules(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdateRulesInput) error
	DeleteParking(ctx context.Context, ownerID, parkingID uuid.UUID, role string) error
}

type ParkingHandler struct {
	svc ParkingService
	l   *zap.Logger
}

func NewParkingHandler(service ParkingService, l *zap.Logger) *ParkingHandler {
	return &ParkingHandler{service, l}
}

// CountParkings returns total parking listings count.
func (h *ParkingHandler) CountParkings(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CountParkings")

	count, err := h.svc.CountParkings(c.Request().Context())
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("counted parkings", zap.Int64("count", count))
	return c.JSON(http.StatusOK, response.NewOkResponse("Parkings count fetched", response.CountResponse{Count: count}))
}

// ListExploreParking returns public parking listings filtered by location, vehicle type, spot type, price range
// and sort order. Optionally filters by availability during a specified time window.
func (h *ParkingHandler) ListExploreParking(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ListExploreParking")

	var req request.ExploreParkings
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "failed to parse explore filter")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}

	filter, limit, offset, err := req.ToApplicationFilter()
	if err != nil {
		return badRequest(c, logging, err, "invalid time range")
	}

	items, err := h.svc.ExploreList(c.Request().Context(), filter, limit, offset)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("explore parkings fetched", zap.Int("count", len(items)))
	return c.JSON(http.StatusOK, response.NewOkResponse("explore parkings fetched", response.ExploreItemsFromService(items)))
}

// GetSpot returns public details for one parking listing, including photo IDs. The entry code is never included.
func (h *ParkingHandler) GetSpot(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetSpot")

	var req request.GetSpot
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid parking id")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	id, _ := uuid.Parse(req.ID)

	details, err := h.svc.GetSpot(c.Request().Context(), id)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("public parking details fetched", zap.String("parking_id", id.String()))

	resp := response.PublicParkingFromApplication(details)

	return c.JSON(http.StatusOK, response.NewOkResponse("public parking details fetched", resp))
}

// CreateParkingListing creates a new parking listing. Owner ID is taken from JWT.
func (h *ParkingHandler) CreateParkingListing(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateParkingListing")

	var req request.CreateParking
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "failed to parse create parking request")
	}

	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}

	ownerID, exists := utils.GetUserID(c.Request().Context())
	if !exists {
		return unauthorized(c, logging)
	}

	in := dto.CreateListingInput{
		Title:          req.Title,
		Description:    req.Description,
		SpotType:       req.SpotType,
		MaxVehicleSize: req.MaxVehicleSize,
		Location: dto.LocationInput{
			Address:   req.Address,
			Latitude:  req.Latitude,
			Longitude: req.Longitude,
		},
		Pricing: dto.PricingInput{
			HourlyRate:                  req.HourlyRate,
			DailyRate:                   req.DailyRate,
			MinimumBookingDurationHours: req.MinimumBookingDurationHours,
		},
		Rules: dto.RulesInput{
			NoOvernightParking:        req.NoOvernightParking,
			OvernightRemovalTime:      req.OvernightRemovalTime,
			RequiresCallBeforeArrival: req.RequiresCallBeforeArrival,
			CallBeforeArrivalMinutes:  req.CallBeforeArrivalMinutes,
			RequiresEntryCode:         req.RequiresEntryCode,
			EntryCode:                 req.EntryCode,
			EntryInstructions:         req.EntryInstructions,
		},
	}

	parking, err := h.svc.CreateListing(c.Request().Context(), ownerID, in)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking created", zap.String("parking_id", parking.ID.UUID().String()), zap.String("owner_id", ownerID.String()))
	return c.JSON(http.StatusCreated, response.NewOkResponse("parking created", response.ParkingFromEntity(parking)))
}

// ListParking returns all parking listings for the authenticated owner.
func (h *ParkingHandler) ListParking(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ListOwnerParking")

	ownerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	var req request.ListOwnerParkings
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid query params")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}

	var limit, offset uint64 = 10, 0
	if req.Limit != nil {
		limit = *req.Limit
	}
	if req.Offset != nil {
		offset = *req.Offset
	}

	parkings, err := h.svc.ListSpots(c.Request().Context(), ownerID, limit, offset)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("owner parkings fetched", zap.String("owner_id", ownerID.String()), zap.Int("count", len(parkings)))
	return c.JSON(http.StatusOK, response.NewOkResponse("owner parkings fetched", response.ExploreItemsFromService(parkings)))
}

// ListOwnerParkingsFull returns complete parking details (all fields + stats + photo IDs) for all of the
// authenticated owner's listings.
func (h *ParkingHandler) ListOwnerParkingsFull(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ListOwnerParkingsFull")

	ownerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	var req request.ListOwnerParkings
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid query params")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}

	var limit, offset uint64 = 10, 0
	if req.Limit != nil {
		limit = *req.Limit
	}
	if req.Offset != nil {
		offset = *req.Offset
	}

	parkings, err := h.svc.ListSpotsDetails(c.Request().Context(), ownerID, limit, offset)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("owner full parkings fetched", zap.String("owner_id", ownerID.String()), zap.Int("count", len(parkings)))
	return c.JSON(http.StatusOK, response.NewOkResponse("owner full parkings fetched", response.BulkParkingFromApplication(parkings)))
}

// GetParking returns full parking details for one of the authenticated owner's listings, including photo IDs.
func (h *ParkingHandler) GetParking(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetParking")

	var preq request.GetParking
	if err := c.Bind(&preq); err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}
	if err := c.Validate(&preq); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(preq.ParkingID)

	ownerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	role, _ := utils.GetUserRole(c.Request().Context())

	spot, err := h.svc.GetSpot(c.Request().Context(), parkingID)
	if err != nil {
		return handleError(c, err, logging)
	}

	if role != string(entity.AdminRole) && spot.Parking.OwnerID.UUID() != ownerID {
		return forbiddenNotOwner(c, logging, "you do not own this parking listing")
	}

	logging.Info("owner parking details fetched", zap.String("owner_id", ownerID.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("owner parking details fetched", response.ParkingFromApplication(spot)))
}

// UpdateParkingDetails updates title, description, and classification fields. Owner ID comes from JWT.
func (h *ParkingHandler) UpdateParkingDetails(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingDetails")

	ownerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}
	role, _ := utils.GetUserRole(c.Request().Context())

	var req request.UpdateParkingDetails
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)

	in := dto.UpdateDetailsInput{
		Title:          req.Title,
		Description:    req.Description,
		SpotType:       req.SpotType,
		MaxVehicleSize: req.MaxVehicleSize,
	}

	if err := h.svc.UpdateSpotDetails(c.Request().Context(), ownerID, parkingID, role, in); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("parking details updated", zap.String("owner_id", ownerID.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking details updated", nil))
}

// UpdateParkingLocation updates parking location fields. Owner ID comes from JWT.
func (h *ParkingHandler) UpdateParkingLocation(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingLocation")

	ownerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}
	role, _ := utils.GetUserRole(c.Request().Context())

	var req request.UpdateParkingLocation
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)

	in := dto.LocationInput{Address: req.Address, Latitude: req.Latitude, Longitude: req.Longitude}
	if err := h.svc.UpdateLocation(c.Request().Context(), ownerID, parkingID, role, in); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking location updated", zap.String("owner_id", ownerID.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking location updated", nil))
}

// UpdateParkingPricing updates parking rates. Owner ID comes from JWT.
func (h *ParkingHandler) UpdateParkingPricing(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingPricing")

	ownerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}
	role, _ := utils.GetUserRole(c.Request().Context())

	var req request.UpdateParkingPricing
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)

	in := dto.UpdatePricingInput{HourlyRate: req.HourlyRate, DailyRate: req.DailyRate, MinimumBookingDurationHours: req.MinimumBookingDurationHours}
	if err := h.svc.UpdatePricing(c.Request().Context(), ownerID, parkingID, role, in); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking pricing updated", zap.String("owner_id", ownerID.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking pricing updated", nil))
}

// UpdateParkingRules updates parking access rules. Owner ID comes from JWT.
func (h *ParkingHandler) UpdateParkingRules(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingRules")

	ownerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}
	role, _ := utils.GetUserRole(c.Request().Context())

	var req request.UpdateParkingRules
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)

	in := dto.UpdateRulesInput{
		NoOvernightParking:        req.NoOvernightParking,
		OvernightRemovalTime:      req.OvernightRemovalTime,
		RequiresCallBeforeArrival: req.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:  req.CallBeforeArrivalMinutes,
		RequiresEntryCode:         req.RequiresEntryCode,
		EntryCode:                 req.EntryCode,
		EntryInstructions:         req.EntryInstructions,
	}

	if err := h.svc.UpdateRules(c.Request().Context(), ownerID, parkingID, role, in); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking rules updated", zap.String("owner_id", ownerID.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking rules updated", nil))
}

// DeleteParking deletes the authenticated owner's parking listing.
func (h *ParkingHandler) DeleteParking(c echo.Context) error {
	l := loggerWithUsecase(h.l, "DeleteParking")

	ownerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, l)
	}

	var req request.DeleteParking
	if err := c.Bind(&req); err != nil {
		return badRequest(c, l, err, "invalid parking_id format")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, l, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)

	role, _ := utils.GetUserRole(c.Request().Context())

	if err := h.svc.DeleteParking(c.Request().Context(), ownerID, parkingID, role); err != nil {
		return handleError(c, err, l)
	}

	l.Info("parking deleted", zap.String("parking_id", parkingID.String()), zap.String("owner_id", ownerID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking deleted", nil))
}

// AdminDeleteParking deletes any parking listing by ID without ownership check.
func (h *ParkingHandler) AdminDeleteParking(c echo.Context) error {
	l := loggerWithUsecase(h.l, "AdminDeleteParking")

	ownerID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, l)
	}

	var req request.AdminDeleteParking
	if err := c.Bind(&req); err != nil {
		return badRequest(c, l, err, "invalid parking id")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, l, err)
	}
	parkingID, _ := uuid.Parse(req.ID)

	role, _ := utils.GetUserRole(c.Request().Context())

	if err := h.svc.DeleteParking(c.Request().Context(), ownerID, parkingID, role); err != nil {
		return handleError(c, err, l)
	}

	l.Info("parking deleted by admin", zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking deleted", nil))
}
