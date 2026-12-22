package redis

import "time"

// userTTL is how long a cached user is kept; writes drop it sooner.
const userTTL = 24 * time.Hour
