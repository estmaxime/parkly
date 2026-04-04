package response

import "github.com/PureTeamLead/parkly/internal/domain/aggregate"

type ParkingPhotoResponse struct {
	ID        string `json:"id"`
	ParkingID string `json:"parking_id"`
	Image     []byte `json:"image"` // base64-encoded in JSON output (format: byte)
	IsCover   bool   `json:"is_cover"`
	SortOrder int    `json:"sort_order"`
}

func ParkingPhotoFromEntity(p *aggregate.ParkingPhoto) ParkingPhotoResponse {
	return ParkingPhotoResponse{
		ID:        p.ID.String(),
		ParkingID: p.ParkingID.String(),
		Image:     p.Image,
		IsCover:   p.IsCover,
		SortOrder: p.SortOrder,
	}
}

func ParkingPhotosFromEntities(photos []*aggregate.ParkingPhoto) []ParkingPhotoResponse {
	resp := make([]ParkingPhotoResponse, 0, len(photos))
	for _, p := range photos {
		resp = append(resp, ParkingPhotoFromEntity(p))
	}
	return resp
}