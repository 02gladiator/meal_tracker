package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"meal-tracker/gateway-service/internal/config"
	httpHandler "meal-tracker/gateway-service/internal/handler/http"
)

func main() {
	cfg := config.Load()

	router := gin.Default()
	router.RedirectTrailingSlash = false
	router.RedirectFixedPath = false
	router.Use(httpHandler.CORSMiddleware())
	router.Use(httpHandler.GatewayLogger())
	router.Use(httpHandler.RateLimitMiddleware(cfg.RateLimitRPM))
	router.Use(httpHandler.MetricsMiddleware())
	httpHandler.RegisterMetricsRoute(router)

	httpHandler.RegisterRoutes(
		router,
		cfg.AuthURL,
		cfg.CatalogURL,
		cfg.MealURL,
		cfg.AnalyticsURL,
	)

	log.Println("Gateway running on port", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Server error:", err)
	}
}
