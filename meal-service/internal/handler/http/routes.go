package http

import (
	"github.com/gin-gonic/gin"

	"meal-tracker/meal-service/internal/middleware"
)

func RegisterRoutes(router *gin.Engine, jwtSecret string, mealHandler *MealHandler, goalHandler *GoalHandler) {

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleware(jwtSecret))

	protected.POST("/meals", mealHandler.Create)
	protected.POST("/meals/:id/items", mealHandler.AddItem)
	protected.GET("/meals", mealHandler.GetMeals)
	protected.GET("/summary/daily", mealHandler.GetDailySummary)
	protected.DELETE("/meals/items/:id", mealHandler.DeleteItem)
	protected.DELETE("/meals/:id", mealHandler.DeleteMeal)

	protected.PUT("/goals", goalHandler.Set)
	protected.GET("/goals", goalHandler.Get)
}
