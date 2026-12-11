package routes

import (
	"event-management/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterEventRoutes(router *gin.Engine, handler *handlers.EventHandler) {
	events := router.Group("/api/events")
	{
		events.POST("", handler.Create)
		events.GET("", handler.GetAll)
		events.GET("/available", handler.GetWithAvailableTickets)
		events.GET("/full-capacity", handler.GetAtFullCapacity)
		events.GET("/ticket-totals", handler.GetTicketTotals)
		events.GET("/:id/bookings", handler.GetBookingsByEvent)
		events.GET("/:id", handler.GetByID)
		events.PUT("/:id", handler.Update)
		events.DELETE("/:id", handler.Delete)
	}
}
