package http

import (
	"github.com/gin-gonic/gin"

	"meal-tracker/analytics-service/internal/middleware"
)

func RegisterRoutes(router *gin.Engine, jwtSecret string, analyticsHandler *AnalyticsHandler) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})
	router.GET("/analytics/events/status", analyticsHandler.GetEventStatus)

	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleware(jwtSecret))
	protected.GET("/analytics/raw-daily", analyticsHandler.ProxyDailySummary)
	protected.GET("/analytics/daily", analyticsHandler.GetDailyAnalytics)
}
