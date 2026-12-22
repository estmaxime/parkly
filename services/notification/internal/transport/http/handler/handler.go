// Package handler implements the notification API, the generated
// oapi.StrictServerInterface, on top of the service layer.
package handler

import (
	"context"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/notification/internal/transport/http/oapi"
)

// DeviceService registers and removes the devices that get pushes.
type DeviceService interface {
	RegisterPushToken(ctx context.Context, userID uuid.UUID, deviceID, token, provider, platform, appVersion string) error
	RemoveDevice(ctx context.Context, userID uuid.UUID, deviceID string) error
}

// Handler serves every operation of api/openapi.yaml.
type Handler struct {
	devices DeviceService
}

var _ oapi.StrictServerInterface = (*Handler)(nil)

// New returns a Handler backed by devices.
func New(devices DeviceService) *Handler {
	return &Handler{devices: devices}
}
