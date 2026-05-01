package redis

import "time"

const (
	userTTL         = 24 * time.Hour
	parkingTTL      = 24 * time.Hour
	parkingPhotoTTL = 168 * time.Hour
	reviewTTL       = 168 * time.Hour
	bookingTTL      = 24 * time.Hour
	conversationTTL = 1 * time.Hour
	messageTTL      = 30 * time.Minute
)
