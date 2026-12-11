package handlers

import (
	"net/http"
	"strconv"

	"event-management/ent"
	"event-management/services"

	"github.com/gin-gonic/gin"
)

type VenueHandler struct {
	service services.VenueService
}

func NewVenueHandler(service services.VenueService) *VenueHandler {
	return &VenueHandler{
		service: service,
	}
}

// POST /api/venues
func (h *VenueHandler) Create(c *gin.Context) {
	var venue ent.Venue

	if err := c.ShouldBindJSON(&venue); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "request body must be valid JSON with correctly typed fields",
		})
		return
	}

	result, err := h.service.Create(c.Request.Context(), &venue)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

// GET /api/venues/:id
func (h *VenueHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid venue ID",
		})
		return
	}

	venue, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, venue)
}

// GET /api/venues
func (h *VenueHandler) GetAll(c *gin.Context) {
	params, ok := parsePagination(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "page and limit must be positive integers",
		})
		return
	}

	venues, err := h.service.GetAll(c.Request.Context(), params)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, venues)
}

// PUT /api/venues/:id
func (h *VenueHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid venue ID",
		})
		return
	}

	var venue ent.Venue

	if err := c.ShouldBindJSON(&venue); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "request body must be valid JSON with correctly typed fields",
		})
		return
	}

	result, err := h.service.Update(c.Request.Context(), id, &venue)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// DELETE /api/venues/:id
func (h *VenueHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid venue ID",
		})
		return
	}

	err = h.service.Delete(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Venue deleted successfully",
	})
}
