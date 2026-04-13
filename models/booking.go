package models

import (
	"time"

	"github.com/google/uuid"
)

type BookingStatus string

const (
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCancelled BookingStatus = "cancelled"
)

type Booking struct {
	ID             uuid.UUID     `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	RoomID         uint          `gorm:"not null;index" json:"roomId"`
	Title          string        `gorm:"not null" json:"title"`
	OrganizerEmail string        `gorm:"not null" json:"organizerEmail"`
	StartTime      time.Time     `gorm:"not null;index" json:"startTime"`
	EndTime        time.Time     `gorm:"not null;index" json:"endTime"`
	Status         BookingStatus `gorm:"type:varchar(20);not null;default:'confirmed'" json:"status"`
	CreatedAt      time.Time     `json:"createdAt"`
	UpdatedAt      time.Time     `json:"updatedAt"`

	// Optional relation for GORM
	Room Room `gorm:"foreignKey:RoomID" json:"-"`
}
