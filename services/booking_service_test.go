package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestValidateBookingRules(testing *testing.T) {
	service := &bookingService{}
	loc := time.UTC

	testing.Run("startTime > endTime", func(t *testing.T) {
		start := time.Date(2025, 10, 15, 10, 0, 0, 0, loc) // Wed
		end := time.Date(2025, 10, 15, 9, 0, 0, 0, loc)
		err := service.validateBookingRules(start, end)
		assert.ErrorIs(t, err, ErrValidation)
		assert.Contains(t, err.Error(), "before endTime")
	})

	testing.Run("duration less than 15m", func(t *testing.T) {
		start := time.Date(2025, 10, 15, 10, 0, 0, 0, loc) // Wed
		end := time.Date(2025, 10, 15, 10, 10, 0, 0, loc)
		err := service.validateBookingRules(start, end)
		assert.ErrorIs(t, err, ErrValidation)
		assert.Contains(t, err.Error(), "duration")
	})

	testing.Run("duration more than 4h", func(t *testing.T) {
		start := time.Date(2025, 10, 15, 10, 0, 0, 0, loc) // Wed
		end := time.Date(2025, 10, 15, 15, 0, 0, 0, loc)
		err := service.validateBookingRules(start, end)
		assert.ErrorIs(t, err, ErrValidation)
		assert.Contains(t, err.Error(), "duration")
	})

	testing.Run("weekend booking", func(t *testing.T) {
		start := time.Date(2025, 10, 18, 10, 0, 0, 0, loc) // Sat
		end := time.Date(2025, 10, 18, 11, 0, 0, 0, loc)
		err := service.validateBookingRules(start, end)
		assert.ErrorIs(t, err, ErrValidation)
		assert.Contains(t, err.Error(), "Mon-Fri")
	})

	testing.Run("outside hours (too early)", func(t *testing.T) {
		start := time.Date(2025, 10, 15, 7, 0, 0, 0, loc) // Wed
		end := time.Date(2025, 10, 15, 8, 30, 0, 0, loc)
		err := service.validateBookingRules(start, end)
		assert.ErrorIs(t, err, ErrValidation)
		assert.Contains(t, err.Error(), "08:00 and 20:00")
	})

	testing.Run("outside hours (too late)", func(t *testing.T) {
		start := time.Date(2025, 10, 15, 19, 0, 0, 0, loc) // Wed
		end := time.Date(2025, 10, 15, 20, 15, 0, 0, loc)
		err := service.validateBookingRules(start, end)
		assert.ErrorIs(t, err, ErrValidation)
		assert.Contains(t, err.Error(), "08:00 and 20:00")
	})

	testing.Run("span multiple days", func(t *testing.T) {
		start := time.Date(2025, 10, 15, 19, 0, 0, 0, loc) // Wed
		end := time.Date(2025, 10, 16, 9, 0, 0, 0, loc)
		err := service.validateBookingRules(start, end)
		assert.ErrorIs(t, err, ErrValidation)
		assert.Contains(t, err.Error(), "duration") // Duration fails first (>4h), but you get the idea
	})

	testing.Run("valid booking", func(t *testing.T) {
		start := time.Date(2025, 10, 15, 10, 0, 0, 0, loc) // Wed
		end := time.Date(2025, 10, 15, 12, 0, 0, 0, loc)
		err := service.validateBookingRules(start, end)
		assert.NoError(t, err)
	})
}
