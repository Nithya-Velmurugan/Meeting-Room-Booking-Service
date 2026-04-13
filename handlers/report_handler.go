package handlers

import (
	"net/http"
	"time"

	"quint/room-booking/services"

	"github.com/gin-gonic/gin"
)

type ReportHandler struct {
	service services.ReportService
}

func NewReportHandler(service services.ReportService) *ReportHandler {
	return &ReportHandler{service: service}
}

func (h *ReportHandler) GetRoomUtilization(c *gin.Context) {
	fromStr := c.Query("from")
	toStr := c.Query("to")

	if fromStr == "" || toStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "ValidationError",
			"message": "'from' and 'to' query parameters are required",
		})
		return
	}

	from, err := time.Parse(time.RFC3339, fromStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "ValidationError",
			"message": "invalid 'from' format, expected ISO-8601",
		})
		return
	}

	to, err := time.Parse(time.RFC3339, toStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "ValidationError",
			"message": "invalid 'to' format, expected ISO-8601",
		})
		return
	}

	if !from.Before(to) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "ValidationError",
			"message": "'from' must be before 'to'",
		})
		return
	}

	reports, err := h.service.GetRoomUtilization(from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "InternalError",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, reports)
}
