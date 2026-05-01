package request

type RegisterPushToken struct {
	DeviceID   string `json:"device_id"   validate:"required,max=255"`
	Token      string `json:"token"       validate:"required,max=512"`
	Provider   string `json:"provider"    validate:"required,oneof=expo"`
	Platform   string `json:"platform"    validate:"required,oneof=ios android"`
	AppVersion string `json:"app_version" validate:"omitempty,max=64"`
}

type DeletePushToken struct {
	DeviceID string `json:"device_id" validate:"required,max=255"`
	Token    string `json:"token"     validate:"required,max=512"`
	Provider string `json:"provider"  validate:"required,oneof=expo"`
}
