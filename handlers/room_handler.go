package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"quint/room-booking/models"
	"quint/room-booking/services"

	"github.com/gin-gonic/gin"
)

type RoomHandler struct {
	service services.RoomService
}

func NewRoomHandler(service services.RoomService) *RoomHandler {
	return &RoomHandler{service: service}
}

type CreateRoomRequest struct {
	Name      string   `json:"name" binding:"required"`
	Capacity  int      `json:"capacity" binding:"required,min=1"`
	Floor     int      `json:"floor"`
	Amenities []string `json:"amenities"`
}

func (h *RoomHandler) CreateRoom(c *gin.Context) {
	var req CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "ValidationError",
			"message": err.Error(),
		})
		return
	}

	room, err := h.service.CreateRoom(strings.TrimSpace(req.Name), req.Capacity, req.Floor, req.Amenities)
	if err != nil {
		// Differentiate constraint error (duplicate name) vs other errors
		if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
			c.JSON(http.StatusConflict, gin.H{
				"error":   "ConflictError",
				"message": "Room name must be unique",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "InternalError",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, room)
}

func (h *RoomHandler) ListRooms(c *gin.Context) {
	minCapacityStr := c.Query("minCapacity")
	amenity := c.Query("amenity")

	var minCapacity int
	if minCapacityStr != "" {
		val, err := strconv.Atoi(minCapacityStr)
		if err == nil {
			minCapacity = val
		}
	}

	rooms, err := h.service.ListRooms(minCapacity, strings.TrimSpace(amenity))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "InternalError",
			"message": err.Error(),
		})
		return
	}

	// Always return an array, even if empty
	if rooms == nil {
		rooms = []models.Room{}
	}
	// Actually, just let Gin serialize nil slice as null, but it's better to return []
	
	c.JSON(http.StatusOK, rooms)
}
