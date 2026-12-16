package redis

import "errors"

var (
	ErrNotFound         = errors.New("value not found by provided key")
	ErrCacheUnavailable = errors.New("redis is unavailable, network error")
	ErrOpTimeout        = errors.New("operation timeout")
	ErrInvalidCmd       = errors.New("invalid command provided, abort")
	ErrUnknown          = errors.New("unknown error occurred")
)
