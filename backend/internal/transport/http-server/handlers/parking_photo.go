package handlers

import (
	"net/http"
	"strings"

	requestdto "parkly-backend/internal/transport/http-server/dto/request"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) AddParkingPhoto(c echo.Context) error {
	var req requestdto.AddParkingPhotoRequest
	if err := c.Bind(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return badRequest(c, "invalid request body")
	}

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, err.Error())
	}
	ownerID, err := parseUUIDFromParamOrFallback(c, "owner_id", req.OwnerID)
	if err != nil {
		return badRequest(c, err.Error())
	}

	photo, err := h.parkingPhotoService.AddPhoto(c.Request().Context(), ownerID, parkingID, req.Image)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusCreated, photo)
}

func (h *Handler) UpdateParkingPhoto(c echo.Context) error {
	var req requestdto.UpdateParkingPhotoRequest
	if err := c.Bind(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return badRequest(c, "invalid request body")
	}

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, err.Error())
	}
	photoID, err := parseUUIDParam(c, "photo_id")
	if err != nil {
		return badRequest(c, err.Error())
	}
	ownerID, err := parseUUIDFromParamOrFallback(c, "owner_id", req.OwnerID)
	if err != nil {
		return badRequest(c, err.Error())
	}

	if err := h.parkingPhotoService.UpdatePhoto(c.Request().Context(), ownerID, parkingID, photoID, req.IsCover, req.SortOrder); err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "parking photo updated"})
}

func (h *Handler) DeleteParkingPhoto(c echo.Context) error {
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, err.Error())
	}
	photoID, err := parseUUIDParam(c, "photo_id")
	if err != nil {
		return badRequest(c, err.Error())
	}
	ownerID, err := parseUUIDFromParamOrFallback(c, "owner_id", c.QueryParam("owner_id"))
	if err != nil {
		return badRequest(c, err.Error())
	}

	if err := h.parkingPhotoService.DeletePhoto(c.Request().Context(), ownerID, parkingID, photoID); err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "parking photo deleted"})
}

func parseUUIDFromParamOrFallback(c echo.Context, paramName, fallback string) (uuid.UUID, error) {
	if raw := strings.TrimSpace(c.Param(paramName)); raw != "" {
		return parseUUIDField(paramName, raw)
	}
	return parseUUIDField(paramName, fallback)
}

