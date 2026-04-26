package request

type CreateReview struct {
	ParkingID       string  `json:"parking_id"       validate:"required,uuid4"`
	Rating          int     `json:"rating"           validate:"required,gte=1,lte=5"`
	ReviewText      *string `json:"review_text"`
	EasyAccess      bool    `json:"easy_access"`
	Safe            bool    `json:"safe"`
	AccurateListing bool    `json:"accurate_listing"`
	GreatHost       bool    `json:"great_host"`
	Clean           bool    `json:"clean"`
}

type GetReviewByID struct {
	ID string `param:"id" validate:"required,uuid"`
}

type GetReviewsByParking struct {
	ParkingID string `param:"parking_id" validate:"required,uuid"`
}

type DeleteReview struct {
	ID string `param:"id" validate:"required,uuid"`
}
