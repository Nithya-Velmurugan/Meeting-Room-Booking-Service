package repository

import "errors"

var (
	ErrConflict           = errors.New("conflict: overlapping booking found")
	ErrIdempotencyConflict = errors.New("conflict: concurrent request with same idempotency key")
	ErrRoomNotFound       = errors.New("room not found")
)
