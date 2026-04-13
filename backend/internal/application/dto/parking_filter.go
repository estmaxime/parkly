package dto

import "github.com/google/uuid"

type ExploreParkingFilter struct {
	OwnerID     *uuid.UUID
	Query       *string // here could be address, desc, title...
	Lat         float64
	Lng         float64
	RadiusM     *float64
	VehicleType *string
	SpotType    *string
	PriceMin    *float64
	PriceMax    *float64 // needed?
	SortBy      string   // do the sort in sql query
	Desc        bool
	// OwnerView skips the cover-photo INNER JOIN so owners can see listings without photos.
	OwnerView bool
}
