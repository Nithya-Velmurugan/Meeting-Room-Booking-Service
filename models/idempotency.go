package models

import (
	"time"

	"github.com/google/uuid"
)

type IdempotencyStatus string

const (
	IdempotencyStatusInProgress IdempotencyStatus = "in_progress"
	IdempotencyStatusCompleted  IdempotencyStatus = "completed"
)

type IdempotencyRecord struct {
	IdempotencyKey string            `gorm:"primaryKey;type:varchar(255)"`
	OrganizerEmail string            `gorm:"primaryKey;type:varchar(255)"`
	BookingID      *uuid.UUID        `gorm:"type:uuid"` // Nullable if in progress
	Status         IdempotencyStatus `gorm:"type:varchar(20);not null"`
	CreatedAt      time.Time
}
