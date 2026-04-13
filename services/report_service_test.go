package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalculateBusinessHours(t *testing.T) {
	service := &reportService{}
	loc := time.UTC

	t.Run("same day partial hours", func(t *testing.T) {
		from := time.Date(2025, 10, 15, 10, 0, 0, 0, loc) // Wed
		to := time.Date(2025, 10, 15, 12, 0, 0, 0, loc)
		hours := service.calculateBusinessHours(from, to)
		assert.Equal(t, 2.0, hours)
	})

	t.Run("spanning whole day business hours", func(t *testing.T) {
		from := time.Date(2025, 10, 15, 0, 0, 0, 0, loc) // Wed
		to := time.Date(2025, 10, 16, 0, 0, 0, 0, loc) // Thu
		hours := service.calculateBusinessHours(from, to)
		assert.Equal(t, 12.0, hours) // 08:00 to 20:00 = 12h
	})

	t.Run("spanning weekend", func(t *testing.T) {
		from := time.Date(2025, 10, 17, 12, 0, 0, 0, loc) // Fri (8h left inside 08:00-20:00 limit)
		to := time.Date(2025, 10, 20, 12, 0, 0, 0, loc)   // Mon (4h inside 08:00-20:00 limit)
		// Weekend should be 0.
		hours := service.calculateBusinessHours(from, to)
		assert.Equal(t, 12.0, hours) // 8 + 4
	})
}
