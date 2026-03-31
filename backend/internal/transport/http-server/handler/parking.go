package handler

import (
	"context"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/application/dto"
	"go.uber.org/zap"
	"net/http"
	"strconv"
	"strings"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ParkingService interface {
	ExploreList(ctx context.Context, f dto.ExploreFilter) ([]dto.ExploreItem, error)
	GetPublicDetails(ctx context.Context, id uuid.UUID) (*dto.ParkingDetails, error)
	CreateListing(ctx context.Context, ownerID uuid.UUID, in dto.CreateListingInput) (*aggregate.Parking, error)
	ListMySpots(ctx context.Context, ownerID uuid.UUID) ([]*aggregate.Parking, error)
	GetMySpot(ctx context.Context, ownerID, parkingID uuid.UUID) (*dto.ParkingDetails, error)
	UpdateSpotDetails(ctx context.Context, ownerID, parkingID uuid.UUID, in dto.UpdateDetailsInput) error
	UpdateLocation(ctx context.Context, ownerID, parkingID uuid.UUID, in dto.LocationInput) error
	UpdatePricing(ctx context.Context, ownerID, parkingID uuid.UUID, in dto.UpdatePricingInput) error
	UpdateRules(ctx context.Context, ownerID, parkingID uuid.UUID, in dto.UpdateRulesInput) error
	PublishListing(ctx context.Context, ownerID, parkingID uuid.UUID) error
	DeleteParking(ctx context.Context, ownerID, parkingID uuid.UUID) error
}

type ParkingHandler struct {
	svc ParkingService
	l   *zap.Logger
}

func NewParkingHandler(service ParkingService, l *zap.Logger) *ParkingHandler {
	return &ParkingHandler{service, l}
}

// GetExploreParkings godoc
//
//	@Summary		Explore parkings
//	@Description	Returns public parking listings for explore page.
//	@Tags			Parkings
//	@Produce		json
//	@Param			q			query		string	false	"Search query"
//	@Param			vehicle_type	query		string	false	"Vehicle type"
//	@Param			spot_type		query		string	false	"Spot type"
//	@Param			pricing_mode	query		string	false	"Pricing mode"
//	@Param			sort_by			query		string	false	"Sort field"
//	@Param			lat				query		number	false	"Latitude"
//	@Param			lng				query		number	false	"Longitude"
//	@Param			radius_m		query		number	false	"Search radius meters"
//	@Param			price_min		query		number	false	"Minimum price"
//	@Param			price_max		query		number	false	"Maximum price"
//	@Success		200			{object}	response.Response		"Explore parkings"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings [get]
func (h *ParkingHandler) GetExploreParkings(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetExploreParkings")
	filter, err := parseExploreFilter(c)
	if err != nil {
		return badRequest(c, logging, err, "failed to parse explore filter")
	}

	var items []dto.ExploreItem
	items, err = h.svc.ExploreList(c.Request().Context(), filter)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("explore parkings fetched", zap.Int("count", len(items)))
	return c.JSON(http.StatusOK, response.NewOkResponse("explore parkings fetched", response.ExploreItemsFromService(items)))
}

// GetPublicParkingDetails godoc
//
//	@Summary		Public parking details
//	@Description	Returns public details for one parking listing.
//	@Tags			Parkings
//	@Produce		json
//	@Param			id	path		string				true	"Parking ID (UUID)"
//	@Success		200	{object}	response.Response		"Parking details"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{id} [get]
func (h *ParkingHandler) GetPublicParkingDetails(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetPublicParkingDetails")
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking id")
	}

	details, err := h.svc.GetPublicDetails(c.Request().Context(), id)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("public parking details fetched", zap.String("parking_id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("public parking details fetched", response.ParkingDetailsFromService(details)))
}

// CreateParkingListing godoc
//
//	@Summary		Create parking listing
//	@Description	Creates a new parking listing for an owner.
//	@Tags			Parkings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			request	body		request.CreateParking		true	"Create parking payload"
//	@Success		201		{object}	response.Response		"Created"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings [post]
func (h *ParkingHandler) CreateParkingListing(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateParkingListing")
	var req request.CreateParking
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}

	ownerID, err := uuid.Parse(strings.TrimSpace(req.OwnerID))
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	in := dto.CreateListingInput{
		Title:          strings.TrimSpace(req.Title),
		Description:    req.Description,
		SpotType:       req.SpotType,
		MaxVehicleSize: req.MaxVehicleSize,
		Location: dto.LocationInput{
			Address:   strings.TrimSpace(req.Location.Address),
			Latitude:  req.Location.Latitude,
			Longitude: req.Location.Longitude,
		},
		Pricing: dto.PricingInput{
			HourlyRate:                  req.Pricing.HourlyRate,
			DailyRate:                   req.Pricing.DailyRate,
			MinimumBookingDurationHours: req.Pricing.MinimumBookingDurationHours,
		},
		Rules: dto.RulesInput{
			NoOvernightParking:        req.Rules.NoOvernightParking,
			OvernightRemovalTime:      req.Rules.OvernightRemovalTime,
			RequiresCallBeforeArrival: req.Rules.RequiresCallBeforeArrival,
			CallBeforeArrivalMinutes:  req.Rules.CallBeforeArrivalMinutes,
			RequiresEntryCode:         req.Rules.RequiresEntryCode,
			EntryCode:                 req.Rules.EntryCode,
			EntryInstructions:         req.Rules.EntryInstructions,
		},
	}

	parking, err := h.svc.CreateListing(c.Request().Context(), ownerID, in)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking created", zap.String("parking_id", parking.ID.UUID().String()), zap.String("owner_id", ownerID.String()))
	return c.JSON(http.StatusCreated, response.NewOkResponse("parking created", response.ParkingFromEntity(parking)))
}

// ListOwnerParkings godoc
//
//	@Summary		List owner parkings
//	@Description	Returns all parking listings for the provided owner.
//	@Tags			Parkings
//	@Produce		json
//	@Security		parkly_access
//	@Param			owner_id	query		string					true	"Owner ID (UUID)"
//	@Success		200			{object}	response.Response			"Owner parkings fetched"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner [get]
func (h *ParkingHandler) ListOwnerParkings(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ListOwnerParkings")

	var req request.ListOwnerParkings
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request query")
	}
	if err := c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request query")
	}

	ownerID, err := uuid.Parse(strings.TrimSpace(req.OwnerID))
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	parkings, err := h.svc.ListMySpots(c.Request().Context(), ownerID)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("owner parkings fetched", zap.String("owner_id", ownerID.String()), zap.Int("count", len(parkings)))
	return c.JSON(http.StatusOK, response.NewOkResponse("owner parkings fetched", response.ParkingsFromEntities(parkings)))
}

// GetOwnerParkingDetails godoc
//
//	@Summary		Owner parking details
//	@Description	Returns full parking details for a specific owner's listing.
//	@Tags			Parkings
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			owner_id	query		string					true	"Owner ID (UUID)"
//	@Success		200			{object}	response.Response			"Parking details"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id} [get]
func (h *ParkingHandler) GetOwnerParkingDetails(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetOwnerParkingDetails")

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	var req request.GetOwnerParkingDetails
	if err = c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request query")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request query")
	}

	ownerID, err := uuid.Parse(strings.TrimSpace(req.OwnerID))
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	details, err := h.svc.GetMySpot(c.Request().Context(), ownerID, parkingID)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("owner parking details fetched", zap.String("owner_id", ownerID.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("owner parking details fetched", response.ParkingDetailsFromService(details)))
}

// UpdateParkingDetails godoc
//
//	@Summary		Update parking details
//	@Description	Updates title, description, and classification fields.
//	@Tags			Parkings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingDetails	true	"Update details payload (includes owner_id)"
//	@Success		200			{object}	response.Response			"Updated"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id}/details [patch]
func (h *ParkingHandler) UpdateParkingDetails(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingDetails")
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	var req request.UpdateParkingDetails
	if err = c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}

	ownerID, err := uuid.Parse(strings.TrimSpace(req.OwnerID))
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	in := dto.UpdateDetailsInput{
		Title:          req.Title,
		Description:    req.Description,
		SpotType:       req.SpotType,
		MaxVehicleSize: req.MaxVehicleSize,
	}

	if err = h.svc.UpdateSpotDetails(c.Request().Context(), ownerID, parkingID, in); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("parking details updated", zap.String("owner_id", ownerID.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking details updated", nil))
}

// UpdateParkingLocation godoc
//
//	@Summary		Update parking location
//	@Description	Updates parking location fields.
//	@Tags			Parkings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingLocation	true	"Update location payload (includes owner_id)"
//	@Success		200			{object}	response.Response			"Updated"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id}/location [patch]
func (h *ParkingHandler) UpdateParkingLocation(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingLocation")
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	var req request.UpdateParkingLocation
	if err = c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}

	ownerID, err := uuid.Parse(strings.TrimSpace(req.OwnerID))
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	in := dto.LocationInput{Address: strings.TrimSpace(req.Address), Latitude: req.Latitude, Longitude: req.Longitude}
	if err = h.svc.UpdateLocation(c.Request().Context(), ownerID, parkingID, in); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking location updated", zap.String("owner_id", ownerID.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking location updated", nil))
}

// UpdateParkingPricing godoc
//
//	@Summary		Update parking pricing
//	@Description	Updates parking rates and booking duration constraints.
//	@Tags			Parkings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingPricing	true	"Update pricing payload (includes owner_id)"
//	@Success		200			{object}	response.Response			"Updated"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id}/pricing [patch]
func (h *ParkingHandler) UpdateParkingPricing(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingPricing")
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	var req request.UpdateParkingPricing
	if err = c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}

	ownerID, err := uuid.Parse(strings.TrimSpace(req.OwnerID))
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	in := dto.UpdatePricingInput{HourlyRate: req.HourlyRate, DailyRate: req.DailyRate, MinimumBookingDurationHours: req.MinimumBookingDurationHours}
	if err = h.svc.UpdatePricing(c.Request().Context(), ownerID, parkingID, in); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking pricing updated", zap.String("owner_id", ownerID.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking pricing updated", nil))
}

// UpdateParkingRules godoc
//
//	@Summary		Update parking rules
//	@Description	Updates parking access and house rules.
//	@Tags			Parkings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingRules	true	"Update rules payload (includes owner_id)"
//	@Success		200			{object}	response.Response			"Updated"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id}/rules [patch]
func (h *ParkingHandler) UpdateParkingRules(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingRules")
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	var req request.UpdateParkingRules
	if err = c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}

	ownerID, err := uuid.Parse(strings.TrimSpace(req.OwnerID))
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	in := dto.UpdateRulesInput{
		NoOvernightParking:        req.NoOvernightParking,
		OvernightRemovalTime:      req.OvernightRemovalTime,
		RequiresCallBeforeArrival: req.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:  req.CallBeforeArrivalMinutes,
		RequiresEntryCode:         req.RequiresEntryCode,
		EntryCode:                 req.EntryCode,
		EntryInstructions:         req.EntryInstructions,
	}

	if err = h.svc.UpdateRules(c.Request().Context(), ownerID, parkingID, in); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking rules updated", zap.String("owner_id", ownerID.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking rules updated", nil))
}

// PublishParking godoc
//
//	@Summary		Publish parking listing
//	@Description	Publishes a parking listing for an owner.
//	@Tags			Parkings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.PublishParking		true	"Publish payload (includes owner_id)"
//	@Success		200			{object}	response.Response			"Published"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id}/publish [patch]
func (h *ParkingHandler) PublishParking(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "PublishParking")
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	var req request.PublishParking
	if err = c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}

	ownerID, err := uuid.Parse(strings.TrimSpace(req.OwnerID))
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	if err = h.svc.PublishListing(c.Request().Context(), ownerID, parkingID); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking listing published", zap.String("owner_id", ownerID.String()), zap.String("parking_id", parkingID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking listing published", nil))
}

// DeleteParking godoc
//
//	@Summary		Delete parking listing
//	@Description	Deletes parking listing by ID (admin endpoint).
//	@Tags			Parkings
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string				true	"Parking ID (UUID)"
//	@Success		200	{object}	response.Response		"Deleted"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403	{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		501	{object}	response.APIErrorResponse	"Not implemented"
//	@Router			/admin/parkings/{id} [delete]
func (h *ParkingHandler) DeleteParking(c echo.Context) error {
	loggerWithUsecase(h.l, "DeleteParking").Warn("endpoint not implemented")
	return c.JSON(http.StatusNotImplemented, response.NewErrorResponse(nil, "parking deletion endpoint is not implemented yet"))
}

func parseExploreFilter(c echo.Context) (dto.ExploreFilter, error) {
	filter := dto.ExploreFilter{
		Query:       strings.TrimSpace(c.QueryParam("q")),
		VehicleType: strings.TrimSpace(c.QueryParam("vehicle_type")),
		SpotType:    strings.TrimSpace(c.QueryParam("spot_type")),
		PricingMode: strings.TrimSpace(c.QueryParam("pricing_mode")),
		SortBy:      strings.TrimSpace(c.QueryParam("sort_by")),
	}

	lat, err := parseOptionalFloat(c.QueryParam("lat"), "lat")
	if err != nil {
		return filter, err
	}
	lng, err := parseOptionalFloat(c.QueryParam("lng"), "lng")
	if err != nil {
		return filter, err
	}
	radiusM, err := parseOptionalFloat(c.QueryParam("radius_m"), "radius_m")
	if err != nil {
		return filter, err
	}
	priceMin, err := parseOptionalFloat(c.QueryParam("price_min"), "price_min")
	if err != nil {
		return filter, err
	}
	priceMax, err := parseOptionalFloat(c.QueryParam("price_max"), "price_max")
	if err != nil {
		return filter, err
	}

	filter.Lat = lat
	filter.Lng = lng
	if radiusM != nil {
		filter.RadiusM = *radiusM
	}
	filter.PriceMin = priceMin
	filter.PriceMax = priceMax

	return filter, nil
}

func parseOptionalFloat(value, name string) (*float64, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return nil, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil, fmt.Errorf("%s must be a number", name)
	}
	return &v, nil
}
