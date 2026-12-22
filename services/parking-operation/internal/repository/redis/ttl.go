// Package redis holds the Redis caches next to the Postgres repositories.
package redis

import "time"

const (
	parkingTTL      = 24 * time.Hour
	parkingPhotoTTL = 168 * time.Hour
	reviewTTL       = 168 * time.Hour
)
