package dto

import (
	"database/sql"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type ReviewDTO struct {
	ID              uuid.UUID    `db:"id"`
	ParkingID       uuid.UUID    `db:"parking_id"`
	UserID          uuid.UUID    `db:"user_id"`
	Rating          int          `db:"rating"`
	ReviewText      *string      `db:"review_text"`
	EasyAccess      bool         `db:"easy_access"`
	Safe            bool         `db:"safe"`
	AccurateListing bool         `db:"accurate_listing"`
	GreatHost       bool         `db:"great_host"`
	Clean           bool         `db:"clean"`
	CreatedAt       time.Time    `db:"created_at"`
	UpdatedAt       time.Time    `db:"updated_at"`
	DeletedAt       sql.NullTime `db:"deleted_at"`
}

func FromReviewEntity(r *aggregate.Review) *ReviewDTO {
	return &ReviewDTO{
		ID:              r.ID.UUID(),
		ParkingID:       r.ParkingID.UUID(),
		UserID:          r.UserID.UUID(),
		Rating:          r.Rating,
		ReviewText:      r.Description,
		EasyAccess:      r.Perks.EasyAccess,
		Safe:            r.Perks.Safe,
		AccurateListing: r.Perks.AccurateListing,
		GreatHost:       r.Perks.GreatHost,
		Clean:           r.Perks.Clean,
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
}

func (d *ReviewDTO) ToEntity() (*aggregate.Review, error) {
	return &aggregate.Review{
		ID:          entity.ReviewID(d.ID),
		ParkingID:   entity.ParkingID(d.ParkingID),
		UserID:      entity.UserID(d.UserID),
		Rating:      d.Rating,
		Description: d.ReviewText,
		Perks: entity.ParkingPerks{
			EasyAccess:      d.EasyAccess,
			Safe:            d.Safe,
			AccurateListing: d.AccurateListing,
			GreatHost:       d.GreatHost,
			Clean:           d.Clean,
		},
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}, nil
}
