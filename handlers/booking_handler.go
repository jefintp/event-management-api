package handlers

import (
	"net/http"
	"strconv"

	"event-management/ent"
	"event-management/services"

	"github.com/gin-gonic/gin"
)

type BookingHandler struct {
	service services.BookingService
}

func NewBookingHandler(service services.BookingService) *BookingHandler {
	return &BookingHandler{service: service}
}

type BookingRequest struct {
	AttendeeID      int `json:"attendee_id"`
	EventID         int `json:"event_id"`
	NumberOfTickets int `json:"number_of_tickets"`
}

func (h *BookingHandler) Create(c *gin.Context) {
	var req BookingRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body must be valid JSON with correctly typed fields"})
		return
	}

	bookingData := &ent.Booking{
		NumberOfTickets: req.NumberOfTickets,
	}

	result, err := h.service.Create(
		c.Request.Context(),
		bookingData,
		req.AttendeeID,
		req.EventID,
	)

	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *BookingHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid booking ID"})
		return
	}

	result, err := h.service.GetByID(c.Request.Context(), id)

	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *BookingHandler) GetAll(c *gin.Context) {
	params, ok := parsePagination(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page and limit must be positive integers"})
		return
	}

	result, err := h.service.GetAll(c.Request.Context(), params)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *BookingHandler) GetByAttendee(c *gin.Context) {
	attendeeID, err := strconv.Atoi(c.Param("attendee_id"))

	if err != nil || attendeeID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attendee ID"})
		return
	}

	result, err := h.service.GetByAttendee(c.Request.Context(), attendeeID)

	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *BookingHandler) Cancel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid booking ID"})
		return
	}

	err = h.service.Cancel(c.Request.Context(), id)

	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Booking cancelled successfully"})
}
