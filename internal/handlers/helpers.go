package handlers

import (
	"errors"
	"net/http"

	"finance-tracker/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func userIDFromContext(c *gin.Context) uint {
	value, _ := c.Get("userID")
	userID, _ := value.(uint)
	return userID
}

func statusFromError(err error) int {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return http.StatusNotFound
	case errors.Is(err, service.ErrInvalidCategoryType):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrCategoryTypeMismatch):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrInvalidAmount):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
