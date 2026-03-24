package request

type AddParkingPhotoRequest struct {
	//OwnerID string `json:"owner_id" validate:"omitempty,uuid"`
	Image []byte `json:"image"    validate:"required,min=1"`
}

type UpdateParkingPhotoRequest struct {
	//OwnerID   string `json:"owner_id"   validate:"omitempty,uuid"`
	IsCover   *bool `json:"is_cover"`
	SortOrder *int  `json:"sort_order" validate:"omitempty,gte=1"`
}
