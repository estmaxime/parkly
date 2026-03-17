package response

type ReviewResponse struct {
	ID              string  `json:"id"`
	ParkingID       string  `json:"parking_id"`
	UserID          string  `json:"user_id"`
	Rating          int     `json:"rating"`
	ReviewText      *string `json:"review_text,omitempty"`
	EasyAccess      bool    `json:"easy_access"`
	Safe            bool    `json:"safe"`
	AccurateListing bool    `json:"accurate_listing"`
	GreatHost       bool    `json:"great_host"`
	Clean           bool    `json:"clean"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}
