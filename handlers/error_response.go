package handlers

import (
	"log"
	"net/http"

	"event-management/services"

	"github.com/gin-gonic/gin"
)

func writeServiceError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	switch services.ErrorKindOf(err) {
	case services.ErrorValidation:
		status = http.StatusBadRequest
	case services.ErrorNotFound:
		status = http.StatusNotFound
	case services.ErrorConflict:
		status = http.StatusConflict
	default:
		log.Printf("request failed: %v", services.ErrorCause(err))
	}

	c.JSON(status, gin.H{"error": services.PublicErrorMessage(err)})
}
