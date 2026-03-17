package response

type ParkingPhotoResponse struct {
	ID        string `json:"id"`
	ParkingID string `json:"parking_id"`
	Image     []byte `json:"image"`
	IsCover   bool   `json:"is_cover"`
	SortOrder int    `json:"sort_order"`
}
