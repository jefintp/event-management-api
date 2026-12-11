package routes

import (
	"event-management/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterBookingRoutes(router *gin.Engine, handler *handlers.BookingHandler) {
	bookings := router.Group("/api/bookings")
	{
		bookings.POST("", handler.Create)
		bookings.GET("", handler.GetAll)
		bookings.GET("/:id", handler.GetByID)
		bookings.PATCH("/:id/cancel", handler.Cancel)
	}

	router.GET("/api/attendee-bookings/:attendee_id", handler.GetByAttendee)
}
