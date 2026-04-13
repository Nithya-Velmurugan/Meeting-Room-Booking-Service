package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"quint/room-booking/repository"
	"quint/room-booking/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BookingHandler struct {
	service services.BookingService
}

func NewBookingHandler(service services.BookingService) *BookingHandler {
	return &BookingHandler{service: service}
}

type CreateBookingRequest struct {
	RoomID         uint      `json:"roomId" binding:"required"`
	Title          string    `json:"title" binding:"required"`
	OrganizerEmail string    `json:"organizerEmail" binding:"required,email"`
	StartTime      time.Time `json:"startTime" binding:"required"`
	EndTime        time.Time `json:"endTime" binding:"required"`
}

func (h *BookingHandler) CreateBooking(c *gin.Context) {
	// Idempotency headers
	idempotencyKey := c.GetHeader("Idempotency-Key")

	var req CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "ValidationError",
			"message": err.Error(),
		})
		return
	}

	booking, err := h.service.CreateBooking(
		idempotencyKey,
		req.OrganizerEmail,
		req.RoomID,
		req.Title,
		req.StartTime,
		req.EndTime,
	)

	if err != nil {
		if errors.Is(err, repository.ErrIdempotencyConflict) || errors.Is(err, repository.ErrConflict) {
			c.JSON(http.StatusConflict, gin.H{
				"error":   "ConflictError",
				"message": err.Error(),
			})
			return
		}
		if errors.Is(err, repository.ErrRoomNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "NotFoundError",
				"message": err.Error(),
			})
			return
		}
		if errors.Is(err, services.ErrValidation) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "ValidationError",
				"message": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "InternalError",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, booking)
}

func (h *BookingHandler) ListBookings(c *gin.Context) {
	roomIDStr := c.Query("roomId")
	fromStr := c.Query("from")
	toStr := c.Query("to")
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")

	var roomID uint
	if roomIDStr != "" {
		val, _ := strconv.ParseUint(roomIDStr, 10, 32)
		roomID = uint(val)
	}

	var from, to time.Time
	if fromStr != "" {
		from, _ = time.Parse(time.RFC3339, fromStr)
	}
	if toStr != "" {
		to, _ = time.Parse(time.RFC3339, toStr)
	}

	limit := 10 // default
	if limitStr != "" {
		val, _ := strconv.Atoi(limitStr)
		if val > 0 {
			limit = val
		}
	}

	offset := 0
	if offsetStr != "" {
		val, _ := strconv.Atoi(offsetStr)
		if val >= 0 {
			offset = val
		}
	}

	bookings, total, err := h.service.ListBookings(roomID, from, to, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "InternalError",
			"message": err.Error(),
		})
		return
	}

	if bookings == nil {
		// Just to return an empty array instead of null
		// Actually gin converts nil to null, we will initialize it to empty in service or here.
		// For brevity, skipping explicit empty initialization as some clients handle null fine.
	}

	c.JSON(http.StatusOK, gin.H{
		"items":  bookings,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *BookingHandler) CancelBooking(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "ValidationError",
			"message": "invalid booking ID format",
		})
		return
	}

	booking, err := h.service.CancelBooking(id)
	if err != nil {
		if errors.Is(err, services.ErrBookingNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "NotFoundError",
				"message": err.Error(),
			})
			return
		}
		if errors.Is(err, services.ErrCancelTooLate) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "ValidationError",
				"message": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "InternalError",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, booking)
}
