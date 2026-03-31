package request

type AddParkingPhoto struct {
	OwnerID string `json:"owner_id" validate:"required,uuid"`
	Image   []byte `json:"image" validate:"required,min=1"`
}

type UpdateParkingPhoto struct {
	OwnerID   string `json:"owner_id" validate:"required,uuid"`
	PhotoID   string `json:"photo_id" validate:"required,uuid"`
	IsCover   *bool  `json:"is_cover"`
	SortOrder *int   `json:"sort_order" validate:"omitempty,gte=1"`
}

type DeleteParkingPhoto struct {
	OwnerID string `json:"owner_id" validate:"required,uuid"`
	PhotoID string `json:"photo_id" validate:"required,uuid"`
}
