package redis

import "time"

// bookingTTL is how long a cached booking or list lives without a write.
const bookingTTL = 24 * time.Hour
