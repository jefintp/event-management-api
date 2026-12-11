package routes

import (
	"event-management/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterAttendeeRoutes(router *gin.Engine, handler *handlers.AttendeeHandler) {
	attendees := router.Group("/api/attendees")
	{
		attendees.POST("", handler.Create)
		attendees.GET("", handler.GetAll)
		attendees.GET("/most-tickets", handler.GetMostTicketBookers)
		attendees.GET("/:id", handler.GetByID)
		attendees.PUT("/:id", handler.Update)
		attendees.DELETE("/:id", handler.Delete)
	}
}
