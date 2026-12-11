package handlers

import (
	"strconv"

	"event-management/pagination"

	"github.com/gin-gonic/gin"
)

func parsePagination(c *gin.Context) (pagination.Params, bool) {
	page, ok := parsePositiveQueryInt(c, "page", 1)
	if !ok {
		return pagination.Params{}, false
	}

	limit, ok := parsePositiveQueryInt(c, "limit", 10)
	if !ok {
		return pagination.Params{}, false
	}

	return pagination.NewParams(page, limit)
}

func parsePositiveQueryInt(c *gin.Context, key string, defaultValue int) (int, bool) {
	raw, exists := c.GetQuery(key)
	if !exists {
		return defaultValue, true
	}

	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0, false
	}

	return value, true
}
