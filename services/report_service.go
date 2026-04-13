package services

import (
	"math"
	"time"

	"quint/room-booking/models"
	"quint/room-booking/repository"
)

type RoomUtilizationReport struct {
	RoomID             uint    `json:"roomId"`
	RoomName           string  `json:"roomName"`
	TotalBookingHours  float64 `json:"totalBookingHours"`
	UtilizationPercent float64 `json:"utilizationPercent"`
}

type ReportService interface {
	GetRoomUtilization(from, to time.Time) ([]RoomUtilizationReport, error)
}

type reportService struct {
	roomRepo repository.RoomRepository
	bookRepo repository.BookingRepository
}

func NewReportService(roomRepo repository.RoomRepository, bookRepo repository.BookingRepository) ReportService {
	return &reportService{
		roomRepo: roomRepo,
		bookRepo: bookRepo,
	}
}

func (s *reportService) calculateBusinessHours(from, to time.Time) float64 {
	var totalHours float64 = 0
	
	// Helper to jump day by day.
	current := from
	for current.Before(to) {
		// Calculate overlap for the current day business hours (08:00 - 20:00)
		dayStart := time.Date(current.Year(), current.Month(), current.Day(), 8, 0, 0, 0, current.Location())
		dayEnd := time.Date(current.Year(), current.Month(), current.Day(), 20, 0, 0, 0, current.Location())

		if current.Weekday() != time.Saturday && current.Weekday() != time.Sunday {
			// Find intersection of [from, to] and [dayStart, dayEnd]
			overlapStart := from
			if dayStart.After(overlapStart) {
				overlapStart = dayStart
			}
			overlapEnd := to
			if dayEnd.Before(overlapEnd) {
				overlapEnd = dayEnd
			}

			if overlapStart.Before(overlapEnd) {
				totalHours += overlapEnd.Sub(overlapStart).Hours()
			}
		}

		// Move current to start of next day
		current = time.Date(current.Year(), current.Month(), current.Day()+1, 0, 0, 0, 0, current.Location())
	}
	return totalHours
}

func (s *reportService) GetRoomUtilization(from, to time.Time) ([]RoomUtilizationReport, error) {
	// 1. Calculate denominator: total business hours in [from, to]
	totalBusinessHours := s.calculateBusinessHours(from, to)

	// 2. Fetch all rooms
	rooms, err := s.roomRepo.ListRooms(0, "")
	if err != nil {
		return nil, err
	}

	// 3. Fetch all bookings globally in [from, to] that are confirmed
	bookings, err := s.bookRepo.GetBookingsForReport(from, to)
	if err != nil {
		return nil, err
	}

	// Group bookings by room
	roomBookings := make(map[uint][]models.Booking)
	for _, b := range bookings {
		roomBookings[b.RoomID] = append(roomBookings[b.RoomID], b)
	}

	reports := make([]RoomUtilizationReport, 0, len(rooms))
	for _, room := range rooms {
		var totalHours float64
		for _, b := range roomBookings[room.ID] {
			// Find intersection of [from, to] and [b.StartTime, b.EndTime]
			overlapStart := from
			if b.StartTime.After(overlapStart) {
				overlapStart = b.StartTime
			}
			overlapEnd := to
			if b.EndTime.Before(overlapEnd) {
				overlapEnd = b.EndTime
			}
			if overlapStart.Before(overlapEnd) {
				totalHours += overlapEnd.Sub(overlapStart).Hours()
			}
		}

		var percent float64
		if totalBusinessHours > 0 {
			percent = totalHours / totalBusinessHours
		}

		// Optional: round to 2 decimal places
		percent = math.Round(percent*100) / 100

		reports = append(reports, RoomUtilizationReport{
			RoomID:             room.ID,
			RoomName:           room.Name,
			TotalBookingHours:  math.Round(totalHours*100) / 100,
			UtilizationPercent: percent,
		})
	}

	return reports, nil
}
