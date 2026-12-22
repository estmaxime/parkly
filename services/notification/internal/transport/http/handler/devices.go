package handler

import (
	"context"

	"github.com/estmaxime/parkly/services/notification/internal/transport/http/oapi"
)

// RegisterDevice implements PUT /v1/notifications/devices/{device_id}.
func (h *Handler) RegisterDevice(
	ctx context.Context,
	request oapi.RegisterDeviceRequestObject,
) (oapi.RegisterDeviceResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	body := request.Body

	appVersion := ""
	if body.AppVersion != nil {
		appVersion = *body.AppVersion
	}

	err = h.devices.RegisterPushToken(ctx, userID, request.DeviceId,
		body.Token, string(body.Provider), string(body.Platform), appVersion)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.RegisterDevice204Response{}, nil
}

// RemoveDevice implements DELETE /v1/notifications/devices/{device_id}.
func (h *Handler) RemoveDevice(
	ctx context.Context,
	request oapi.RemoveDeviceRequestObject,
) (oapi.RemoveDeviceResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.devices.RemoveDevice(ctx, userID, request.DeviceId); err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.RemoveDevice204Response{}, nil
}
