package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"meal-tracker/analytics-service/internal/service"
)

type AnalyticsHandler struct {
	service *service.AnalyticsService
}

func NewAnalyticsHandler(service *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{service: service}
}

func (h *AnalyticsHandler) ProxyDailySummary(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "date query parameter required",
		})
		return
	}

	authHeader := c.GetHeader("Authorization")

	summary, err := h.service.GetRawDailySummary(date, authHeader)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, summary)
}

func (h *AnalyticsHandler) GetDailyAnalytics(c *gin.Context) {

	date := c.Query("date")
	if date == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "date query parameter required",
		})
		return
	}

	authHeader := c.GetHeader("Authorization")

	result, err := h.service.GetDailyAnalytics(date, authHeader)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *AnalyticsHandler) GetEventStatus(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.GetEventStatus())
}
