package request

type AddParkingPhotoRequest struct {
	OwnerID string `json:"owner_id"`
	Image   []byte `json:"image"`
}

type UpdateParkingPhotoRequest struct {
	OwnerID   string `json:"owner_id"`
	IsCover   *bool  `json:"is_cover"`
	SortOrder *int   `json:"sort_order"`
}
