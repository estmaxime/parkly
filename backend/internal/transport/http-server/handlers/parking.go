package handlers

import (
	"context"
	"fmt"
	"go.uber.org/zap"
	"net/http"
	"strconv"
	"strings"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/helpers"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ParkingService interface {
	ExploreList(ctx context.Context, f helpers.ExploreFilter) ([]helpers.ExploreItem, error)
	GetPublicDetails(ctx context.Context, id uuid.UUID) (*application.ParkingDetails, error)
	CreateListing(ctx context.Context, ownerID uuid.UUID, in application.CreateListingInput) (*aggregates.Parking, error)
	ListMySpots(ctx context.Context, ownerID uuid.UUID) ([]*aggregates.Parking, error)
	GetMySpot(ctx context.Context, ownerID, parkingID uuid.UUID) (*application.ParkingDetails, error)
	UpdateSpotDetails(ctx context.Context, ownerID, parkingID uuid.UUID, in application.UpdateDetailsInput) error
	UpdateLocation(ctx context.Context, ownerID, parkingID uuid.UUID, in application.UpdateLocationInput) error
	UpdatePricing(ctx context.Context, ownerID, parkingID uuid.UUID, in application.UpdatePricingInput) error
	UpdateRules(ctx context.Context, ownerID, parkingID uuid.UUID, in application.UpdateRulesInput) error
	PublishListing(ctx context.Context, ownerID, parkingID uuid.UUID) error
}

type ParkingHandler struct {
	svc ParkingService
	l   *zap.Logger
}

func NewParkingHandler(service ParkingService, l *zap.Logger) *ParkingHandler {
	return &ParkingHandler{service, l}
}

func (h *Handler) GetExploreParkings(c echo.Context) error {
	filter, err := parseExploreFilter(c)
	if err != nil {
		return badRequest(c, h.logger, err, "failed to parse explore filter")
	}

	items, err := h.parkingService.ExploreList(c.Request().Context(), filter)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, response.ExploreItemsFromService(items))
}

func (h *Handler) GetPublicParkingDetails(c echo.Context) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, h.logger, err, "invalid parking id")
	}

	details, err := h.parkingService.GetPublicDetails(c.Request().Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, response.ParkingDetailsFromService(details))
}

func (h *Handler) CreateParkingListing(c echo.Context) error {
	var req request.CreateParkingRequest
	if err := c.Bind(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}

	ownerID, err := uuid.Parse(strings.TrimSpace(req.OwnerID))
	if err != nil {
		return badRequest(c, h.logger, err, "invalid owner_id")
	}

	if !atLeastOneRateProvided(req.HourlyRate, req.DailyRate) {
		err := fmt.Errorf("at least one of hourly_rate or daily_rate is required and must be greater than 0")
		return badRequest(c, h.logger, err, err.Error())
	}

	in := application.CreateListingInput{
		Title:          strings.TrimSpace(req.Title),
		Description:    strings.TrimSpace(req.Description),
		SpotType:       req.SpotType,
		MaxVehicleSize: req.MaxVehicleSize,
		HourlyRate:     req.HourlyRate,
		DailyRate:      req.DailyRate,
	}

	parking, err := h.parkingService.CreateListing(c.Request().Context(), ownerID, in)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusCreated, response.ParkingFromEntity(parking))
}

func (h *Handler) ListOwnerParkings(c echo.Context) error {
	ownerID, err := parseUUIDParam(c, "owner_id")
	if err != nil {
		return badRequest(c, h.logger, err, "invalid owner_id")
	}

	parkings, err := h.parkingService.ListMySpots(c.Request().Context(), ownerID)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, response.ParkingsFromEntities(parkings))
}

func (h *Handler) GetOwnerParkingDetails(c echo.Context) error {
	ownerID, err := parseUUIDParam(c, "owner_id")
	if err != nil {
		return badRequest(c, h.logger, err, "invalid owner_id")
	}
	parkingID, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, h.logger, err, "invalid parking id")
	}

	details, err := h.parkingService.GetMySpot(c.Request().Context(), ownerID, parkingID)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, response.ParkingDetailsFromService(details))
}

func (h *Handler) UpdateParkingDetails(c echo.Context) error {
	ownerID, parkingID, err := parseOwnerParkingIDs(c)
	if err != nil {
		return badRequest(c, h.logger, err, "invalid path params")
	}

	var req request.UpdateParkingDetailsRequest
	if err = c.Bind(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}

	in := application.UpdateDetailsInput{
		Title:       req.Title,
		Description: req.Description,
	}

	if req.SpotType != nil {
		spotType := entities.SpotType(strings.TrimSpace(*req.SpotType))
		in.SpotType = &spotType
	}
	if req.MaxVehicleSize != nil {
		vehicleSize := entities.VehicleSize(strings.TrimSpace(*req.MaxVehicleSize))
		in.MaxVehicleSize = &vehicleSize
	}

	if err := h.parkingService.UpdateSpotDetails(c.Request().Context(), ownerID, parkingID, in); err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "parking details updated"})
}

func (h *Handler) UpdateParkingLocation(c echo.Context) error {
	ownerID, parkingID, err := parseOwnerParkingIDs(c)
	if err != nil {
		return badRequest(c, h.logger, err, "invalid path params")
	}

	var req request.UpdateParkingLocationRequest
	if err = c.Bind(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}

	in := application.UpdateLocationInput{
		Address:   strings.TrimSpace(req.Address),
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	}

	if err = h.parkingService.UpdateLocation(c.Request().Context(), ownerID, parkingID, in); err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "parking location updated"})
}

func (h *Handler) UpdateParkingPricing(c echo.Context) error {
	ownerID, parkingID, err := parseOwnerParkingIDs(c)
	if err != nil {
		return badRequest(c, h.logger, err, "invalid path params")
	}

	var req request.UpdateParkingPricingRequest
	if err = c.Bind(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}

	in := application.UpdatePricingInput{
		HourlyRate:                  req.HourlyRate,
		DailyRate:                   req.DailyRate,
		MinimumBookingDurationHours: req.MinimumBookingDurationHours,
	}

	if err := h.parkingService.UpdatePricing(c.Request().Context(), ownerID, parkingID, in); err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "parking pricing updated"})
}

func (h *Handler) UpdateParkingRules(c echo.Context) error {
	ownerID, parkingID, err := parseOwnerParkingIDs(c)
	if err != nil {
		return badRequest(c, h.logger, err, "invalid path params")
	}

	var req request.UpdateParkingRulesRequest
	if err = c.Bind(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}

	in := application.UpdateRulesInput{
		NoOvernightParking:        req.NoOvernightParking,
		OvernightRemovalTime:      req.OvernightRemovalTime,
		RequiresCallBeforeArrival: req.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:  req.CallBeforeArrivalMinutes,
		RequiresEntryCode:         req.RequiresEntryCode,
		EntryCode:                 req.EntryCode,
		EntryInstructions:         req.EntryInstructions,
	}

	if err := h.parkingService.UpdateRules(c.Request().Context(), ownerID, parkingID, in); err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "parking rules updated"})
}

func (h *Handler) PublishParking(c echo.Context) error {
	ownerID, parkingID, err := parseOwnerParkingIDs(c)
	if err != nil {
		return badRequest(c, h.logger, err, "invalid path params")
	}

	if err := h.parkingService.PublishListing(c.Request().Context(), ownerID, parkingID); err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "parking listing published"})
}

func parseOwnerParkingIDs(c echo.Context) (uuid.UUID, uuid.UUID, error) {
	ownerID, err := parseUUIDParam(c, "owner_id")
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	parkingID, err := parseUUIDParam(c, "id")
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	return ownerID, parkingID, nil
}

func parseExploreFilter(c echo.Context) (helpers.ExploreFilter, error) {
	filter := helpers.ExploreFilter{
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

func atLeastOneRateProvided(hourly, daily *float64) bool {
	if hourly != nil && *hourly > 0 {
		return true
	}
	if daily != nil && *daily > 0 {
		return true
	}
	return false
}
