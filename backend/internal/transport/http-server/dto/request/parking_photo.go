package request

type AddParkingPhoto struct {
	ParkingID string `param:"parking_id" validate:"required,uuid"`
}

type PhotoParam struct {
	PhotoID string `param:"photo_id" validate:"required,uuid"`
}

type CreateParkingPhotoUploadURL struct {
	ParkingID   string `param:"parking_id"  validate:"required,uuid"`
	ContentType string `json:"content_type" validate:"required"`
}

type ConfirmParkingPhotoUpload struct {
	ParkingID   string `param:"parking_id"  validate:"required,uuid"`
	PhotoID     string `json:"photo_id"     validate:"required,uuid"`
	ContentType string `json:"content_type" validate:"required"`
}

type UpdateParkingPhoto struct {
	ParkingID string `param:"parking_id" validate:"required,uuid"`
	PhotoID   string `json:"photo_id"    validate:"required,uuid"`
	IsCover   *bool  `json:"is_cover"`
	SortOrder *int   `json:"sort_order"  validate:"omitempty,gte=1"`
}

type DeleteParkingPhoto struct {
	ParkingID string `param:"parking_id" validate:"required,uuid"`
	PhotoID   string `json:"photo_id"    validate:"required,uuid"`
}

type ReorderParkingPhotos struct {
	ParkingID string   `param:"parking_id" validate:"required,uuid"`
	PhotoIDs  []string `json:"photo_ids"   validate:"required,min=1,max=10,dive,uuid"`
}

type BulkAddParkingPhotos struct {
	ParkingID string `param:"parking_id" validate:"required,uuid"`
}
