package handlers

import (
	"net/http"
	"strconv"
	"time"

	"event-management/ent"
	"event-management/ent/event"
	"event-management/services"

	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	service services.EventService
}

func NewEventHandler(service services.EventService) *EventHandler {
	return &EventHandler{service: service}
}

type EventRequest struct {
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	EventDate        time.Time `json:"event_date"`
	StartTime        string    `json:"start_time"`
	EndTime          string    `json:"end_time"`
	TotalCapacity    int       `json:"total_capacity"`
	AvailableTickets int       `json:"available_tickets"`
	Status           string    `json:"status"`
	VenueID          int       `json:"venue_id"`
}

func (h *EventHandler) Create(c *gin.Context) {
	var req EventRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body must be valid JSON with correctly typed fields"})
		return
	}

	eventData := &ent.Event{
		Name:             req.Name,
		Description:      req.Description,
		EventDate:        req.EventDate,
		StartTime:        req.StartTime,
		EndTime:          req.EndTime,
		TotalCapacity:    req.TotalCapacity,
		AvailableTickets: req.AvailableTickets,
		Status:           event.Status(req.Status),
	}

	result, err := h.service.Create(c.Request.Context(), eventData, req.VenueID)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *EventHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	result, err := h.service.GetByID(c.Request.Context(), id)

	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *EventHandler) GetAll(c *gin.Context) {
	params, ok := parsePagination(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page and limit must be positive integers"})
		return
	}

	result, err := h.service.GetAll(
		c.Request.Context(),
		params,
		c.Query("search"),
		c.Query("date"),
		event.Status(c.Query("status")),
	)

	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *EventHandler) GetWithAvailableTickets(c *gin.Context) {
	params, ok := parsePagination(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page and limit must be positive integers"})
		return
	}

	result, err := h.service.GetWithAvailableTickets(c.Request.Context(), params)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *EventHandler) GetAtFullCapacity(c *gin.Context) {
	params, ok := parsePagination(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page and limit must be positive integers"})
		return
	}

	result, err := h.service.GetAtFullCapacity(c.Request.Context(), params)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *EventHandler) GetTicketTotals(c *gin.Context) {
	params, ok := parsePagination(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page and limit must be positive integers"})
		return
	}

	result, err := h.service.GetTicketTotals(c.Request.Context(), params)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *EventHandler) GetBookingsByEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	params, ok := parsePagination(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page and limit must be positive integers"})
		return
	}

	result, err := h.service.GetBookingsByEvent(c.Request.Context(), id, params)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *EventHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	var req EventRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body must be valid JSON with correctly typed fields"})
		return
	}

	eventData := &ent.Event{
		Name:             req.Name,
		Description:      req.Description,
		EventDate:        req.EventDate,
		StartTime:        req.StartTime,
		EndTime:          req.EndTime,
		TotalCapacity:    req.TotalCapacity,
		AvailableTickets: req.AvailableTickets,
		Status:           event.Status(req.Status),
	}

	result, err := h.service.Update(c.Request.Context(), id, eventData, req.VenueID)

	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *EventHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	err = h.service.Delete(c.Request.Context(), id)

	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Event deleted successfully"})
}
