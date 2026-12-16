package response

import "github.com/PureTeamLead/parkly/internal/domain/aggregate"

type ParkingPhotoResponse struct {
	ID        string `json:"id"`
	ParkingID string `json:"parking_id"`
	IsCover   bool   `json:"is_cover"`
	SortOrder int    `json:"sort_order"`
}

func ParkingPhotoFromEntity(p *aggregate.ParkingPhoto) ParkingPhotoResponse {
	return ParkingPhotoResponse{
		ID:        p.ID.String(),
		ParkingID: p.ParkingID.String(),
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

type ParkingPhotoUploadURLResponse struct {
	PhotoID   string `json:"photo_id"`
	UploadURL string `json:"upload_url"`
}

type ParkingPhotoDownloadURLResponse struct {
	PhotoID     string `json:"photo_id"`
	DownloadURL string `json:"download_url"`
}
