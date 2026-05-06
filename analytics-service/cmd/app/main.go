package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"

	"meal-tracker/analytics-service/internal/client"
	"meal-tracker/analytics-service/internal/config"
	httpHandler "meal-tracker/analytics-service/internal/handler/http"
	"meal-tracker/analytics-service/internal/messaging"
	"meal-tracker/analytics-service/internal/service"
)

func main() {
	cfg := config.Load()

	mealClient := client.NewMealClient(cfg.MealURL)
	analyticsService := service.NewAnalyticsService(mealClient)
	analyticsHandler := httpHandler.NewAnalyticsHandler(analyticsService)
	mealConsumer := messaging.NewMealConsumer(cfg.KafkaBroker, cfg.KafkaTopic, cfg.KafkaGroupID, analyticsService)
	defer func() {
		_ = mealConsumer.Close()
	}()

	go mealConsumer.Start(context.Background())

	router := gin.Default()

	httpHandler.RegisterRoutes(router, cfg.JWTSecret, analyticsHandler)

	log.Println("Analytics service running on port", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Server error:", err)
	}
}
