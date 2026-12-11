package routes

import (
	"event-management/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterVenueRoutes(router *gin.Engine, handler *handlers.VenueHandler) {
	venues := router.Group("/api/venues")
	{
		venues.POST("", handler.Create)
		venues.GET("", handler.GetAll)
		venues.GET("/:id", handler.GetByID)
		venues.PUT("/:id", handler.Update)
		venues.DELETE("/:id", handler.Delete)
	}
}
