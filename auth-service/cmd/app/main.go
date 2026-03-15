package main

import (
	"log"
	"meal-tracker/auth-service/internal/handler/http"
	"meal-tracker/auth-service/internal/repository"
	"meal-tracker/auth-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"meal-tracker/auth-service/internal/config"
)

func main() {

	cfg := config.Load()

	db, err := sqlx.Connect("postgres", cfg.DBUrl)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}

	log.Println("Connected to PostgreSQL")

	router := gin.Default()
	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo)
	authHandler := http.NewAuthHandler(authService, cfg.JWTSecret)
	http.RegisterRoutes(router, authHandler, cfg.JWTSecret)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	log.Println("Auth service running on port", cfg.Port)

	router.Run(":" + cfg.Port)

	_ = db
}
