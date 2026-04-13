package models

import (
	"time"

	"github.com/lib/pq"
)

type Room struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"uniqueIndex:idx_name_case_insensitive;type:citext" json:"name"`
	Capacity  int            `json:"capacity"`
	Floor     int            `json:"floor"`
	Amenities pq.StringArray `gorm:"type:text[]" json:"amenities"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}
