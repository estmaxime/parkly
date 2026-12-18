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

// CountParkings godoc
//
//	@Summary		Count parkings (admin)
//	@Description	Returns total parking listings count.
//	@Tags			Parkings
//	@Produce		json
//	@Security		parkly_access
//	@Success		200	{object}	response.Response{attached=response.CountResponse}	"Parkings count fetched"
//	@Failure		401	{object}	response.APIErrorResponse		"Unauthorized"
//	@Failure		403	{object}	response.APIErrorResponse		"Forbidden"
//	@Failure		500	{object}	response.APIErrorResponse		"Internal server error"
//	@Router			/admin/parkings/count [get]
func (h *ParkingHandler) CountParkings(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CountParkings")

	count, err := h.svc.CountParkings(c.Request().Context())
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("counted parkings", zap.Int64("count", count))
	return c.JSON(http.StatusOK, response.NewOkResponse("Parkings count fetched", response.CountResponse{Count: count}))
}

// ListExploreParking godoc
//
//	@Summary		Explore parkings
//	@Description	Returns public parking listings filtered by location, vehicle type, spot type, price range and sort order. Optionally filters by availability during a specified time window.
//	@Tags			Parkings
//	@Produce		json
//	@Param			latitude		query		number	true	"Latitude (-90 to 90)"
//	@Param			longitude		query		number	true	"Longitude (-180 to 180)"
//	@Param			radius_m		query		number	false	"Search radius in metres (> 0)"
//	@Param			query			query		string	false	"Free-text search query (max 255)"
//	@Param			vehicle_type	query		string	false	"Max vehicle size (compact | suv | van)"
//	@Param			spot_type		query		string	false	"Spot type (driveway | garage | street)"
//	@Param			price_min		query		number	false	"Minimum hourly price (> 0)"
//	@Param			price_max		query		number	false	"Maximum hourly price (> 0)"
//	@Param			sort_by			query		string	false	"Sort field (price | rating | distance | created_at)"
//	@Param			desc			query		boolean	false	"Sort in descending order (default ascending)"
//	@Param			start_time		query		string	false	"Booking window start (RFC3339). Both start_time and end_time required for availability filtering."
//	@Param			end_time		query		string	false	"Booking window end (RFC3339). Both start_time and end_time required for availability filtering."
//	@Param			limit			query		integer	false	"Page size (>= 1, default 50)"
//	@Param			offset			query		integer	false	"Page offset (>= 0, default 0)"
//	@Success		200				{object}	response.Response		"Explore parkings list"
//	@Failure		400				{object}	response.APIErrorResponse	"Bad request"
//	@Failure		500				{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings [get]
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

// GetSpot godoc
//
//	@Summary		All public parking details
//	@Description	Returns public details for one parking listing, including photo IDs. The entry code is never included.
//	@Tags			Parkings
//	@Produce		json
//	@Param			id	path		string				true	"Parking ID (UUID)"
//	@Success		200	{object}	response.Response{attached=response.ParkingResponse}	"Parking details"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{id} [get]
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

// CreateParkingListing godoc
//
//	@Summary		Create parking listing
//	@Description	Creates a new parking listing. Owner ID is taken from JWT.
//	@Tags			Parkings
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		parkly_access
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
//	@Param			overnight_removal_time			formData	string	false	"Overnight removal time (HH:mm)"
//	@Param			requires_call_before_arrival	formData	boolean	false	"Requires call before arrival"
//	@Param			call_before_arrival_minutes		formData	integer	false	"Call before arrival minutes"
//	@Param			requires_entry_code				formData	boolean	false	"Requires entry code"
//	@Param			entry_code						formData	string	false	"Entry code"
//	@Param			entry_instructions				formData	string	false	"Entry instructions"
//	@Success		201		{object}	response.Response		"Created"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings [post]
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

// ListParking godoc
//
//	@Summary		List parkings with complete details
//	@Description	Returns all parking listings for the authenticated owner.
//	@Tags			Parkings
//	@Produce		json
//	@Security		parkly_access
//	@Param			limit	query		integer					false	"Page size (default 10)"
//	@Param			offset	query		integer					false	"Page offset (default 0)"
//	@Success		200		{object}	response.Response		"Owner parkings fetched"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner [get]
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

// ListOwnerParkingsFull godoc
//
//	@Summary		List owner parkings with full details
//	@Description	Returns complete parking details (all fields + stats + photo IDs) for all of the authenticated owner's listings.
//	@Tags			Parkings
//	@Produce		json
//	@Security		parkly_access
//	@Param			limit	query		integer					false	"Page size (default 10)"
//	@Param			offset	query		integer					false	"Page offset (default 0)"
//	@Success		200		{object}	response.Response{attached=[]response.ParkingResponse}	"Owner full parkings fetched"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/full [get]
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

// GetParking godoc
//
//	@Summary		Get parking with details (owner)
//	@Description	Returns full parking details for one of the authenticated owner's listings, including photo IDs.
//	@Tags			Parkings
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string				true	"Parking ID (UUID)"
//	@Success		200			{object}	response.Response{attached=response.ParkingResponse}	"Parking details"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id} [get]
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

// UpdateParkingDetails godoc
//
//	@Summary		Update parking details
//	@Description	Updates title, description, and classification fields. Owner ID comes from JWT.
//	@Tags			Parkings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingDetails	true	"Update details payload"
//	@Success		200			{object}	response.Response		"Updated"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id}/details [patch]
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

// UpdateParkingLocation godoc
//
//	@Summary		Update parking location
//	@Description	Updates parking location fields. Owner ID comes from JWT.
//	@Tags			Parkings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingLocation	true	"Update location payload"
//	@Success		200			{object}	response.Response		"Updated"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id}/location [patch]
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

// UpdateParkingPricing godoc
//
//	@Summary		Update parking pricing
//	@Description	Updates parking rates. Owner ID comes from JWT.
//	@Tags			Parkings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingPricing	true	"Update pricing payload"
//	@Success		200			{object}	response.Response		"Updated"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id}/pricing [patch]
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

// UpdateParkingRules godoc
//
//	@Summary		Update parking rules
//	@Description	Updates parking access rules. Owner ID comes from JWT.
//	@Tags			Parkings
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingRules	true	"Update rules payload"
//	@Success		200			{object}	response.Response		"Updated"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id}/rules [patch]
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

// DeleteParking godoc
//
//	@Summary		Delete parking listing (owner)
//	@Description	Deletes the authenticated owner's parking listing.
//	@Tags			Parkings
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string				true	"Parking ID (UUID)"
//	@Success		200			{object}	response.Response		"Deleted"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401			{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/owner/{parking_id} [delete]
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

// AdminDeleteParking godoc
//
//	@Summary		Delete parking listing (admin)
//	@Description	Deletes any parking listing by ID without ownership check.
//	@Tags			Parkings
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string				true	"Parking ID (UUID)"
//	@Success		200	{object}	response.Response		"Deleted"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/admin/parkings/{id} [delete]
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
