package handlers

import (
	"net/http"
	"strconv"
	"time"

	"finance-tracker/internal/service"

	"github.com/gin-gonic/gin"
)

type AnalyticsHandler struct {
	analytics *service.AnalyticsService
}

func NewAnalyticsHandler(analytics *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analytics: analytics}
}

func (h *AnalyticsHandler) GetAnalytics(c *gin.Context) {
	now := time.Now()
	month := int(now.Month())
	year := now.Year()

	if rawMonth := c.Query("month"); rawMonth != "" {
		if parsed, err := strconv.Atoi(rawMonth); err == nil {
			month = parsed
		}
	}
	if rawYear := c.Query("year"); rawYear != "" {
		if parsed, err := strconv.Atoi(rawYear); err == nil {
			year = parsed
		}
	}

	response, err := h.analytics.GetAnalytics(userIDFromContext(c), month, year)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *AnalyticsHandler) GetMonthlyReport(c *gin.Context) {
	report, err := h.analytics.MonthlyReport(userIDFromContext(c), time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, report)
}
