package repository

import (
	"time"

	"quint/room-booking/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BookingRepository interface {
	CreateBookingIdempotent(idempotencyKey, organizerEmail string, booking *models.Booking) (*models.Booking, error)
	ListBookings(roomID uint, from, to time.Time, limit, offset int) ([]models.Booking, int64, error)
	GetBookingByID(id uuid.UUID) (*models.Booking, error)
	UpdateBookingStatus(id uuid.UUID, status models.BookingStatus) (*models.Booking, error)
	GetBookingsForReport(from, to time.Time) ([]models.Booking, error)
}

type bookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepository{db: db}
}

func (r *bookingRepository) CreateBookingIdempotent(idempotencyKey, organizerEmail string, booking *models.Booking) (*models.Booking, error) {
	var finalBooking *models.Booking

	err := r.db.Transaction(func(tx *gorm.DB) error {
		// 1. Handing Idempotency
		if idempotencyKey != "" {
			// First attempt to insert the idempotency record
			idemRecord := models.IdempotencyRecord{
				IdempotencyKey: idempotencyKey,
				OrganizerEmail: organizerEmail,
				Status:         models.IdempotencyStatusInProgress,
			}
			
			// We use Raw INSERT to handle ON CONFLICT properly and get affected rows
			res := tx.Exec(`
				INSERT INTO idempotency_records (idempotency_key, organizer_email, status, created_at)
				VALUES (?, ?, ?, ?)
				ON CONFLICT (idempotency_key, organizer_email) DO NOTHING
			`, idemRecord.IdempotencyKey, idemRecord.OrganizerEmail, idemRecord.Status, time.Now())

			if res.Error != nil {
				return res.Error
			}

			if res.RowsAffected == 0 {
				// Record already exists. Let's fetch it with a lock
				var existingIdem models.IdempotencyRecord
				if err := tx.Clauses(gorm.Expr("FOR UPDATE")).
					Where("idempotency_key = ? AND organizer_email = ?", idempotencyKey, organizerEmail).
					First(&existingIdem).Error; err != nil {
					return err
				}

				if existingIdem.Status == models.IdempotencyStatusInProgress {
					return ErrIdempotencyConflict
				}

				// It's completed. Return the existing booking without creating a new one.
				var existingBooking models.Booking
				if err := tx.First(&existingBooking, existingIdem.BookingID).Error; err != nil {
					return err
				}
				finalBooking = &existingBooking
				return nil // returning nil commits the transaction
			}
		}

		// 2. Lock the room to prevent concurrent overlap checks for the same room
		var room models.Room
		if err := tx.Clauses(gorm.Expr("FOR UPDATE")).First(&room, booking.RoomID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return ErrRoomNotFound
			}
			return err
		}

		// 3. Check for overlaps
		var overlapCount int64
		if err := tx.Model(&models.Booking{}).
			Where("room_id = ?", booking.RoomID).
			Where("status = ?", models.BookingStatusConfirmed).
			Where("start_time < ? AND end_time > ?", booking.EndTime, booking.StartTime).
			Count(&overlapCount).Error; err != nil {
			return err
		}

		if overlapCount > 0 {
			// If conflict and we had an idempotency key, we may want to delete the in_progress record 
			// or just rollback the transaction (which undoes the insert). We'll rollback.
			return ErrConflict
		}

		// 4. Create the booking
		if err := tx.Create(booking).Error; err != nil {
			return err
		}

		// 5. Update the idempotency record to completed
		if idempotencyKey != "" {
			if err := tx.Model(&models.IdempotencyRecord{}).
				Where("idempotency_key = ? AND organizer_email = ?", idempotencyKey, organizerEmail).
				Updates(map[string]interface{}{
					"status":     models.IdempotencyStatusCompleted,
					"booking_id": booking.ID,
				}).Error; err != nil {
				return err
			}
		}

		finalBooking = booking
		return nil
	})

	return finalBooking, err
}

func (r *bookingRepository) ListBookings(roomID uint, from, to time.Time, limit, offset int) ([]models.Booking, int64, error) {
	var bookings []models.Booking
	var total int64

	query := r.db.Model(&models.Booking{})

	if roomID > 0 {
		query = query.Where("room_id = ?", roomID)
	}
	if !from.IsZero() {
		query = query.Where("start_time >= ?", from)
	}
	if !to.IsZero() {
		query = query.Where("end_time <= ?", to)
	}

	query.Count(&total)

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	err := query.Find(&bookings).Error
	return bookings, total, err
}

func (r *bookingRepository) GetBookingByID(id uuid.UUID) (*models.Booking, error) {
	var booking models.Booking
	err := r.db.First(&booking, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &booking, nil
}

func (r *bookingRepository) UpdateBookingStatus(id uuid.UUID, status models.BookingStatus) (*models.Booking, error) {
	var booking models.Booking
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(gorm.Expr("FOR UPDATE")).First(&booking, id).Error; err != nil {
			return err
		}
		booking.Status = status
		return tx.Save(&booking).Error
	})
	return &booking, err
}

func (r *bookingRepository) GetBookingsForReport(from, to time.Time) ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.db.Where("status = ?", models.BookingStatusConfirmed).
		Where("start_time < ? AND end_time > ?", to, from). // Any overlap with the interval
		Find(&bookings).Error
	return bookings, err
}
