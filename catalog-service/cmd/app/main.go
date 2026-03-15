package main

import (
	"context"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"

	"meal-tracker/catalog-service/internal/config"
	httpHandler "meal-tracker/catalog-service/internal/handler/http"
	"meal-tracker/catalog-service/internal/repository"
	"meal-tracker/catalog-service/internal/service"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatal("Mongo connect error: ", err)
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		log.Fatal("Mongo ping error: ", err)
	}

	log.Println("Connected to MongoDB")

	collection := client.Database(cfg.Database).Collection(cfg.Collection)

	productRepo := repository.NewProductRepository(collection)
	productService := service.NewProductService(productRepo)
	productHandler := httpHandler.NewProductHandler(productService)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	httpHandler.RegisterRoutes(router, productHandler)

	log.Println("Catalog service running on port", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Server error: ", err)
	}
}
