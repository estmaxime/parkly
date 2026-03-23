package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) AddParkingPhoto(c echo.Context) error {
	var req request.AddParkingPhotoRequest
	if err := c.Bind(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, h.logger, err, "invalid parking_id")
	}
	ownerID, err := parseUUIDFromParamOrFallback(c, "owner_id", req.OwnerID)
	if err != nil {
		return badRequest(c, h.logger, err, "invalid owner_id")
	}

	photo, err := h.parkingPhotoService.AddPhoto(c.Request().Context(), ownerID, parkingID, req.Image)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusCreated, photo)
}

func (h *Handler) UpdateParkingPhoto(c echo.Context) error {
	var req request.UpdateParkingPhotoRequest
	if err := c.Bind(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return badRequest(c, h.logger, err, "invalid request body")
	}

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, h.logger, err, "invalid parking_id")
	}
	photoID, err := parseUUIDParam(c, "photo_id")
	if err != nil {
		return badRequest(c, h.logger, err, "invalid photo_id")
	}
	ownerID, err := parseUUIDFromParamOrFallback(c, "owner_id", req.OwnerID)
	if err != nil {
		return badRequest(c, h.logger, err, "invalid owner_id")
	}

	if err := h.parkingPhotoService.UpdatePhoto(c.Request().Context(), ownerID, parkingID, photoID, req.IsCover, req.SortOrder); err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "parking photo updated"})
}

func (h *Handler) DeleteParkingPhoto(c echo.Context) error {
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, h.logger, err, "invalid parking_id")
	}
	photoID, err := parseUUIDParam(c, "photo_id")
	if err != nil {
		return badRequest(c, h.logger, err, "invalid photo_id")
	}
	ownerID, err := parseUUIDFromParamOrFallback(c, "owner_id", c.QueryParam("owner_id"))
	if err != nil {
		return badRequest(c, h.logger, err, "invalid owner_id")
	}

	if err := h.parkingPhotoService.DeletePhoto(c.Request().Context(), ownerID, parkingID, photoID); err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "parking photo deleted"})
}

func parseUUIDFromParamOrFallback(c echo.Context, paramName, fallback string) (uuid.UUID, error) {
	raw := strings.TrimSpace(c.Param(paramName))
	if raw == "" {
		raw = strings.TrimSpace(fallback)
	}
	if raw == "" {
		return uuid.Nil, fmt.Errorf("%s is required", paramName)
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s must be a valid UUID", paramName)
	}
	return id, nil
}
