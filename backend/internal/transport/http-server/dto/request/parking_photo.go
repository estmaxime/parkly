package request

type UpdateParkingPhoto struct {
	PhotoID   string `json:"photo_id" validate:"required,uuid"`
	IsCover   *bool  `json:"is_cover"`
	SortOrder *int   `json:"sort_order" validate:"omitempty,gte=1"`
}

type DeleteParkingPhoto struct {
	PhotoID string `json:"photo_id" validate:"required,uuid"`
}

type ReorderParkingPhotos struct {
	PhotoIDs []string `json:"photo_ids" validate:"required,min=1,max=5,dive,uuid"`
}
