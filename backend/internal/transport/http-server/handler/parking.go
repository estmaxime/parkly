package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type ParkingService interface {
	ExploreList(ctx context.Context, f dto.ExploreFilter) ([]dto.ExploreItem, error)
	ExploreMap(ctx context.Context, f dto.MapExploreFilter) (*dto.MapExploreResponse, error)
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
//	@Description	Returns public parking listings for explore page. In mode=list, attached is a list of spot summaries. In mode=map, attached is {meta, items} where items are spot or cluster entries.
//	@Tags			Parkings
//	@Produce		json
//	@Param			mode		query		string	false	"Explore mode: list|map"	Enums(list,map)
//	@Param			q			query		string	false	"Search query"
//	@Param			vehicle_type	query		string	false	"Vehicle type"
//	@Param			spot_type		query		string	false	"Spot type"
//	@Param			pricing_mode	query		string	false	"Pricing mode"
//	@Param			start_at		query		string	false	"Availability start (RFC3339). Must be paired with end_at"
//	@Param			end_at			query		string	false	"Availability end (RFC3339). Must be paired with start_at"
//	@Param			sort_by			query		string	false	"Sort field"
//	@Param			lat				query		number	false	"Latitude"
//	@Param			lng				query		number	false	"Longitude"
//	@Param			radius_m		query		number	false	"Search radius meters"
//	@Param			price_min		query		number	false	"Minimum price"
//	@Param			price_max		query		number	false	"Maximum price"
//	@Param			sw_lat			query		number	false	"Map mode: southwest latitude"
//	@Param			sw_lng			query		number	false	"Map mode: southwest longitude"
//	@Param			ne_lat			query		number	false	"Map mode: northeast latitude"
//	@Param			ne_lng			query		number	false	"Map mode: northeast longitude"
//	@Param			zoom			query		integer	false	"Map mode: zoom level (0-22)"
//	@Success		200			{object}	response.Response		"Explore parkings"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings [get]
func (h *ParkingHandler) GetExploreParkings(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetExploreParkings")
	mode, err := parseExploreMode(c)
	if err != nil {
		return badRequest(c, logging, err, err.Error())
	}

	switch mode {
	case dto.ExploreModeMap:
		filter, parseErr := parseMapExploreFilter(c)
		if parseErr != nil {
			return badRequest(c, logging, parseErr, parseErr.Error())
		}

		mapResponse, svcErr := h.svc.ExploreMap(c.Request().Context(), filter)
		if svcErr != nil {
			return handleError(c, svcErr, logging)
		}

		logging.Info("explore map fetched", zap.Int("count", len(mapResponse.Items)), zap.Int("zoom", mapResponse.Meta.Zoom), zap.Int("total_candidates", mapResponse.Meta.TotalCandidates))
		return c.JSON(http.StatusOK, response.NewOkResponse("explore parkings fetched", response.MapExploreFromService(mapResponse)))
	default:
		filter, parseErr := parseListExploreFilter(c)
		if parseErr != nil {
			return badRequest(c, logging, parseErr, parseErr.Error())
		}

		items, svcErr := h.svc.ExploreList(c.Request().Context(), filter)
		if svcErr != nil {
			return handleError(c, svcErr, logging)
		}
		logging.Info("explore parkings fetched", zap.Int("count", len(items)))
		return c.JSON(http.StatusOK, response.NewOkResponse("explore parkings fetched", response.ExploreItemsFromService(items)))
	}
}

// GetPublicParkingDetails godoc
//
//	@Summary		Public parking details
//	@Description	Returns public details for one published parking listing.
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
//	@Description	Creates a new parking listing. Accepts multipart/form-data. Requires 1–5 images. JWT user ID must match owner_id.
//	@Tags			Parkings
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		parkly_access
//	@Param			owner_id						formData	string	true	"Owner ID (UUID)"
//	@Param			title							formData	string	true	"Title"
//	@Param			description						formData	string	false	"Description"
//	@Param			spot_type						formData	string	true	"Spot type (driveway|garage|street)"
//	@Param			max_vehicle_size				formData	string	true	"Max vehicle size (compact|suv|van)"
//	@Param			address							formData	string	true	"Address"
//	@Param			latitude						formData	number	true	"Latitude"
//	@Param			longitude						formData	number	true	"Longitude"
//	@Param			hourly_rate						formData	number	false	"Hourly rate"
//	@Param			daily_rate						formData	number	false	"Daily rate"
//	@Param			minimum_booking_duration_hours	formData	integer	false	"Minimum booking duration hours"
//	@Param			no_overnight_parking			formData	boolean	false	"No overnight parking"
//	@Param			overnight_removal_time			formData	string	false	"Overnight removal time (RFC3339)"
//	@Param			requires_call_before_arrival	formData	boolean	false	"Requires call before arrival"
//	@Param			call_before_arrival_minutes		formData	integer	false	"Call before arrival minutes"
//	@Param			requires_entry_code				formData	boolean	false	"Requires entry code"
//	@Param			entry_code						formData	string	false	"Entry code"
//	@Param			entry_instructions				formData	string	false	"Entry instructions"
//	@Param			images							formData	file	true	"Photo files (1–5, repeat for multiple; .jpg/.jpeg/.png only)"
//	@Success		201		{object}	response.Response		"Created"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403		{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings [post]
func (h *ParkingHandler) CreateParkingListing(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateParkingListing")

	ownerID, err := uuid.Parse(strings.TrimSpace(c.FormValue("owner_id")))
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	if err = requireJWTOwner(c, ownerID); err != nil {
		logging.Warn("forbidden: jwt user does not match owner_id", zap.Error(err), zap.String("owner_id", ownerID.String()))
		return c.JSON(http.StatusForbidden, response.NewErrorResponse(nil, err.Error()))
	}

	title := strings.TrimSpace(c.FormValue("title"))
	if title == "" {
		return badRequest(c, logging, fmt.Errorf("title is required"), "title is required")
	}

	spotType := strings.TrimSpace(c.FormValue("spot_type"))
	maxVehicleSize := strings.TrimSpace(c.FormValue("max_vehicle_size"))

	address := strings.TrimSpace(c.FormValue("address"))
	if address == "" {
		return badRequest(c, logging, fmt.Errorf("address is required"), "address is required")
	}
	latitude, err := parseRequiredFloat(c.FormValue("latitude"), "latitude")
	if err != nil {
		return badRequest(c, logging, err, err.Error())
	}
	longitude, err := parseRequiredFloat(c.FormValue("longitude"), "longitude")
	if err != nil {
		return badRequest(c, logging, err, err.Error())
	}

	hourlyRate, err := parseOptionalFloat(c.FormValue("hourly_rate"), "hourly_rate")
	if err != nil {
		return badRequest(c, logging, err, err.Error())
	}
	dailyRate, err := parseOptionalFloat(c.FormValue("daily_rate"), "daily_rate")
	if err != nil {
		return badRequest(c, logging, err, err.Error())
	}
	if !atLeastOneRateProvided(hourlyRate, dailyRate) {
		e := fmt.Errorf("at least one of hourly_rate or daily_rate is required and must be greater than 0")
		return badRequest(c, logging, e, e.Error())
	}

	minDuration := 0
	if v := strings.TrimSpace(c.FormValue("minimum_booking_duration_hours")); v != "" {
		n, parseErr := strconv.Atoi(v)
		if parseErr != nil {
			return badRequest(c, logging, parseErr, "minimum_booking_duration_hours must be an integer")
		}
		minDuration = n
	}

	noOvernight := c.FormValue("no_overnight_parking") == "true"
	reqCall := c.FormValue("requires_call_before_arrival") == "true"
	reqCode := c.FormValue("requires_entry_code") == "true"

	var callMinutes *int
	if v := strings.TrimSpace(c.FormValue("call_before_arrival_minutes")); v != "" {
		n, parseErr := strconv.Atoi(v)
		if parseErr != nil {
			return badRequest(c, logging, parseErr, "call_before_arrival_minutes must be an integer")
		}
		callMinutes = &n
	}

	var overnightRemovalTime *string
	if v := strings.TrimSpace(c.FormValue("overnight_removal_time")); v != "" {
		overnightRemovalTime = &v
	}
	var entryCode *string
	if v := strings.TrimSpace(c.FormValue("entry_code")); v != "" {
		entryCode = &v
	}
	var entryInstructions *string
	if v := strings.TrimSpace(c.FormValue("entry_instructions")); v != "" {
		entryInstructions = &v
	}

	var description *string
	if v := strings.TrimSpace(c.FormValue("description")); v != "" {
		description = &v
	}

	images, err := readMultipartImages(c)
	if err != nil {
		return badRequest(c, logging, err, err.Error())
	}

	in := dto.CreateListingInput{
		Title:          title,
		Description:    description,
		SpotType:       spotType,
		MaxVehicleSize: maxVehicleSize,
		Location: dto.LocationInput{
			Address:   address,
			Latitude:  latitude,
			Longitude: longitude,
		},
		Pricing: dto.PricingInput{
			HourlyRate:                  hourlyRate,
			DailyRate:                   dailyRate,
			MinimumBookingDurationHours: minDuration,
		},
		Rules: dto.RulesInput{
			NoOvernightParking:        noOvernight,
			OvernightRemovalTime:      overnightRemovalTime,
			RequiresCallBeforeArrival: reqCall,
			CallBeforeArrivalMinutes:  callMinutes,
			RequiresEntryCode:         reqCode,
			EntryCode:                 entryCode,
			EntryInstructions:         entryInstructions,
		},
		Images: images,
	}

	parking, err := h.svc.CreateListing(c.Request().Context(), ownerID, in)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking created", zap.String("parking_id", parking.ID.UUID().String()), zap.String("owner_id", ownerID.String()), zap.Int("photos", len(images)))
	return c.JSON(http.StatusCreated, response.NewOkResponse("parking created", response.ParkingFromEntity(parking)))
}

func readMultipartImages(c echo.Context) ([][]byte, error) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, fmt.Errorf("failed to parse multipart form: %w", err)
	}

	files, ok := form.File["images"]
	if !ok || len(files) == 0 {
		return nil, nil
	}

	images := make([][]byte, 0, len(files))
	for _, fh := range files {
		img, readErr := readAndValidateImageUpload(fh)
		if readErr != nil {
			return nil, readErr
		}
		images = append(images, img)
	}
	return images, nil
}

func atLeastOneRateProvided(hourlyRate, dailyRate *float64) bool {
	return (hourlyRate != nil && *hourlyRate > 0) || (dailyRate != nil && *dailyRate > 0)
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

func parseExploreMode(c echo.Context) (dto.ExploreMode, error) {
	modeRaw := strings.ToLower(strings.TrimSpace(c.QueryParam("mode")))
	if modeRaw == "" {
		return dto.ExploreModeList, nil
	}
	if modeRaw == string(dto.ExploreModeList) {
		return dto.ExploreModeList, nil
	}
	if modeRaw == string(dto.ExploreModeMap) {
		return dto.ExploreModeMap, nil
	}
	return "", fmt.Errorf("mode must be one of: list, map")
}

func parseListExploreFilter(c echo.Context) (dto.ExploreFilter, error) {
	filter := dto.ExploreFilter{
		Query:       strings.TrimSpace(c.QueryParam("q")),
		VehicleType: strings.TrimSpace(c.QueryParam("vehicle_type")),
		SpotType:    strings.TrimSpace(c.QueryParam("spot_type")),
		PricingMode: strings.TrimSpace(c.QueryParam("pricing_mode")),
		SortBy:      strings.TrimSpace(c.QueryParam("sort_by")),
	}

	startAt, endAt, err := parseAvailabilityWindow(c.QueryParam("start_at"), c.QueryParam("end_at"))
	if err != nil {
		return filter, err
	}

	lat, err := parseOptionalFloat(c.QueryParam("lat"), "lat")
	if err != nil {
		return filter, err
	}
	lng, err := parseOptionalFloat(c.QueryParam("lng"), "lng")
	if err != nil {
		return filter, err
	}
	if (lat == nil) != (lng == nil) {
		return filter, fmt.Errorf("lat and lng must be provided together")
	}
	if lat != nil && (*lat < -90 || *lat > 90) {
		return filter, fmt.Errorf("lat must be within [-90, 90]")
	}
	if lng != nil && (*lng < -180 || *lng > 180) {
		return filter, fmt.Errorf("lng must be within [-180, 180]")
	}

	radiusM, err := parseOptionalFloat(c.QueryParam("radius_m"), "radius_m")
	if err != nil {
		return filter, err
	}
	if radiusM != nil {
		if *radiusM < 0 {
			return filter, fmt.Errorf("radius_m must be greater than or equal to 0")
		}
		if lat == nil || lng == nil {
			return filter, fmt.Errorf("lat and lng are required when radius_m is provided")
		}
		filter.RadiusM = *radiusM
	}

	priceMin, err := parseOptionalFloat(c.QueryParam("price_min"), "price_min")
	if err != nil {
		return filter, err
	}
	priceMax, err := parseOptionalFloat(c.QueryParam("price_max"), "price_max")
	if err != nil {
		return filter, err
	}
	if priceMin != nil && priceMax != nil && *priceMin > *priceMax {
		return filter, fmt.Errorf("price_min must be less than or equal to price_max")
	}

	filter.Lat = lat
	filter.Lng = lng
	filter.PriceMin = priceMin
	filter.PriceMax = priceMax
	filter.StartAt = startAt
	filter.EndAt = endAt

	return filter, nil
}

func parseMapExploreFilter(c echo.Context) (dto.MapExploreFilter, error) {
	filter := dto.MapExploreFilter{
		Query:       strings.TrimSpace(c.QueryParam("q")),
		VehicleType: strings.TrimSpace(c.QueryParam("vehicle_type")),
		SpotType:    strings.TrimSpace(c.QueryParam("spot_type")),
		PricingMode: strings.TrimSpace(c.QueryParam("pricing_mode")),
	}

	if strings.TrimSpace(c.QueryParam("lat")) != "" ||
		strings.TrimSpace(c.QueryParam("lng")) != "" ||
		strings.TrimSpace(c.QueryParam("radius_m")) != "" ||
		strings.TrimSpace(c.QueryParam("sort_by")) != "" {
		return filter, fmt.Errorf("lat, lng, radius_m, and sort_by are only supported in mode=list")
	}

	startAt, endAt, err := parseAvailabilityWindow(c.QueryParam("start_at"), c.QueryParam("end_at"))
	if err != nil {
		return filter, err
	}
	filter.StartAt = startAt
	filter.EndAt = endAt

	priceMin, err := parseOptionalFloat(c.QueryParam("price_min"), "price_min")
	if err != nil {
		return filter, err
	}
	priceMax, err := parseOptionalFloat(c.QueryParam("price_max"), "price_max")
	if err != nil {
		return filter, err
	}
	if priceMin != nil && priceMax != nil && *priceMin > *priceMax {
		return filter, fmt.Errorf("price_min must be less than or equal to price_max")
	}
	filter.PriceMin = priceMin
	filter.PriceMax = priceMax

	swLat, err := parseRequiredFloat(c.QueryParam("sw_lat"), "sw_lat")
	if err != nil {
		return filter, err
	}
	swLng, err := parseRequiredFloat(c.QueryParam("sw_lng"), "sw_lng")
	if err != nil {
		return filter, err
	}
	neLat, err := parseRequiredFloat(c.QueryParam("ne_lat"), "ne_lat")
	if err != nil {
		return filter, err
	}
	neLng, err := parseRequiredFloat(c.QueryParam("ne_lng"), "ne_lng")
	if err != nil {
		return filter, err
	}

	// TODO: Here we need to create error, because currently we use the fmt
	if swLat < -90 || swLat > 90 || neLat < -90 || neLat > 90 {
		return filter, fmt.Errorf("sw_lat and ne_lat must be within [-90, 90]")
	}
	if swLng < -180 || swLng > 180 || neLng < -180 || neLng > 180 {
		return filter, fmt.Errorf("sw_lng and ne_lng must be within [-180, 180]")
	}
	if swLat >= neLat {
		return filter, fmt.Errorf("sw_lat must be less than ne_lat")
	}
	if swLng == neLng {
		return filter, fmt.Errorf("sw_lng and ne_lng must not be equal")
	}

	zoom, err := parseRequiredInt(c.QueryParam("zoom"), "zoom")
	if err != nil {
		return filter, err
	}
	if zoom < 0 || zoom > 22 {
		return filter, fmt.Errorf("zoom must be between 0 and 22")
	}

	filter.SWLat = swLat
	filter.SWLng = swLng
	filter.NELat = neLat
	filter.NELng = neLng
	filter.Zoom = zoom

	return filter, nil
}

func parseAvailabilityWindow(startRaw, endRaw string) (*time.Time, *time.Time, error) {
	startRaw = strings.TrimSpace(startRaw)
	endRaw = strings.TrimSpace(endRaw)
	if startRaw == "" && endRaw == "" {
		return nil, nil, nil
	}
	if startRaw == "" || endRaw == "" {
		return nil, nil, fmt.Errorf("start_at and end_at must be provided together")
	}

	startAt, err := time.Parse(time.RFC3339, startRaw)
	if err != nil {
		return nil, nil, fmt.Errorf("start_at must be RFC3339")
	}
	endAt, err := time.Parse(time.RFC3339, endRaw)
	if err != nil {
		return nil, nil, fmt.Errorf("end_at must be RFC3339")
	}
	if !startAt.Before(endAt) {
		return nil, nil, fmt.Errorf("start_at must be before end_at")
	}
	return &startAt, &endAt, nil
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

func parseRequiredFloat(value, name string) (float64, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return 0, fmt.Errorf("%s is required", name)
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number", name)
	}
	return v, nil
}

func parseRequiredInt(value, name string) (int, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return 0, fmt.Errorf("%s is required", name)
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	return v, nil
}
