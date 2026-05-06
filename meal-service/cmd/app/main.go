package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"meal-tracker/meal-service/internal/client"
	"meal-tracker/meal-service/internal/config"
	httpHandler "meal-tracker/meal-service/internal/handler/http"
	"meal-tracker/meal-service/internal/messaging"
	"meal-tracker/meal-service/internal/repository"
	"meal-tracker/meal-service/internal/service"
)

func main() {

	cfg := config.Load()

	db, err := sqlx.Connect("postgres", cfg.DBUrl)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}

	log.Println("Connected to meal_db")

	catalogClient := client.NewCatalogClient(cfg.CatalogURL)
	mealPublisher := messaging.NewKafkaMealPublisher(cfg.KafkaBroker, cfg.KafkaTopic)
	defer func() {
		_ = mealPublisher.Close()
	}()

	mealRepo := repository.NewMealRepository(db)
	mealItemRepo := repository.NewMealItemRepository(db)
	goalRepo := repository.NewGoalRepository(db)

	mealService := service.NewMealService(mealRepo, mealItemRepo, goalRepo, catalogClient, mealPublisher)
	goalService := service.NewGoalService(goalRepo, mealPublisher)

	mealHandler := httpHandler.NewMealHandler(mealService)
	goalHandler := httpHandler.NewGoalHandler(goalService)

	router := gin.Default()

	httpHandler.RegisterRoutes(router, cfg.JWTSecret, mealHandler, goalHandler)

	log.Println("Meal service running on port", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Server error:", err)
	}
}
