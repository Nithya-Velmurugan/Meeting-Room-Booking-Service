package services

import "errors"

var (
	ErrValidation = errors.New("validation failed")
	ErrCancelTooLate = errors.New("cancellation must be at least 1 hour before start time")
	ErrBookingNotFound = errors.New("booking not found")
)
