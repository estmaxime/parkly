package request

type OAuthLoginRequest struct {
	DeviceID string `json:"device_id" validate:"required,max=255"`
	IDToken  string `json:"id_token"  validate:"required"`
}
