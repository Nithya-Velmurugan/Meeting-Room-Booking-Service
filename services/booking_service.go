package services

import (
	"fmt"
	"time"

	"quint/room-booking/models"
	"quint/room-booking/repository"

	"github.com/google/uuid"
)

type BookingService interface {
	CreateBooking(idempotencyKey, organizerEmail string, roomID uint, title string, startTime, endTime time.Time) (*models.Booking, error)
	ListBookings(roomID uint, from, to time.Time, limit, offset int) ([]models.Booking, int64, error)
	CancelBooking(id uuid.UUID) (*models.Booking, error)
}

type bookingService struct {
	repo repository.BookingRepository
}

func NewBookingService(repo repository.BookingRepository) BookingService {
	return &bookingService{repo: repo}
}

func (s *bookingService) validateBookingRules(startTime, endTime time.Time) error {
	if !startTime.Before(endTime) {
		return fmt.Errorf("%w: startTime must be before endTime", ErrValidation)
	}

	duration := endTime.Sub(startTime)
	if duration < 15*time.Minute || duration > 4*time.Hour {
		return fmt.Errorf("%w: booking duration must be between 15 minutes and 4 hours", ErrValidation)
	}

	// Rule: Mon-Fri, 08:00-20:00
	// We check the local offset defined in the startTime/endTime instances
	startWeekday := startTime.Weekday()
	endWeekday := endTime.Weekday()
	if startWeekday == time.Saturday || startWeekday == time.Sunday || endWeekday == time.Saturday || endWeekday == time.Sunday {
		return fmt.Errorf("%w: bookings only allowed Mon-Fri", ErrValidation)
	}
	if startTime.Hour() < 8 || (endTime.Hour() > 20 || (endTime.Hour() == 20 && (endTime.Minute() > 0 || endTime.Second() > 0))) {
		return fmt.Errorf("%w: bookings only allowed between 08:00 and 20:00", ErrValidation)
	}
	// To be perfectly safe, start and end must happen on the same calendar day for those hours to make sense
	if startTime.YearDay() != endTime.YearDay() || startTime.Year() != endTime.Year() {
		return fmt.Errorf("%w: booking cannot span multiple days", ErrValidation)
	}

	return nil
}

func (s *bookingService) CreateBooking(idempotencyKey, organizerEmail string, roomID uint, title string, startTime, endTime time.Time) (*models.Booking, error) {
	if err := s.validateBookingRules(startTime, endTime); err != nil {
		return nil, err
	}

	booking := &models.Booking{
		RoomID:         roomID,
		Title:          title,
		OrganizerEmail: organizerEmail,
		StartTime:      startTime,
		EndTime:        endTime,
		Status:         models.BookingStatusConfirmed,
	}

	return s.repo.CreateBookingIdempotent(idempotencyKey, organizerEmail, booking)
}

func (s *bookingService) ListBookings(roomID uint, from, to time.Time, limit, offset int) ([]models.Booking, int64, error) {
	return s.repo.ListBookings(roomID, from, to, limit, offset)
}

func (s *bookingService) CancelBooking(id uuid.UUID) (*models.Booking, error) {
	booking, err := s.repo.GetBookingByID(id)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, ErrBookingNotFound
	}

	if booking.Status == models.BookingStatusCancelled {
		return booking, nil
	}

	now := time.Now()
	cutoffTime := booking.StartTime.Add(-1 * time.Hour)
	if now.After(cutoffTime) {
		return nil, ErrCancelTooLate
	}

	return s.repo.UpdateBookingStatus(id, models.BookingStatusCancelled)
}
