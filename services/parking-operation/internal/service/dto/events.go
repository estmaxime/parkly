package dto

import "github.com/google/uuid"

// DeletionReason is why a listing was deleted.
type DeletionReason string

const (
	// DeletedByOwner means the owner deleted the listing.
	DeletedByOwner DeletionReason = "owner"
	// DeletedByAdmin means an admin deleted somebody else's listing.
	DeletedByAdmin DeletionReason = "admin"
	// DeletedWithAccount means the owner's account was deleted, and all its listings with it.
	DeletedWithAccount DeletionReason = "account_deleted"
)

// DeletedListing is what is told about a listing that was just deleted.
type DeletedListing struct {
	ID      uuid.UUID
	OwnerID uuid.UUID
	Title   string
}

// Rating is what all the reviews of a listing add up to.
type Rating struct {
	// Average is 0 while there are no reviews.
	Average float64
	Count   int
	// The tags: true when at least one review gave it.
	EasyAccess      bool
	Safe            bool
	AccurateListing bool
	GreatHost       bool
	Clean           bool
}
