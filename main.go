package main

import (
	"log"
	"net/http"

	"event-management/database"
	"event-management/handlers"
	"event-management/repositories"
	"event-management/routes"
	"event-management/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Database connection
	client := database.Connect()
	defer client.Close()

	// Database migrations
	database.Migrate(client)

	// Initialize Gin
	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Event Management API is running",
		})
	})

	// Venue dependency injection
	venueRepo := repositories.NewVenueRepository(client)
	venueService := services.NewVenueService(venueRepo)
	venueHandler := handlers.NewVenueHandler(venueService)

	// Register venue routes
	routes.RegisterVenueRoutes(router, venueHandler)

	//Event dependency injection

	eventRepo := repositories.NewEventRepository(client)
	eventService := services.NewEventService(eventRepo, venueRepo)
	eventHandler := handlers.NewEventHandler(eventService)

	// Register event routes

	routes.RegisterEventRoutes(router, eventHandler)

	// Attendee dependency injection
	attendeeRepo := repositories.NewAttendeeRepository(client)
	attendeeService := services.NewAttendeeService(attendeeRepo)
	attendeeHandler := handlers.NewAttendeeHandler(attendeeService)

	// Register attendee routes
	routes.RegisterAttendeeRoutes(router, attendeeHandler)

	// Booking dependency injection
	bookingRepo := repositories.NewBookingRepository(client)
	bookingService := services.NewBookingService(bookingRepo, attendeeRepo, eventRepo)
	bookingHandler := handlers.NewBookingHandler(bookingService)

	// Register booking routes
	routes.RegisterBookingRoutes(router, bookingHandler)

	log.Println("Server running on http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Server failed:", err)
	}
}
